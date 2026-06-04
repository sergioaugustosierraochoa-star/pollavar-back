package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPredictionRepositoryGetMatchMapsMatch(t *testing.T) {
	startsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	db := &fakePredictionQueryer{
		row: predictionRow("match-id", "tournament-id", "stage-id", "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "team-south-africa", "South Africa", "RSA", "ZAF", "MEX", "RSA", startsAt, "Mexico City Stadium", "scheduled"),
	}

	match, err := NewPredictionRepository(db).GetMatch(context.Background(), "tournament-id", "match-id")
	if err != nil {
		t.Fatalf("GetMatch returned error: %v", err)
	}

	if !strings.Contains(db.rowQuery, "FROM matches m") || len(db.rowArgs) != 2 || db.rowArgs[0] != "tournament-id" || db.rowArgs[1] != "match-id" {
		t.Fatalf("GetMatch query = %q args = %#v", db.rowQuery, db.rowArgs)
	}
	if match.ID != "match-id" || match.MatchNumber != 1 || match.GroupName != "A" || match.HomeTeam.ShortName != "MEX" || match.AwayTeam.CountryCode != "ZAF" {
		t.Fatalf("GetMatch returned unexpected match: %#v", match)
	}
	if !match.StartsAt.Equal(startsAt) || match.Venue != "Mexico City Stadium" || match.Status != "scheduled" {
		t.Fatalf("GetMatch returned unexpected match details: %#v", match)
	}
}

func TestPredictionRepositoryGetMatchErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "not found", rowErr: pgx.ErrNoRows, wantErr: domain.ErrMatchNotFound},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePredictionQueryer{row: fakePredictionRow{err: tt.rowErr}}

			_, err := NewPredictionRepository(db).GetMatch(context.Background(), "tournament-id", "match-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListMatchesMapsRows(t *testing.T) {
	startsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("match-1", "tournament-id", "stage-id", "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "team-south-africa", "South Africa", "RSA", "ZAF", "MEX", "RSA", startsAt, "Mexico City Stadium", "scheduled"),
		predictionValues("match-2", "tournament-id", "stage-id", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "W1", "W2", nil, nil, "scheduled"),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	matches, err := NewPredictionRepository(db).ListMatches(context.Background(), "tournament-id")
	if err != nil {
		t.Fatalf("ListMatches returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListMatches should close rows")
	}
	if !strings.Contains(db.query, "FROM matches m") || len(db.args) != 1 || db.args[0] != "tournament-id" {
		t.Fatalf("ListMatches query = %q args = %#v", db.query, db.args)
	}
	if len(matches) != 2 || matches[0].ID != "match-1" || matches[1].HomeSlot != "W1" || matches[1].MatchNumber != 0 {
		t.Fatalf("ListMatches returned unexpected matches: %#v", matches)
	}
}

func TestPredictionRepositoryListMatchesErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		db      *fakePredictionQueryer
		wantErr error
	}{
		{
			name:    "query error",
			db:      &fakePredictionQueryer{fakeQueryer: fakeQueryer{err: queryErr}},
			wantErr: queryErr,
		},
		{
			name: "scan error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values:  [][]any{predictionValues("match-1", "tournament-id", "stage-id", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled")},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("match-1", "tournament-id", "stage-id", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled")},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListMatches(context.Background(), "tournament-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListMatchResultsMapsRows(t *testing.T) {
	recordedAt := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("match-1", 2, 1, "final", recordedAt),
		predictionValues("match-2", 0, 0, "pending_review", recordedAt.Add(time.Hour)),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	results, err := NewPredictionRepository(db).ListMatchResults(context.Background(), "tournament-id")
	if err != nil {
		t.Fatalf("ListMatchResults returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListMatchResults should close rows")
	}
	if !strings.Contains(db.query, "FROM match_results mr") || len(db.args) != 1 || db.args[0] != "tournament-id" {
		t.Fatalf("ListMatchResults query = %q args = %#v", db.query, db.args)
	}
	if len(results) != 2 || results[0].MatchID != "match-1" || results[0].HomeScore != 2 || results[1].ResultStatus != "pending_review" {
		t.Fatalf("ListMatchResults returned unexpected results: %#v", results)
	}
}

func TestPredictionRepositoryListMatchResultsErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		db      *fakePredictionQueryer
		wantErr error
	}{
		{
			name:    "query error",
			db:      &fakePredictionQueryer{fakeQueryer: fakeQueryer{err: queryErr}},
			wantErr: queryErr,
		},
		{
			name: "scan error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values:  [][]any{predictionValues("match-1", 2, 1, "final", time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("match-1", 2, 1, "final", time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListMatchResults(context.Background(), "tournament-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryUpsertMapsPrediction(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	db := &fakePredictionQueryer{
		row: predictionRow("prediction-id", "pool-id", "user-id", "match-id", 2, 1, createdAt, updatedAt),
	}

	prediction, err := NewPredictionRepository(db).Upsert(context.Background(), domain.Prediction{
		PoolID:    "pool-id",
		UserID:    "user-id",
		MatchID:   "match-id",
		HomeScore: 2,
		AwayScore: 1,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		t.Fatalf("Upsert returned error: %v", err)
	}

	if !strings.Contains(db.rowQuery, "INSERT INTO predictions") || len(db.rowArgs) != 7 {
		t.Fatalf("Upsert query = %q args = %#v", db.rowQuery, db.rowArgs)
	}
	if prediction.ID != "prediction-id" || prediction.HomeScore != 2 || prediction.AwayScore != 1 || !prediction.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("Upsert returned unexpected prediction: %#v", prediction)
	}
}

func TestPredictionRepositoryUpsertErrors(t *testing.T) {
	foreignKeyErr := &pgconn.PgError{Code: "23503"}
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "foreign key", rowErr: foreignKeyErr, wantErr: domain.ErrInvalidInput},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePredictionQueryer{row: fakePredictionRow{err: tt.rowErr}}

			_, err := NewPredictionRepository(db).Upsert(context.Background(), domain.Prediction{})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListByPoolUserMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("prediction-1", "pool-id", "user-id", "match-1", 2, 1, createdAt, updatedAt),
		predictionValues("prediction-2", "pool-id", "user-id", "match-2", 0, 0, createdAt, updatedAt),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	predictions, err := NewPredictionRepository(db).ListByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListByPoolUser returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListByPoolUser should close rows")
	}
	if !strings.Contains(db.query, "FROM predictions p") || len(db.args) != 2 || db.args[0] != "pool-id" || db.args[1] != "user-id" {
		t.Fatalf("ListByPoolUser query = %q args = %#v", db.query, db.args)
	}
	if len(predictions) != 2 || predictions[0].ID != "prediction-1" || predictions[1].MatchID != "match-2" {
		t.Fatalf("ListByPoolUser returned unexpected predictions: %#v", predictions)
	}
}

func TestPredictionRepositoryListByPoolUserErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		db      *fakePredictionQueryer
		wantErr error
	}{
		{
			name:    "query error",
			db:      &fakePredictionQueryer{fakeQueryer: fakeQueryer{err: queryErr}},
			wantErr: queryErr,
		},
		{
			name: "scan error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values:  [][]any{predictionValues("prediction-1", "pool-id", "user-id", "match-1", 2, 1, time.Now(), time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("prediction-1", "pool-id", "user-id", "match-1", 2, 1, time.Now(), time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListByPoolUser(context.Background(), "pool-id", "user-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListPointTotalsByPoolUserMapsRows(t *testing.T) {
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("prediction-1", 5, 2),
		predictionValues("prediction-2", 0, 1),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	totals, err := NewPredictionRepository(db).ListPointTotalsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPoolUser returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListPointTotalsByPoolUser should close rows")
	}
	if !strings.Contains(db.query, "FROM point_events") || len(db.args) != 2 || db.args[0] != "pool-id" || db.args[1] != "user-id" {
		t.Fatalf("ListPointTotalsByPoolUser query = %q args = %#v", db.query, db.args)
	}
	if len(totals) != 2 || totals[0].PredictionID != "prediction-1" || totals[0].Points != 5 || totals[1].EventCount != 1 {
		t.Fatalf("ListPointTotalsByPoolUser returned unexpected totals: %#v", totals)
	}
}

func TestPredictionRepositoryListPointTotalsByPoolUserErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		db      *fakePredictionQueryer
		wantErr error
	}{
		{
			name:    "query error",
			db:      &fakePredictionQueryer{fakeQueryer: fakeQueryer{err: queryErr}},
			wantErr: queryErr,
		},
		{
			name: "scan error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values:  [][]any{predictionValues("prediction-1", 5, 2)},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("prediction-1", 5, 2)},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListPointTotalsByPoolUser(context.Background(), "pool-id", "user-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryUpsertStandingMapsPrediction(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	db := &fakePredictionQueryer{
		row: predictionRow("standing-id", "pool-id", "user-id", "group-a", []string{"team-a", "team-b"}, createdAt, updatedAt),
	}

	prediction, err := NewPredictionRepository(db).UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    "pool-id",
		UserID:    "user-id",
		GroupID:   "group-a",
		TeamIDs:   []string{"team-a", "team-b"},
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertStanding returned error: %v", err)
	}

	if !strings.Contains(db.rowQuery, "INSERT INTO standing_predictions") || len(db.rowArgs) != 6 {
		t.Fatalf("UpsertStanding query = %q args = %#v", db.rowQuery, db.rowArgs)
	}
	if prediction.ID != "standing-id" || prediction.GroupID != "group-a" || len(prediction.TeamIDs) != 2 || prediction.TeamIDs[1] != "team-b" || !prediction.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("UpsertStanding returned unexpected prediction: %#v", prediction)
	}
}

