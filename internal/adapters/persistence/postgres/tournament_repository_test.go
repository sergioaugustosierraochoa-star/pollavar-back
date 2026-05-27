package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestTournamentRepositoryListMapsRows(t *testing.T) {
	startsAt := time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC)
	endsAt := time.Date(2026, time.July, 19, 23, 59, 59, 0, time.UTC)
	db := &fakeQueryer{
		rows: &fakeRows{values: [][]any{
			row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", startsAt, endsAt, "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "A1"),
			row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", startsAt, endsAt, "group-a", "A", int64(1), "team-south-africa", "South Africa", "RSA", nil, "A2"),
			row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", startsAt, endsAt, "group-b", "B", int64(2), nil, nil, nil, nil, nil),
			row("tournament-2", "Empty Cup", "empty-cup", "football", "league", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
		}},
	}

	tournaments, err := NewTournamentRepository(db).List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}

	if len(db.args) != 0 {
		t.Fatalf("List args = %#v, want none", db.args)
	}
	if !strings.Contains(db.query, "ORDER BY t.starts_at") {
		t.Fatalf("List query should use list ordering: %s", db.query)
	}
	if len(tournaments) != 2 {
		t.Fatalf("len(tournaments) = %d, want 2", len(tournaments))
	}

	worldCup := tournaments[0]
	if worldCup.ID != "tournament-1" || worldCup.Name != "FIFA World Cup 2026" || worldCup.Slug != "fifa-world-cup-2026" {
		t.Fatalf("unexpected world cup mapping: %#v", worldCup)
	}
	if !worldCup.StartsAt.Equal(startsAt) || !worldCup.EndsAt.Equal(endsAt) {
		t.Fatalf("unexpected world cup dates: %#v", worldCup)
	}
	if len(worldCup.Groups) != 2 {
		t.Fatalf("len(worldCup.Groups) = %d, want 2", len(worldCup.Groups))
	}
	if len(worldCup.Groups[0].Teams) != 2 {
		t.Fatalf("len(worldCup.Groups[0].Teams) = %d, want 2", len(worldCup.Groups[0].Teams))
	}
	if worldCup.Groups[0].Teams[1].CountryCode != "" {
		t.Fatalf("country code = %q, want empty", worldCup.Groups[0].Teams[1].CountryCode)
	}
	if len(worldCup.Groups[1].Teams) != 0 {
		t.Fatalf("len(worldCup.Groups[1].Teams) = %d, want 0", len(worldCup.Groups[1].Teams))
	}

	emptyCup := tournaments[1]
	if emptyCup.StartsAt != (time.Time{}) || emptyCup.EndsAt != (time.Time{}) {
		t.Fatalf("empty cup dates = %v/%v, want zero values", emptyCup.StartsAt, emptyCup.EndsAt)
	}
	if len(emptyCup.Groups) != 0 {
		t.Fatalf("len(emptyCup.Groups) = %d, want 0", len(emptyCup.Groups))
	}
}

func TestTournamentRepositoryGetBySlugMapsTournament(t *testing.T) {
	startsAt := time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC)
	endsAt := time.Date(2026, time.July, 19, 23, 59, 59, 0, time.UTC)
	db := &fakeQueryer{
		rows: &fakeRows{values: [][]any{
			row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", startsAt, endsAt, "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "A1"),
		}},
	}

	tournament, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}

	if len(db.args) != 1 || db.args[0] != "fifa-world-cup-2026" {
		t.Fatalf("GetBySlug args = %#v, want slug", db.args)
	}
	if !strings.Contains(db.query, "WHERE t.slug = $1") {
		t.Fatalf("GetBySlug query should filter by slug: %s", db.query)
	}
	if tournament.Slug != "fifa-world-cup-2026" {
		t.Fatalf("slug = %q, want fifa-world-cup-2026", tournament.Slug)
	}
}

func TestTournamentRepositoryGetBySlugNotFound(t *testing.T) {
	db := &fakeQueryer{rows: &fakeRows{}}

	_, err := NewTournamentRepository(db).GetBySlug(context.Background(), "missing")
	if !errors.Is(err, domain.ErrTournamentNotFound) {
		t.Fatalf("err = %v, want ErrTournamentNotFound", err)
	}
}

func TestTournamentRepositoryGetBySlugReturnsQueryError(t *testing.T) {
	queryErr := errors.New("query failed")
	db := &fakeQueryer{err: queryErr}

	_, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if !errors.Is(err, queryErr) {
		t.Fatalf("err = %v, want query error", err)
	}
}

func TestTournamentRepositoryQueryError(t *testing.T) {
	queryErr := errors.New("query failed")
	db := &fakeQueryer{err: queryErr}

	_, err := NewTournamentRepository(db).List(context.Background())
	if !errors.Is(err, queryErr) {
		t.Fatalf("err = %v, want query error", err)
	}
}

func TestTournamentRepositoryScanError(t *testing.T) {
	scanErr := errors.New("scan failed")
	db := &fakeQueryer{rows: &fakeRows{
		values:  [][]any{row("tournament-1", "World Cup", "world-cup", "football", "groups", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)},
		scanErr: scanErr,
	}}

	_, err := NewTournamentRepository(db).List(context.Background())
	if !errors.Is(err, scanErr) {
		t.Fatalf("err = %v, want scan error", err)
	}
}

func TestTournamentRepositoryRowsError(t *testing.T) {
	rowsErr := errors.New("rows failed")
	db := &fakeQueryer{rows: &fakeRows{
		values: [][]any{row("tournament-1", "World Cup", "world-cup", "football", "groups", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)},
		err:    rowsErr,
	}}

	_, err := NewTournamentRepository(db).List(context.Background())
	if !errors.Is(err, rowsErr) {
		t.Fatalf("err = %v, want rows error", err)
	}
}

type fakeQueryer struct {
	query string
	args  []any
	rows  Rows
	err   error
}

func (f *fakeQueryer) Query(_ context.Context, query string, args ...any) (Rows, error) {
	f.query = query
	f.args = args
	if f.err != nil {
		return nil, f.err
	}

	return f.rows, nil
}

type fakeRows struct {
	values  [][]any
	index   int
	closed  bool
	scanErr error
	err     error
}

func (f *fakeRows) Close() {
	f.closed = true
}

func (f *fakeRows) Err() error {
	return f.err
}

func (f *fakeRows) Next() bool {
	return f.index < len(f.values)
}

func (f *fakeRows) Scan(dest ...any) error {
	if f.scanErr != nil {
		return f.scanErr
	}
	values := f.values[f.index]
	f.index++
	for i := range dest {
		assign(dest[i], values[i])
	}

	return nil
}

func row(values ...any) []any {
	return values
}

func assign(dest any, value any) {
	switch target := dest.(type) {
	case *string:
		*target = value.(string)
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
