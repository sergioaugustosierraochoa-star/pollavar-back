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
		row: predictionRow("match-id", "tournament-id", "stage-id", "Group Stage", "group", nil, "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "", "", "", "national_team", "team-south-africa", "South Africa", "RSA", "ZAF", "", "", "", "national_team", "MEX", "RSA", nil, nil, nil, nil, nil, nil, startsAt, "Mexico City Stadium", "scheduled"),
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
	if match.HomeSlotConfig.Label != "MEX" || match.AwaySlotConfig.Label != "RSA" {
		t.Fatalf("GetMatch returned unexpected slot config: %#v %#v", match.HomeSlotConfig, match.AwaySlotConfig)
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
		predictionValues("match-1", "tournament-id", "stage-id", "Group Stage", "group", nil, "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "", "", "", "national_team", "team-south-africa", "South Africa", "RSA", "ZAF", "", "", "", "national_team", "MEX", "RSA", nil, nil, nil, nil, nil, nil, startsAt, "Mexico City Stadium", "scheduled"),
		predictionValues("match-2", "tournament-id", "stage-id", "Final", "knockout", int64(2), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "W1", "L2", "match_winner", "match-1", nil, "match_loser", "match-2", nil, nil, nil, "scheduled"),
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
	if matches[1].HomeSlotConfig.Type != "match_winner" || matches[1].HomeSlotConfig.SourceID != "match-1" || matches[1].AwaySlotConfig.Type != "match_loser" {
		t.Fatalf("ListMatches returned unexpected slot configs: %#v %#v", matches[1].HomeSlotConfig, matches[1].AwaySlotConfig)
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
				values:  [][]any{predictionValues("match-1", "tournament-id", "stage-id", "Group Stage", "group", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled")},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("match-1", "tournament-id", "stage-id", "Group Stage", "group", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled")},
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
		predictionValues("pool-id", "match-1", 2, 1, "final", recordedAt),
		predictionValues("pool-id", "match-2", 0, 0, "pending_review", recordedAt.Add(time.Hour)),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	results, err := NewPredictionRepository(db).ListMatchResults(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListMatchResults returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListMatchResults should close rows")
	}
	if !strings.Contains(db.query, "FROM match_results mr") || !strings.Contains(db.query, "WHERE mr.pool_id = $1") || len(db.args) != 1 || db.args[0] != "pool-id" {
		t.Fatalf("ListMatchResults query = %q args = %#v", db.query, db.args)
	}
	if len(results) != 2 || results[0].PoolID != "pool-id" || results[0].MatchID != "match-1" || results[0].HomeScore != 2 || results[1].ResultStatus != "pending_review" {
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
				values:  [][]any{predictionValues("pool-id", "match-1", 2, 1, "final", time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("pool-id", "match-1", 2, 1, "final", time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListMatchResults(context.Background(), "pool-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryHasPoolPredictionActivityMapsExists(t *testing.T) {
	db := &fakePredictionQueryer{row: fakePredictionRow{values: []any{true}}}

	hasActivity, err := NewPredictionRepository(db).HasPoolPredictionActivity(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("HasPoolPredictionActivity returned error: %v", err)
	}

	if !hasActivity {
		t.Fatal("HasPoolPredictionActivity = false, want true")
	}
	if !strings.Contains(db.rowQuery, "SELECT EXISTS") ||
		!strings.Contains(db.rowQuery, "FROM predictions") ||
		!strings.Contains(db.rowQuery, "FROM standing_predictions") ||
		!strings.Contains(db.rowQuery, "FROM match_results") ||
		!strings.Contains(db.rowQuery, "FROM prediction_snapshots") ||
		!strings.Contains(db.rowQuery, "FROM point_events") {
		t.Fatalf("HasPoolPredictionActivity query = %q", db.rowQuery)
	}
	if len(db.rowArgs) != 1 || db.rowArgs[0] != "pool-id" {
		t.Fatalf("HasPoolPredictionActivity args = %#v, want pool-id", db.rowArgs)
	}
}

func TestPredictionRepositoryHasPoolPredictionActivityErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	db := &fakePredictionQueryer{row: fakePredictionRow{err: queryErr}}

	_, err := NewPredictionRepository(db).HasPoolPredictionActivity(context.Background(), "pool-id")
	if !errors.Is(err, queryErr) {
		t.Fatalf("err = %v, want %v", err, queryErr)
	}
}

func TestPredictionRepositoryListMatchResultAuditLogsMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 22, 30, 0, 0, time.UTC)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("audit-1", "admin-id", string(domain.MatchResultAuditActionCreated), "pool-id", "match-id", nil, nil, nil, int64(1), int64(1), "final", createdAt),
		predictionValues("audit-2", "admin-id", string(domain.MatchResultAuditActionUpdated), "pool-id", "match-id", int64(1), int64(1), "final", int64(2), int64(1), "final", createdAt.Add(time.Minute)),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	logs, err := NewPredictionRepository(db).ListMatchResultAuditLogs(context.Background(), "pool-id", "match-id")
	if err != nil {
		t.Fatalf("ListMatchResultAuditLogs returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListMatchResultAuditLogs should close rows")
	}
	if !strings.Contains(db.query, "FROM audit_logs") || !strings.Contains(db.query, "entity_id = $2::uuid") || len(db.args) != 2 || db.args[0] != "pool-id" || db.args[1] != "match-id" {
		t.Fatalf("ListMatchResultAuditLogs query = %q args = %#v", db.query, db.args)
	}
	if len(logs) != 2 ||
		logs[0].Action != domain.MatchResultAuditActionCreated ||
		logs[0].Previous != nil ||
		logs[0].Current.HomeScore != 1 ||
		logs[1].Action != domain.MatchResultAuditActionUpdated ||
		logs[1].Previous == nil ||
		logs[1].Previous.AwayScore != 1 ||
		logs[1].Current.HomeScore != 2 {
		t.Fatalf("ListMatchResultAuditLogs returned unexpected logs: %#v", logs)
	}
}

func TestPredictionRepositoryListMatchResultAuditLogsErrors(t *testing.T) {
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
				values:  [][]any{predictionValues("audit-1", "admin-id", string(domain.MatchResultAuditActionCreated), "pool-id", "match-id", nil, nil, nil, int64(1), int64(1), "final", time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("audit-1", "admin-id", string(domain.MatchResultAuditActionCreated), "pool-id", "match-id", nil, nil, nil, int64(1), int64(1), "final", time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListMatchResultAuditLogs(context.Background(), "pool-id", "match-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListMatchUnderdogBonusesMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("bonus-id", "pool-id", "match-id", true, string(domain.MatchOutcomeAway), "manual", 70.5, 20.0, 9.5, nil, createdAt, updatedAt),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	bonuses, err := NewPredictionRepository(db).ListMatchUnderdogBonuses(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListMatchUnderdogBonuses returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListMatchUnderdogBonuses should close rows")
	}
	if !strings.Contains(db.query, "mub.id::text") ||
		!strings.Contains(db.query, "FROM match_underdog_bonuses mub") ||
		!strings.Contains(db.query, "WHERE mub.pool_id = $1::uuid") ||
		len(db.args) != 1 ||
		db.args[0] != "pool-id" {
		t.Fatalf("ListMatchUnderdogBonuses query = %q args = %#v", db.query, db.args)
	}
	if len(bonuses) != 1 || bonuses[0].ID != "bonus-id" || bonuses[0].PoolID != "pool-id" || bonuses[0].MatchID != "match-id" ||
		!bonuses[0].Enabled || bonuses[0].Outcome != domain.MatchOutcomeAway || bonuses[0].Source != "manual" ||
		bonuses[0].HomeProbability == nil || *bonuses[0].HomeProbability != 70.5 ||
		bonuses[0].DrawProbability == nil || *bonuses[0].DrawProbability != 20.0 ||
		bonuses[0].AwayProbability == nil || *bonuses[0].AwayProbability != 9.5 ||
		bonuses[0].LockedAt != nil || !bonuses[0].CreatedAt.Equal(createdAt) || !bonuses[0].UpdatedAt.Equal(updatedAt) {
		t.Fatalf("ListMatchUnderdogBonuses returned unexpected bonuses: %#v", bonuses)
	}
}

func TestPredictionRepositoryListMatchUnderdogBonusesErrors(t *testing.T) {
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
				values:  [][]any{predictionValues("bonus-id", "pool-id", "match-id", true, string(domain.MatchOutcomeAway), "manual", 70.5, 20.0, 9.5, nil, time.Now(), time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("bonus-id", "pool-id", "match-id", true, string(domain.MatchOutcomeAway), "manual", 70.5, 20.0, 9.5, nil, time.Now(), time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListMatchUnderdogBonuses(context.Background(), "pool-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryUpsertMatchUnderdogBonusMapsRow(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	homeProbability := 70.5
	drawProbability := 20.0
	awayProbability := 9.5
	db := &fakePredictionQueryer{
		row: predictionRow("bonus-id", "pool-id", "match-id", true, string(domain.MatchOutcomeAway), "manual", homeProbability, drawProbability, awayProbability, nil, createdAt, updatedAt),
	}

	bonus, err := NewPredictionRepository(db).UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{
		PoolID:          " pool-id ",
		MatchID:         " match-id ",
		Enabled:         true,
		Outcome:         domain.MatchOutcomeAway,
		Source:          " ",
		HomeProbability: &homeProbability,
		DrawProbability: &drawProbability,
		AwayProbability: &awayProbability,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertMatchUnderdogBonus returned error: %v", err)
	}

	if !strings.Contains(db.rowQuery, "INSERT INTO match_underdog_bonuses") || !strings.Contains(db.rowQuery, "ON CONFLICT (pool_id, match_id)") {
		t.Fatalf("UpsertMatchUnderdogBonus query = %q", db.rowQuery)
	}
	if len(db.rowArgs) != 11 ||
		db.rowArgs[0] != "pool-id" ||
		db.rowArgs[1] != "match-id" ||
		db.rowArgs[2] != true ||
		db.rowArgs[3] != string(domain.MatchOutcomeAway) ||
		db.rowArgs[4] != "manual" ||
		db.rowArgs[5] != homeProbability ||
		db.rowArgs[6] != drawProbability ||
		db.rowArgs[7] != awayProbability ||
		db.rowArgs[8] != nil ||
		db.rowArgs[9] != createdAt ||
		db.rowArgs[10] != updatedAt {
		t.Fatalf("UpsertMatchUnderdogBonus args = %#v", db.rowArgs)
	}
	if bonus.ID != "bonus-id" || bonus.Source != "manual" || bonus.HomeProbability == nil || *bonus.HomeProbability != homeProbability || bonus.LockedAt != nil {
		t.Fatalf("UpsertMatchUnderdogBonus returned unexpected bonus: %#v", bonus)
	}
}

func TestPredictionRepositoryUpsertMatchUnderdogBonusErrors(t *testing.T) {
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

			_, err := NewPredictionRepository(db).UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPredictionRepositoryListGlobalPredictionTemplatesMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	rows := &fakePredictionRows{values: [][]any{
		{"template-id", "pool-id", "global_best_defense", "Valla menos vencida", string(domain.GlobalPredictionValueTypeTeam), "football", "teams", "manual", true, true, false, 4, 65, false, createdAt, updatedAt},
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	templates, err := NewPredictionRepository(db).ListGlobalPredictionTemplates(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListGlobalPredictionTemplates returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListGlobalPredictionTemplates should close rows")
	}
	if !strings.Contains(db.query, "FROM global_prediction_templates") || !strings.Contains(db.query, "WHERE pool_id = $1") || len(db.args) != 1 || db.args[0] != "pool-id" {
		t.Fatalf("ListGlobalPredictionTemplates query = %q", db.query)
	}
	if len(templates) != 1 ||
		templates[0].ID != "template-id" ||
		templates[0].PoolID != "pool-id" ||
		templates[0].Code != "global_best_defense" ||
		templates[0].ValueType != domain.GlobalPredictionValueTypeTeam ||
		templates[0].Sport != "football" ||
		templates[0].Category != "teams" ||
		templates[0].ResolutionMode != "manual" ||
		!templates[0].Enabled ||
		!templates[0].PointsEnabled ||
		templates[0].PrizeEnabled ||
		templates[0].Points != 4 ||
		templates[0].SortOrder != 65 ||
		templates[0].DefaultEnabled ||
		!templates[0].CreatedAt.Equal(createdAt) ||
		!templates[0].UpdatedAt.Equal(updatedAt) {
		t.Fatalf("ListGlobalPredictionTemplates returned unexpected templates: %#v", templates)
	}
}

func TestPredictionRepositoryUpsertGlobalPredictionTemplateMapsRow(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	db := &fakePredictionQueryer{
		row: fakePredictionRow{values: []any{"template-id", "pool-id", "global_best_defense", "Valla menos vencida", string(domain.GlobalPredictionValueTypeTeam), "football", "teams", "manual", true, true, false, 4, 65, false, createdAt, updatedAt}},
	}

	template, err := NewPredictionRepository(db).UpsertGlobalPredictionTemplate(context.Background(), domain.GlobalPredictionTemplate{
		PoolID:         " pool-id ",
		Code:           " global_best_defense ",
		Label:          " Valla menos vencida ",
		ValueType:      domain.GlobalPredictionValueTypeTeam,
		Sport:          " football ",
		Category:       " teams ",
		ResolutionMode: " manual ",
		Enabled:        true,
		PointsEnabled:  true,
		PrizeEnabled:   false,
		Points:         4,
		SortOrder:      65,
		DefaultEnabled: false,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertGlobalPredictionTemplate returned error: %v", err)
	}

	if !strings.Contains(db.rowQuery, "INSERT INTO global_prediction_templates") || !strings.Contains(db.rowQuery, "ON CONFLICT (pool_id, code)") {
		t.Fatalf("UpsertGlobalPredictionTemplate query = %q", db.rowQuery)
	}
	if len(db.rowArgs) != 15 ||
		db.rowArgs[0] != "pool-id" ||
		db.rowArgs[1] != "global_best_defense" ||
		db.rowArgs[2] != "Valla menos vencida" ||
		db.rowArgs[3] != string(domain.GlobalPredictionValueTypeTeam) ||
		db.rowArgs[4] != "football" ||
		db.rowArgs[5] != "teams" ||
		db.rowArgs[6] != "manual" ||
		db.rowArgs[7] != true ||
		db.rowArgs[8] != true ||
		db.rowArgs[9] != false ||
		db.rowArgs[10] != 4 ||
		db.rowArgs[11] != 65 ||
		db.rowArgs[12] != false ||
		db.rowArgs[13] != createdAt ||
		db.rowArgs[14] != updatedAt {
		t.Fatalf("UpsertGlobalPredictionTemplate args = %#v", db.rowArgs)
	}
	if template.ID != "template-id" || template.PoolID != "pool-id" || template.Code != "global_best_defense" || template.Points != 4 {
		t.Fatalf("UpsertGlobalPredictionTemplate returned unexpected template: %#v", template)
	}
}

func TestPredictionRepositoryUpsertGlobalPredictionMapsRow(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	db := &fakePredictionQueryer{
		row: predictionRow("global-prediction-id", "pool-id", "user-id", "definition-id", domain.ScoringRuleGlobalChampion, string(domain.GlobalPredictionValueTypeTeam), "team-colombia", nil, nil, nil, createdAt, updatedAt),
	}

	prediction, err := NewPredictionRepository(db).UpsertGlobalPrediction(context.Background(), domain.GlobalPrediction{
		PoolID:       " pool-id ",
		UserID:       " user-id ",
		DefinitionID: " definition-id ",
		Code:         domain.ScoringRuleGlobalChampion,
		ValueType:    domain.GlobalPredictionValueTypeTeam,
		ValueText:    "team-colombia",
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertGlobalPrediction returned error: %v", err)
	}

	if !strings.Contains(db.rowQuery, "INSERT INTO global_predictions") || !strings.Contains(db.rowQuery, "ON CONFLICT (pool_id, user_id, definition_id)") {
		t.Fatalf("UpsertGlobalPrediction query = %q", db.rowQuery)
	}
	if len(db.rowArgs) != 11 ||
		db.rowArgs[0] != "pool-id" ||
		db.rowArgs[1] != "user-id" ||
		db.rowArgs[2] != "definition-id" ||
		db.rowArgs[3] != domain.ScoringRuleGlobalChampion ||
		db.rowArgs[4] != string(domain.GlobalPredictionValueTypeTeam) ||
		db.rowArgs[5] != "team-colombia" ||
		db.rowArgs[6] != nil ||
		db.rowArgs[9] != createdAt ||
		db.rowArgs[10] != updatedAt {
		t.Fatalf("UpsertGlobalPrediction args = %#v", db.rowArgs)
	}
	if prediction.ID != "global-prediction-id" || prediction.DefinitionID != "definition-id" || prediction.ValueText != "team-colombia" {
		t.Fatalf("UpsertGlobalPrediction returned unexpected prediction: %#v", prediction)
	}
}

func TestPredictionRepositorySaveGlobalPredictionResultWithPointEventsMapsResultAndEvents(t *testing.T) {
	recordedAt := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	tx := &fakePredictionTx{
		row: predictionRow("global-result-id", "pool-id", "definition-id", domain.ScoringRuleGlobalChampion, string(domain.GlobalPredictionValueTypeTeam), "team-colombia", nil, nil, nil, "admin-id", recordedAt, recordedAt, recordedAt),
	}
	db := &fakePredictionQueryer{tx: tx}

	result, err := NewPredictionRepository(db).SaveGlobalPredictionResultWithPointEvents(context.Background(), "pool-id", domain.GlobalPredictionResult{
		PoolID:       "pool-id",
		DefinitionID: "definition-id",
		Code:         domain.ScoringRuleGlobalChampion,
		ValueType:    domain.GlobalPredictionValueTypeTeam,
		ValueText:    "team-colombia",
		RecordedAt:   recordedAt,
		CreatedAt:    recordedAt,
		UpdatedAt:    recordedAt,
	}, "admin-id", []domain.PointEvent{
		{UserID: "user-id", GlobalPredictionID: "global-prediction-id", RuleCode: domain.ScoringRuleGlobalChampion, Points: 10, Explanation: "Prediccion global acertada: Campeon"},
	})
	if err != nil {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents returned error: %v", err)
	}

	if result.ID != "global-result-id" || result.Code != domain.ScoringRuleGlobalChampion || result.ValueText != "team-colombia" {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents returned unexpected result: %#v", result)
	}
	if !db.begun || !tx.committed || tx.rolledBack {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents transaction state begin/commit/rollback = %v/%v/%v", db.begun, tx.committed, tx.rolledBack)
	}
	if !strings.Contains(tx.rowQuery, "INSERT INTO global_prediction_results") || len(tx.rowArgs) != 12 || tx.rowArgs[0] != "pool-id" || tx.rowArgs[1] != "definition-id" || tx.rowArgs[8] != "admin-id" {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents row query/args = %q %#v", tx.rowQuery, tx.rowArgs)
	}
	if len(tx.execQueries) != 4 ||
		!strings.Contains(tx.execQueries[0], "pg_advisory_xact_lock") ||
		!strings.Contains(tx.execQueries[1], "FROM global_predictions") ||
		!strings.Contains(tx.execQueries[2], "DELETE FROM point_events") ||
		!strings.Contains(tx.execQueries[3], "INSERT INTO point_events") ||
		!strings.Contains(tx.execQueries[3], "global_prediction_id") {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents exec queries = %#v", tx.execQueries)
	}
	userIDs, ok := tx.execArgsHistory[3][1].([]string)
	if !ok || len(userIDs) != 1 || userIDs[0] != "user-id" {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents user ids = %#v", tx.execArgsHistory[3][1])
	}
	globalPredictionIDs, ok := tx.execArgsHistory[3][2].([]string)
	if !ok || len(globalPredictionIDs) != 1 || globalPredictionIDs[0] != "global-prediction-id" {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents global prediction ids = %#v", tx.execArgsHistory[3][2])
	}
}

func TestPredictionRepositoryReplaceGlobalPredictionAliasesWithPointEventsAuditsChanges(t *testing.T) {
	updatedAt := time.Date(2026, time.July, 20, 23, 0, 0, 0, time.UTC)
	tx := &fakePredictionTx{
		queryRowsQueue: []Rows{
			&fakePredictionRows{values: [][]any{
				predictionValues("alias-old", "pool-id", "definition-id", domain.ScoringRuleGlobalTopScorer, "Empappe", "empappe", "Kylian Mbappe", "kylian mbappe", "admin-id", "admin-id", updatedAt.Add(-time.Hour), updatedAt.Add(-time.Hour)),
			}},
			&fakePredictionRows{values: [][]any{
				predictionValues("alias-new", "pool-id", "definition-id", domain.ScoringRuleGlobalTopScorer, "Mbappe", "mbappe", "Kylian Mbappe", "kylian mbappe", "admin-id", "admin-id", updatedAt, updatedAt),
			}},
		},
	}
	db := &fakePredictionQueryer{tx: tx}

	aliases, err := NewPredictionRepository(db).ReplaceGlobalPredictionAliasesWithPointEvents(
		context.Background(),
		"pool-id",
		"definition-id",
		"kylian mbappe",
		[]domain.GlobalPredictionAlias{
			{
				PoolID:       "pool-id",
				DefinitionID: "definition-id",
				Code:         domain.ScoringRuleGlobalTopScorer,
				AliasText:    "Mbappe",
				AliasKey:     "mbappe",
				TargetText:   "Kylian Mbappe",
				TargetKey:    "kylian mbappe",
				CreatedBy:    "admin-id",
				UpdatedBy:    "admin-id",
				CreatedAt:    updatedAt,
				UpdatedAt:    updatedAt,
			},
		},
		"admin-id",
		[]domain.PointEvent{
			{UserID: "user-id", GlobalPredictionID: "global-prediction-id", RuleCode: domain.ScoringRuleGlobalTopScorer, Points: 4, Explanation: "Prediccion global acertada: Goleador", CreatedAt: updatedAt},
		},
	)
	if err != nil {
		t.Fatalf("ReplaceGlobalPredictionAliasesWithPointEvents returned error: %v", err)
	}
	if len(aliases) != 1 || aliases[0].AliasText != "Mbappe" {
		t.Fatalf("ReplaceGlobalPredictionAliasesWithPointEvents returned aliases = %#v", aliases)
	}
	if !db.begun || !tx.committed || tx.rolledBack {
		t.Fatalf("transaction state begin/commit/rollback = %v/%v/%v", db.begun, tx.committed, tx.rolledBack)
	}
	if len(tx.queries) != 2 ||
		!strings.Contains(tx.queries[0], "FROM global_prediction_aliases") ||
		!strings.Contains(tx.queries[1], "FROM global_prediction_aliases") {
		t.Fatalf("alias queries = %#v", tx.queries)
	}
	if len(tx.execQueries) != 7 ||
		!strings.Contains(tx.execQueries[0], "pg_advisory_xact_lock") ||
		!strings.Contains(tx.execQueries[1], "FROM global_predictions") ||
		!strings.Contains(tx.execQueries[2], "INSERT INTO audit_logs") ||
		!strings.Contains(tx.execQueries[3], "DELETE FROM global_prediction_aliases") ||
		!strings.Contains(tx.execQueries[4], "INSERT INTO global_prediction_aliases") ||
		!strings.Contains(tx.execQueries[5], "DELETE FROM point_events") ||
		!strings.Contains(tx.execQueries[6], "INSERT INTO point_events") {
		t.Fatalf("exec queries = %#v", tx.execQueries)
	}
	auditArgs := tx.execArgsHistory[2]
	previousAliases, ok := auditArgs[4].([]string)
	if !ok || len(previousAliases) != 1 || previousAliases[0] != "Empappe" {
		t.Fatalf("audit previous aliases = %#v", auditArgs[4])
	}
	currentAliases, ok := auditArgs[5].([]string)
	if !ok || len(currentAliases) != 1 || currentAliases[0] != "Mbappe" {
		t.Fatalf("audit current aliases = %#v", auditArgs[5])
	}
}

func TestPredictionRepositoryEnsurePredictionSnapshotCreatesEntries(t *testing.T) {
	generatedAt := time.Date(2026, time.June, 11, 18, 0, 0, 0, time.UTC)
	predictedAt := generatedAt.Add(-time.Hour)
	homeScore := 2
	awayScore := 1
	tx := &fakePredictionTx{
		row: predictionRow("snapshot-id", "pool-id", "match-id", generatedAt, 2, "checksum"),
		queryRowsQueue: []Rows{
			&fakePredictionRows{},
			&fakePredictionRows{values: [][]any{
				predictionValues("snapshot-id", "pool-id", "match-id", generatedAt, 2, "checksum", "entry-1", "snapshot-id", "prediction-id", "user-predicted", "Predicted", true, int64(2), int64(1), predictedAt, predictedAt),
				predictionValues("snapshot-id", "pool-id", "match-id", generatedAt, 2, "checksum", "entry-2", "snapshot-id", nil, "user-missing", "Missing", false, nil, nil, nil, nil),
			}},
		},
	}
	db := &fakePredictionQueryer{tx: tx}

	snapshot, err := NewPredictionRepository(db).EnsurePredictionSnapshot(context.Background(), "pool-id", "match-id", generatedAt, generatedAt, "checksum", []domain.PredictionSnapshotEntry{
		{
			PredictionID:    "prediction-id",
			UserID:          "user-predicted",
			ParticipantName: "Predicted",
			HasPrediction:   true,
			HomeScore:       &homeScore,
			AwayScore:       &awayScore,
			PredictedAt:     &predictedAt,
			UpdatedAt:       &predictedAt,
		},
		{
			UserID:          "user-missing",
			ParticipantName: "Missing",
			HasPrediction:   false,
		},
	})
	if err != nil {
		t.Fatalf("EnsurePredictionSnapshot returned error: %v", err)
	}

	if !db.begun || !tx.committed || tx.rolledBack {
		t.Fatalf("EnsurePredictionSnapshot transaction state begin/commit/rollback = %v/%v/%v", db.begun, tx.committed, tx.rolledBack)
	}
	if len(tx.queries) != 2 || !strings.Contains(tx.queries[0], "FROM prediction_snapshots") || !strings.Contains(tx.queries[1], "FROM prediction_snapshots") {
		t.Fatalf("EnsurePredictionSnapshot queries = %#v", tx.queries)
	}
	if !strings.Contains(tx.rowQuery, "INSERT INTO prediction_snapshots") || len(tx.rowArgs) != 5 || tx.rowArgs[3] != 2 || tx.rowArgs[4] != "checksum" {
		t.Fatalf("EnsurePredictionSnapshot row query/args = %q %#v", tx.rowQuery, tx.rowArgs)
	}
	if len(tx.execQueries) != 4 ||
		!strings.Contains(tx.execQueries[0], "pg_advisory_xact_lock") ||
		!strings.Contains(tx.execQueries[1], "INSERT INTO prediction_closures") ||
		!strings.Contains(tx.execQueries[2], "INSERT INTO prediction_snapshot_entries") ||
		!strings.Contains(tx.execQueries[3], "INSERT INTO prediction_snapshot_entries") {
		t.Fatalf("EnsurePredictionSnapshot exec queries = %#v", tx.execQueries)
	}
	if tx.execArgsHistory[1][2] != generatedAt || tx.execArgsHistory[1][3] != generatedAt {
		t.Fatalf("EnsurePredictionSnapshot closure args = %#v", tx.execArgsHistory[1])
	}
	if tx.execArgsHistory[2][1] != "prediction-id" || tx.execArgsHistory[2][4] != true || tx.execArgsHistory[2][5] != 2 || tx.execArgsHistory[3][1] != nil || tx.execArgsHistory[3][4] != false || tx.execArgsHistory[3][5] != nil {
		t.Fatalf("EnsurePredictionSnapshot entry args = %#v", tx.execArgsHistory)
	}
	if snapshot.ID != "snapshot-id" || snapshot.RowCount != 2 || len(snapshot.Entries) != 2 || !snapshot.Entries[0].HasPrediction || snapshot.Entries[0].HomeScore == nil || *snapshot.Entries[0].HomeScore != 2 || snapshot.Entries[1].HasPrediction {
		t.Fatalf("EnsurePredictionSnapshot returned unexpected snapshot: %#v", snapshot)
	}
}

func TestPredictionRepositoryEnsurePredictionSnapshotReturnsExisting(t *testing.T) {
	generatedAt := time.Date(2026, time.June, 11, 18, 0, 0, 0, time.UTC)
	tx := &fakePredictionTx{
		queryRows: &fakePredictionRows{values: [][]any{
			predictionValues("snapshot-id", "pool-id", "match-id", generatedAt, 1, "checksum", "entry-1", "snapshot-id", nil, "user-missing", "Missing", false, nil, nil, nil, nil),
		}},
	}
	db := &fakePredictionQueryer{tx: tx}

	snapshot, err := NewPredictionRepository(db).EnsurePredictionSnapshot(context.Background(), "pool-id", "match-id", generatedAt, generatedAt.Add(time.Hour), "changed", []domain.PredictionSnapshotEntry{
		{UserID: "other-user", ParticipantName: "Other"},
	})
	if err != nil {
		t.Fatalf("EnsurePredictionSnapshot returned error: %v", err)
	}

	if !tx.committed || tx.rolledBack {
		t.Fatalf("EnsurePredictionSnapshot existing transaction state commit/rollback = %v/%v", tx.committed, tx.rolledBack)
	}
	if len(tx.execQueries) != 2 || !strings.Contains(tx.execQueries[0], "pg_advisory_xact_lock") || !strings.Contains(tx.execQueries[1], "INSERT INTO prediction_closures") {
		t.Fatalf("EnsurePredictionSnapshot existing exec queries = %#v", tx.execQueries)
	}
	if tx.rowQuery != "" {
		t.Fatalf("EnsurePredictionSnapshot existing should not insert snapshot, row query = %q", tx.rowQuery)
	}
	if snapshot.ID != "snapshot-id" || snapshot.Checksum != "checksum" || snapshot.RowCount != 1 || len(snapshot.Entries) != 1 {
		t.Fatalf("EnsurePredictionSnapshot returned unexpected existing snapshot: %#v", snapshot)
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

	if !strings.Contains(db.rowQuery, "INSERT INTO predictions") || len(db.rowArgs) != 8 || db.rowArgs[5] != string(domain.MatchOutcomeHome) {
		t.Fatalf("Upsert query = %q args = %#v", db.rowQuery, db.rowArgs)
	}
	if prediction.ID != "prediction-id" || !prediction.HasScore || prediction.HomeScore != 2 || prediction.AwayScore != 1 || prediction.Outcome != domain.MatchOutcomeHome || !prediction.UpdatedAt.Equal(updatedAt) {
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

func TestPredictionRepositoryListByPoolMatchMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("prediction-1", "pool-id", "user-1", "match-id", 2, 1, createdAt, updatedAt),
		predictionValues("prediction-2", "pool-id", "user-2", "match-id", 1, 0, createdAt, updatedAt),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	predictions, err := NewPredictionRepository(db).ListByPoolMatch(context.Background(), "pool-id", "match-id")
	if err != nil {
		t.Fatalf("ListByPoolMatch returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListByPoolMatch should close rows")
	}
	if !strings.Contains(db.query, "WHERE p.pool_id = $1 AND p.match_id = $2") || len(db.args) != 2 || db.args[0] != "pool-id" || db.args[1] != "match-id" {
		t.Fatalf("ListByPoolMatch query = %q args = %#v", db.query, db.args)
	}
	if len(predictions) != 2 || predictions[0].ID != "prediction-1" || predictions[1].UserID != "user-2" {
		t.Fatalf("ListByPoolMatch returned unexpected predictions: %#v", predictions)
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

func TestPredictionRepositoryListByPoolMatchErrors(t *testing.T) {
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
				values:  [][]any{predictionValues("prediction-1", "pool-id", "user-id", "match-id", 2, 1, time.Now(), time.Now())},
				scanErr: scanErr,
			}}},
			wantErr: scanErr,
		},
		{
			name: "rows error",
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("prediction-1", "pool-id", "user-id", "match-id", 2, 1, time.Now(), time.Now())},
				err:    rowsErr,
			}}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).ListByPoolMatch(context.Background(), "pool-id", "match-id")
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

func TestPredictionRepositoryListPointTotalsByPoolMapsRows(t *testing.T) {
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("user-1", 8, 2, `{"exact_score":2}`),
		predictionValues("user-2", 5, 1, `{"match_result":1}`),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	totals, err := NewPredictionRepository(db).ListPointTotalsByPool(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPool returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListPointTotalsByPool should close rows")
	}
	if !strings.Contains(db.query, "GROUP BY user_id") || len(db.args) != 1 || db.args[0] != "pool-id" {
		t.Fatalf("ListPointTotalsByPool query = %q args = %#v", db.query, db.args)
	}
	if len(totals) != 2 || totals[0].UserID != "user-1" || totals[0].Points != 8 || totals[1].EventCount != 1 {
		t.Fatalf("ListPointTotalsByPool returned unexpected totals: %#v", totals)
	}
	if totals[0].RuleCounts[domain.ScoringRuleExactScore] != 2 || totals[1].RuleCounts[domain.ScoringRuleMatchResult] != 1 {
		t.Fatalf("ListPointTotalsByPool returned unexpected rule counts: %#v", totals)
	}
}

func TestPredictionRepositoryListPointEventDetailsByPoolUserMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("pool-id", "user-id", "prediction-id", nil, nil, "match-id", int64(1), domain.ScoringRuleExactScore, 5, "Marcador exacto", createdAt),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	details, err := NewPredictionRepository(db).ListPointEventDetailsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointEventDetailsByPoolUser returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListPointEventDetailsByPoolUser should close rows")
	}
	if !strings.Contains(db.query, "FROM point_events pe") ||
		!strings.Contains(db.query, "LEFT JOIN predictions p ON p.id = pe.prediction_id AND p.pool_id = pe.pool_id AND p.user_id = pe.user_id") ||
		len(db.args) != 2 ||
		db.args[0] != "pool-id" ||
		db.args[1] != "user-id" {
		t.Fatalf("ListPointEventDetailsByPoolUser query = %q args = %#v", db.query, db.args)
	}
	if len(details) != 1 || details[0].PredictionID != "prediction-id" || details[0].StandingPredictionID != "" || details[0].MatchID != "match-id" || details[0].MatchNumber != 1 || details[0].Points != 5 {
		t.Fatalf("ListPointEventDetailsByPoolUser returned unexpected details: %#v", details)
	}
}

func TestPredictionRepositoryRankingQueriesErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name string
		call func(*fakePredictionQueryer) error
		db   *fakePredictionQueryer
	}{
		{
			name: "pool totals query error",
			call: func(db *fakePredictionQueryer) error {
				_, err := NewPredictionRepository(db).ListPointTotalsByPool(context.Background(), "pool-id")
				return err
			},
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{err: queryErr}},
		},
		{
			name: "pool totals scan error",
			call: func(db *fakePredictionQueryer) error {
				_, err := NewPredictionRepository(db).ListPointTotalsByPool(context.Background(), "pool-id")
				return err
			},
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values:  [][]any{predictionValues("user-id", 5, 1)},
				scanErr: scanErr,
			}}},
		},
		{
			name: "point details rows error",
			call: func(db *fakePredictionQueryer) error {
				_, err := NewPredictionRepository(db).ListPointEventDetailsByPoolUser(context.Background(), "pool-id", "user-id")
				return err
			},
			db: &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: &fakePredictionRows{
				values: [][]any{predictionValues("pool-id", "user-id", "prediction-id", nil, nil, "match-id", int64(1), domain.ScoringRuleExactScore, 5, "Marcador exacto", time.Now())},
				err:    rowsErr,
			}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call(tt.db)
			if err == nil {
				t.Fatal("expected query error")
			}
		})
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsMapsResultAndEvents(t *testing.T) {
	recordedAt := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	tx := &fakePredictionTx{
		row: predictionRow("pool-id", "match-id", 2, 1, "final", recordedAt),
	}
	db := &fakePredictionQueryer{
		tx: tx,
	}

	result, err := NewPredictionRepository(db).SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "match-id",
		HomeScore:    2,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   recordedAt,
	}, "admin-id", []domain.PointEvent{
		{UserID: "user-id", PredictionID: "prediction-id", RuleCode: domain.ScoringRuleExactScore, Points: 5, Explanation: "Marcador exacto"},
	}, "", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	if result.PoolID != "pool-id" || result.MatchID != "match-id" || result.HomeScore != 2 || result.AwayScore != 1 || result.ResultStatus != "final" || !result.RecordedAt.Equal(recordedAt) {
		t.Fatalf("SaveMatchResultWithPointEvents returned unexpected result: %#v", result)
	}
	if !db.begun || !tx.committed || tx.rolledBack {
		t.Fatalf("SaveMatchResultWithPointEvents transaction state begin/commit/rollback = %v/%v/%v", db.begun, tx.committed, tx.rolledBack)
	}
	if !strings.Contains(tx.query, "FROM match_results") || !strings.Contains(tx.query, "FOR UPDATE") || len(tx.queryArgs) != 2 || tx.queryArgs[0] != "pool-id" || tx.queryArgs[1] != "match-id" {
		t.Fatalf("SaveMatchResultWithPointEvents previous result query = %q args = %#v", tx.query, tx.queryArgs)
	}
	if !strings.Contains(tx.rowQuery, "INSERT INTO match_results") || !strings.Contains(tx.rowQuery, "ON CONFLICT (pool_id, match_id)") {
		t.Fatalf("SaveMatchResultWithPointEvents row query = %q", tx.rowQuery)
	}
	if len(tx.rowArgs) != 7 || tx.rowArgs[0] != "match-id" || tx.rowArgs[4] != "admin-id" || tx.rowArgs[6] != "pool-id" {
		t.Fatalf("SaveMatchResultWithPointEvents row args = %#v", tx.rowArgs)
	}
	if len(tx.execQueries) != 5 ||
		!strings.Contains(tx.execQueries[0], "pg_advisory_xact_lock") ||
		!strings.Contains(tx.execQueries[1], "INSERT INTO audit_logs") ||
		!strings.Contains(tx.execQueries[2], "FROM predictions") ||
		!strings.Contains(tx.execQueries[2], "FOR UPDATE") ||
		!strings.Contains(tx.execQueries[3], "DELETE FROM point_events") ||
		!strings.Contains(tx.execQueries[4], "INSERT INTO point_events") ||
		!strings.Contains(tx.execQueries[4], "ON CONFLICT (pool_id, prediction_id, rule_code)") {
		t.Fatalf("SaveMatchResultWithPointEvents exec queries = %#v", tx.execQueries)
	}
	auditArgs := tx.execArgsHistory[1]
	if len(auditArgs) != 12 ||
		auditArgs[0] != "admin-id" ||
		auditArgs[2] != string(domain.MatchResultAuditActionCreated) ||
		auditArgs[3] != "pool-id" ||
		auditArgs[4] != false ||
		auditArgs[8] != 2 ||
		auditArgs[9] != 1 ||
		auditArgs[10] != "final" {
		t.Fatalf("SaveMatchResultWithPointEvents audit args = %#v", auditArgs)
	}
	userIDs, ok := tx.execArgsHistory[4][1].([]string)
	if !ok || len(userIDs) != 1 || userIDs[0] != "user-id" {
		t.Fatalf("SaveMatchResultWithPointEvents user ids = %#v", tx.execArgsHistory[4][1])
	}
	predictionIDs, ok := tx.execArgsHistory[4][2].([]string)
	if !ok || len(predictionIDs) != 1 || predictionIDs[0] != "prediction-id" {
		t.Fatalf("SaveMatchResultWithPointEvents prediction ids = %#v", tx.execArgsHistory[4][2])
	}
	ruleCodes, ok := tx.execArgsHistory[4][3].([]string)
	if !ok || len(ruleCodes) != 1 || ruleCodes[0] != domain.ScoringRuleExactScore {
		t.Fatalf("SaveMatchResultWithPointEvents rule codes = %#v", tx.execArgsHistory[4][3])
	}
	points, ok := tx.execArgsHistory[4][4].([]int)
	if !ok || len(points) != 1 || points[0] != 5 {
		t.Fatalf("SaveMatchResultWithPointEvents points = %#v", tx.execArgsHistory[4][4])
	}
	explanations, ok := tx.execArgsHistory[4][5].([]string)
	if !ok || len(explanations) != 1 || explanations[0] != "Marcador exacto" {
		t.Fatalf("SaveMatchResultWithPointEvents explanations = %#v", tx.execArgsHistory[4][5])
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsLocksUnderdogBonus(t *testing.T) {
	recordedAt := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	lockedAt := recordedAt.Add(time.Minute)
	tx := &fakePredictionTx{
		row: predictionRow("pool-id", "match-id", 0, 1, "final", recordedAt),
	}
	db := &fakePredictionQueryer{
		tx: tx,
	}

	_, err := NewPredictionRepository(db).SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "match-id",
		HomeScore:    0,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   recordedAt,
	}, "admin-id", nil, "", &domain.MatchUnderdogBonus{LockedAt: &lockedAt})
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	if len(tx.execQueries) != 5 || !strings.Contains(tx.execQueries[4], "UPDATE match_underdog_bonuses") {
		t.Fatalf("SaveMatchResultWithPointEvents underdog lock query = %#v", tx.execQueries)
	}
	lockArgs := tx.execArgsHistory[4]
	if len(lockArgs) != 4 ||
		lockArgs[0] != "pool-id" ||
		lockArgs[1] != "match-id" ||
		lockArgs[2] != lockedAt ||
		lockArgs[3] != recordedAt {
		t.Fatalf("SaveMatchResultWithPointEvents underdog lock args = %#v", lockArgs)
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsAuditsPreviousResult(t *testing.T) {
	previousAt := time.Date(2026, time.June, 11, 21, 0, 0, 0, time.UTC)
	recordedAt := previousAt.Add(time.Hour)
	tx := &fakePredictionTx{
		queryRows: &fakePredictionRows{values: [][]any{
			predictionValues("pool-id", "match-id", 1, 1, "final", previousAt),
		}},
		row: predictionRow("pool-id", "match-id", 2, 1, "final", recordedAt),
	}
	db := &fakePredictionQueryer{
		tx: tx,
	}

	_, err := NewPredictionRepository(db).SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "match-id",
		HomeScore:    2,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   recordedAt,
	}, "admin-id", nil, "", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	if len(tx.execQueries) != 4 ||
		!strings.Contains(tx.execQueries[0], "pg_advisory_xact_lock") ||
		!strings.Contains(tx.execQueries[1], "INSERT INTO audit_logs") ||
		!strings.Contains(tx.execQueries[2], "FOR UPDATE") ||
		!strings.Contains(tx.execQueries[3], "DELETE FROM point_events") {
		t.Fatalf("SaveMatchResultWithPointEvents exec queries = %#v", tx.execQueries)
	}
	auditArgs := tx.execArgsHistory[1]
	if len(auditArgs) != 12 ||
		auditArgs[2] != string(domain.MatchResultAuditActionUpdated) ||
		auditArgs[4] != true ||
		auditArgs[5] != 1 ||
		auditArgs[6] != 1 ||
		auditArgs[7] != "final" ||
		auditArgs[8] != 2 ||
		auditArgs[9] != 1 ||
		auditArgs[10] != "final" {
		t.Fatalf("SaveMatchResultWithPointEvents audit args = %#v", auditArgs)
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsDeletesStandingGroupEvents(t *testing.T) {
	recordedAt := time.Date(2026, time.June, 15, 22, 0, 0, 0, time.UTC)
	tx := &fakePredictionTx{
		row: predictionRow("pool-id", "match-id", 2, 1, "final", recordedAt),
	}
	db := &fakePredictionQueryer{
		tx: tx,
	}

	_, err := NewPredictionRepository(db).SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "match-id",
		HomeScore:    2,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   recordedAt,
	}, "admin-id", nil, "group-a", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	if len(tx.execQueries) != 5 ||
		!strings.Contains(tx.execQueries[4], "USING standing_predictions") ||
		len(tx.execArgsHistory[4]) != 3 ||
		tx.execArgsHistory[4][0] != "pool-id" ||
		tx.execArgsHistory[4][1] != "group-a" ||
		tx.execArgsHistory[4][2] != domain.ScoringRuleGroupPositionExact {
		t.Fatalf("SaveMatchResultWithPointEvents standing delete query/args = %#v %#v", tx.execQueries, tx.execArgsHistory)
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsMapsStandingEvents(t *testing.T) {
	recordedAt := time.Date(2026, time.June, 15, 22, 0, 0, 0, time.UTC)
	tx := &fakePredictionTx{
		row: predictionRow("pool-id", "match-id", 2, 1, "final", recordedAt),
	}
	db := &fakePredictionQueryer{
		tx: tx,
	}

	_, err := NewPredictionRepository(db).SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "match-id",
		HomeScore:    2,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   recordedAt,
	}, "admin-id", []domain.PointEvent{
		{UserID: "user-id", StandingPredictionID: "standing-id", RuleCode: domain.ScoringRuleGroupPositionExact, Points: 6, Explanation: "3 posiciones exactas de grupo"},
	}, "group-a", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	if len(tx.execQueries) != 6 ||
		!strings.Contains(tx.execQueries[5], "INSERT INTO point_events") ||
		!strings.Contains(tx.execQueries[5], "standing_prediction_id") ||
		!strings.Contains(tx.execQueries[5], "ON CONFLICT (pool_id, standing_prediction_id, rule_code)") {
		t.Fatalf("SaveMatchResultWithPointEvents standing event query = %#v", tx.execQueries)
	}
	userIDs, ok := tx.execArgsHistory[5][1].([]string)
	if !ok || len(userIDs) != 1 || userIDs[0] != "user-id" {
		t.Fatalf("SaveMatchResultWithPointEvents standing user ids = %#v", tx.execArgsHistory[5][1])
	}
	standingPredictionIDs, ok := tx.execArgsHistory[5][2].([]string)
	if !ok || len(standingPredictionIDs) != 1 || standingPredictionIDs[0] != "standing-id" {
		t.Fatalf("SaveMatchResultWithPointEvents standing prediction ids = %#v", tx.execArgsHistory[5][2])
	}
	ruleCodes, ok := tx.execArgsHistory[5][3].([]string)
	if !ok || len(ruleCodes) != 1 || ruleCodes[0] != domain.ScoringRuleGroupPositionExact {
		t.Fatalf("SaveMatchResultWithPointEvents standing rule codes = %#v", tx.execArgsHistory[5][3])
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsErrors(t *testing.T) {
	foreignKeyErr := &pgconn.PgError{Code: "23503"}
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		db      *fakePredictionQueryer
		wantErr error
	}{
		{name: "begin error", db: &fakePredictionQueryer{beginErr: queryErr}, wantErr: queryErr},
		{name: "previous query error", db: &fakePredictionQueryer{tx: &fakePredictionTx{queryErr: queryErr}}, wantErr: queryErr},
		{name: "foreign key", db: &fakePredictionQueryer{tx: &fakePredictionTx{row: fakePredictionRow{err: foreignKeyErr}}}, wantErr: domain.ErrInvalidInput},
		{name: "query error", db: &fakePredictionQueryer{tx: &fakePredictionTx{row: fakePredictionRow{err: queryErr}}}, wantErr: queryErr},
		{name: "exec error", db: &fakePredictionQueryer{tx: &fakePredictionTx{row: predictionRow("pool-id", "match-id", 2, 1, "final", time.Now()), execErr: queryErr}}, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPredictionRepository(tt.db).SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{}, "admin-id", nil, "", nil)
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

func TestPredictionRepositoryListStandingsByPoolGroupMapsRows(t *testing.T) {
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	rows := &fakePredictionRows{values: [][]any{
		predictionValues("standing-1", "pool-id", "user-a", "group-a", []string{"team-a", "team-b"}, createdAt, updatedAt),
		predictionValues("standing-2", "pool-id", "user-b", "group-a", []string{"team-b", "team-a"}, createdAt, updatedAt),
	}}
	db := &fakePredictionQueryer{fakeQueryer: fakeQueryer{rows: rows}}

	predictions, err := NewPredictionRepository(db).ListStandingsByPoolGroup(context.Background(), "pool-id", "group-a")
	if err != nil {
		t.Fatalf("ListStandingsByPoolGroup returned error: %v", err)
	}

	if !rows.closed {
		t.Fatal("ListStandingsByPoolGroup should close rows")
	}
	if !strings.Contains(db.query, "FROM standing_predictions") || len(db.args) != 2 || db.args[0] != "pool-id" || db.args[1] != "group-a" {
		t.Fatalf("ListStandingsByPoolGroup query = %q args = %#v", db.query, db.args)
	}
	if len(predictions) != 2 || predictions[0].UserID != "user-a" || predictions[1].TeamIDs[0] != "team-b" {
		t.Fatalf("ListStandingsByPoolGroup returned unexpected predictions: %#v", predictions)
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
	tx       *fakePredictionTx
	beginErr error
	begun    bool
}

func (f *fakePredictionQueryer) QueryRow(_ context.Context, query string, args ...any) Row {
	f.rowQuery = query
	f.rowArgs = args
	return f.row
}

func (f *fakePredictionQueryer) Begin(context.Context) (PredictionTransaction, error) {
	f.begun = true
	if f.beginErr != nil {
		return nil, f.beginErr
	}
	if f.tx == nil {
		f.tx = &fakePredictionTx{}
	}
	return f.tx, nil
}

type fakePredictionTx struct {
	rowQuery        string
	rowArgs         []any
	row             Row
	query           string
	queryArgs       []any
	queries         []string
	queryArgsLog    [][]any
	queryRows       Rows
	queryRowsQueue  []Rows
	queryErr        error
	queryErrQueue   []error
	queryCallCount  int
	execQueries     []string
	execArgsHistory [][]any
	execErr         error
	commitErr       error
	rollbackErr     error
	committed       bool
	rolledBack      bool
}

func (f *fakePredictionTx) Query(_ context.Context, query string, args ...any) (Rows, error) {
	f.query = query
	f.queryArgs = args
	f.queries = append(f.queries, query)
	f.queryArgsLog = append(f.queryArgsLog, args)
	callIndex := f.queryCallCount
	f.queryCallCount++
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	if callIndex < len(f.queryErrQueue) && f.queryErrQueue[callIndex] != nil {
		return nil, f.queryErrQueue[callIndex]
	}
	if callIndex < len(f.queryRowsQueue) {
		return f.queryRowsQueue[callIndex], nil
	}
	if f.queryRows != nil {
		return f.queryRows, nil
	}
	return &fakePredictionRows{}, nil
}

func (f *fakePredictionTx) QueryRow(_ context.Context, query string, args ...any) Row {
	f.rowQuery = query
	f.rowArgs = args
	if f.row == nil {
		return fakePredictionRow{}
	}
	return f.row
}

func (f *fakePredictionTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	f.execQueries = append(f.execQueries, query)
	f.execArgsHistory = append(f.execArgsHistory, args)
	if f.execErr != nil {
		return pgconn.CommandTag{}, f.execErr
	}
	return pgconn.CommandTag{}, nil
}

func (f *fakePredictionTx) Commit(context.Context) error {
	f.committed = true
	return f.commitErr
}

func (f *fakePredictionTx) Rollback(context.Context) error {
	f.rolledBack = true
	return f.rollbackErr
}

type fakePredictionRow struct {
	values []any
	err    error
}

func predictionRow(values ...any) fakePredictionRow {
	return fakePredictionRow{values: predictionValues(values...)}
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
	switch len(values) {
	case 8:
		expanded := make([]any, 0, 9)
		expanded = append(expanded, values[:6]...)
		expanded = append(expanded, predictionOutcomeValue(values[4], values[5]))
		expanded = append(expanded, values[6:]...)
		return expanded
	case 16:
		expanded := make([]any, 0, 17)
		expanded = append(expanded, values[:14]...)
		expanded = append(expanded, predictionOutcomeValue(values[12], values[13]))
		expanded = append(expanded, values[14:]...)
		return expanded
	case 22:
		expanded := make([]any, 0, 38)
		expanded = append(expanded, values[:13]...)
		expanded = append(expanded, []string{}, "", "", "", "national_team")
		expanded = append(expanded, values[13:17]...)
		expanded = append(expanded, []string{}, "", "", "", "national_team")
		expanded = append(expanded, values[17:19]...)
		expanded = append(expanded, nil, nil, nil, nil, nil, nil)
		expanded = append(expanded, values[19:]...)
		return expanded
	case 36:
		expanded := make([]any, 0, 38)
		expanded = append(expanded, values[:13]...)
		expanded = append(expanded, []string{})
		expanded = append(expanded, values[13:21]...)
		expanded = append(expanded, []string{})
		expanded = append(expanded, values[21:]...)
		return expanded
	default:
	}
	return values
}

func predictionOutcomeValue(home any, away any) any {
	if home == nil || away == nil {
		return nil
	}
	homeScore, homeOK := int64Value(home)
	awayScore, awayOK := int64Value(away)
	if !homeOK || !awayOK {
		return nil
	}
	switch {
	case homeScore > awayScore:
		return string(domain.MatchOutcomeHome)
	case awayScore > homeScore:
		return string(domain.MatchOutcomeAway)
	default:
		return string(domain.MatchOutcomeDraw)
	}
}

func int64Value(value any) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int64:
		return typed, true
	default:
		return 0, false
	}
}

func assignPredictionValue(dest any, value any) {
	switch target := dest.(type) {
	case *string:
		*target = value.(string)
	case *int:
		*target = value.(int)
	case *[]string:
		*target = value.([]string)
	case *bool:
		*target = value.(bool)
	case *time.Time:
		*target = value.(time.Time)
	case *sql.NullBool:
		if value == nil {
			*target = sql.NullBool{}
			return
		}
		*target = sql.NullBool{Bool: value.(bool), Valid: true}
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
		integer, ok := int64Value(value)
		if !ok {
			panic("unsupported integer value")
		}
		*target = sql.NullInt64{Int64: integer, Valid: true}
	case *sql.NullFloat64:
		if value == nil {
			*target = sql.NullFloat64{}
			return
		}
		switch typed := value.(type) {
		case float64:
			*target = sql.NullFloat64{Float64: typed, Valid: true}
		case int:
			*target = sql.NullFloat64{Float64: float64(typed), Valid: true}
		case int64:
			*target = sql.NullFloat64{Float64: float64(typed), Valid: true}
		default:
			panic("unsupported float value")
		}
	default:
		panic("unsupported destination")
	}
}