func TestPredictionRepositoryUpsertStandingErrors(t *testing.T) {
	foreignKeyErr := &pgconn.PgError{Code: "23503"}
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "foreign key", rowErr: foreignKeyErr, wantErr: domain.ErrInvalidInput},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePredictionQueryer{row: fakePredictionRow{err: tt.rowErr}}

			_, err := NewPredictionRepository(db).UpsertStanding(context.Background(), domain.StandingPrediction{})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListStandingsByPoolUserMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("standing-1", "pool-id", "user-id", "group-a", []string{"team-a", "team-b"}, createdAt, updatedAt),
		predictionValues("standing-2", "pool-id", "user-id", "group-b", []string{"team-c", "team-d"}, createdAt, updatedAt),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	predictions, err := NewPredictionRepository(db).ListStandingsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListStandingsByPoolUser returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListStandingsByPoolUser should close rows")
	}
	if !strings.Contains(db.query, "FROM standing_predictions") || len(db.args) != 2 || db.args[0] != "pool-id" || db.args[1] != "user-id" {
		t.Fatalf("ListStandingsByPoolUser query = %q args = %#v", db.query, db.args)
	}
	if len(predictions) != 2 || predictions[0].ID != "standing-1" || predictions[1].TeamIDs[1] != "team-d" {
		t.Fatalf("ListStandingsByPoolUser returned unexpected predictions: %#v", predictions)
	}
}

func TestPredictionRepositoryListStandingsByPoolUserErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		db      *fakePredictionQueryer
		wantErr error
	}{
		{
			name:    "query error",
			db:      &fakePredictionQueryer{fakeQueryer: fakeQueryer{err: queryErr}},
			wantErr: queryErr,
		},
		{
			name: "scan error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values:  [][]any{predictionValues("standing-1", "pool-id", "user-id", "group-a", []string{"team-a", "team-b"}, time.Now(), time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("standing-1", "pool-id", "user-id", "group-a", []string{"team-a", "team-b"}, time.Now(), time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListStandingsByPoolUser(context.Background(), "pool-id", "user-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

type fakePredictionQueryer struct {
	fakeQueryer
	rowQuery string
	rowArgs  []any
	row      Row
}

func (f *fakePredictionQueryer) QueryRow(_ context.Context, query string, args ...any) Row {
	f.rowQuery = query
	f.rowArgs = args
	return f.row
}

type fakePredictionRow struct {
	values []any
	err    error
}

func predictionRow(values ...any) fakePredictionRow {
	return fakePredictionRow{values: values}
}

func (f fakePredictionRow) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}
	for i := range dest {
		assignPredictionValue(dest[i], f.values[i])
	}

	return nil
}

type fakePredictionRows struct {
	values  [][]any
	index   int
	closed  bool
	scanErr error
	err     error
}

func (f *fakePredictionRows) Close() {
	f.closed = true
}

func (f *fakePredictionRows) Err() error {
	return f.err
}

func (f *fakePredictionRows) Next() bool {
	return f.index < len(f.values)
}

func (f *fakePredictionRows) Scan(dest ...any) error {
	if f.scanErr != nil {
		return f.scanErr
	}
	values := f.values[f.index]
	f.index++
	for i := range dest {
		assignPredictionValue(dest[i], values[i])
	}

	return nil
}

func predictionValues(values ...any) []any {
	return values
}

func assignPredictionValue(dest any, value any) {
	switch target := dest.(type) {
	case *string:
		*target = value.(string)
	case *int:
		*target = value.(int)
	case *[]string:
		*target = value.([]string)
	case *time.Time:
		*target = value.(time.Time)
	case *sql.NullTime:
		if value == nil {
			*target = sql.NullTime{}
			return
		}
		*target = sql.NullTime{Time: value.(time.Time), Valid: true}
	case *sql.NullString:
		if value == nil {
			*target = sql.NullString{}
			return
		}
		*target = sql.NullString{String: value.(string), Valid: true}
	case *sql.NullInt64:
		if value == nil {
			*target = sql.NullInt64{}
			return
		}
		*target = sql.NullInt64{Int64: value.(int64), Valid: true}
	default:
		panic("unsupported destination")
	}
}
