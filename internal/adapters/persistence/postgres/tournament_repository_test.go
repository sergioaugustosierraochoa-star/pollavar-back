package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5/pgconn"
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
	if worldCup.ThemeTemplate.PrimaryColor != "#0F766E" || worldCup.ThemeTemplate.AccentColor != "#F59E0B" {
		t.Fatalf("unexpected world cup theme template: %#v", worldCup.ThemeTemplate)
	}
	if len(worldCup.Tiebreakers) != 3 || worldCup.Tiebreakers[2] != domain.AdvancementTiebreakerGoalsFor {
		t.Fatalf("unexpected world cup tiebreakers: %#v", worldCup.Tiebreakers)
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
	matchStartsAt := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{
				row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", startsAt, endsAt, "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "A1"),
			}},
			&fakeRows{values: [][]any{
				matchRow("match-1", "tournament-1", "stage-1", "Group Stage", "group", nil, "group-a", "A", int64(1), "team-mexico", "Mexico", "MEX", "MEX", "team-south-africa", "South Africa", "RSA", "ZAF", "MEX", "RSA", matchStartsAt, "Mexico City Stadium", "scheduled"),
			}},
			&fakeRows{values: [][]any{
				advancementRuleRow("rule-1", "tournament-1", "stage-1", "Group Stage", "stage-2", "Round of 32", "top_n_per_group", nil, int64(2), nil, nil, nil, nil, nil, nil, int64(1), "Top 2 per group"),
				advancementRuleRow("rule-2", "tournament-1", "stage-2", "Round of 32", "stage-3", "Round of 16", "match_winner", nil, nil, nil, "match-49", int64(49), "match-57", int64(57), "home", int64(2), "Ganador partido 49"),
			}},
		},
	}

	tournament, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}

	if len(db.argsHistory) != 3 || db.argsHistory[0][0] != "fifa-world-cup-2026" || db.argsHistory[1][0] != "tournament-1" || db.argsHistory[2][0] != "tournament-1" {
		t.Fatalf("GetBySlug args history = %#v, want slug then tournament id twice", db.argsHistory)
	}
	if !strings.Contains(db.queries[0], "WHERE t.slug = $1") {
		t.Fatalf("GetBySlug query should filter by slug: %s", db.queries[0])
	}
	if !strings.Contains(db.queries[1], "FROM matches m") {
		t.Fatalf("GetBySlug should query matches: %s", db.queries[1])
	}
	if !strings.Contains(db.queries[2], "FROM advancement_rules ar") {
		t.Fatalf("GetBySlug should query advancement rules: %s", db.queries[2])
	}
	if tournament.Slug != "fifa-world-cup-2026" {
		t.Fatalf("slug = %q, want fifa-world-cup-2026", tournament.Slug)
	}
	if len(tournament.Tiebreakers) != 3 || tournament.Tiebreakers[0] != domain.AdvancementTiebreakerPoints {
		t.Fatalf("unexpected tournament tiebreakers: %#v", tournament.Tiebreakers)
	}
	if len(tournament.Matches) != 1 {
		t.Fatalf("len(tournament.Matches) = %d, want 1", len(tournament.Matches))
	}
	match := tournament.Matches[0]
	if match.MatchNumber != 1 || match.GroupName != "A" || match.HomeTeam.ShortName != "MEX" || match.AwayTeam.ShortName != "RSA" {
		t.Fatalf("unexpected match mapping: %#v", match)
	}
	if match.HomeSlotConfig.Label != "MEX" || match.AwaySlotConfig.Label != "RSA" {
		t.Fatalf("unexpected match slots: %#v %#v", match.HomeSlotConfig, match.AwaySlotConfig)
	}
	if !match.StartsAt.Equal(matchStartsAt) || match.Venue != "Mexico City Stadium" || match.Status != "scheduled" {
		t.Fatalf("unexpected match details: %#v", match)
	}
	if len(tournament.AdvancementRules) != 2 {
		t.Fatalf("len(tournament.AdvancementRules) = %d, want 2", len(tournament.AdvancementRules))
	}
	rule := tournament.AdvancementRules[0]
	if rule.RuleType != "top_n_per_group" || rule.FromStageName != "Group Stage" || rule.ToStageName != "Round of 32" || rule.Qualifiers != 2 || rule.Label != "Top 2 per group" {
		t.Fatalf("unexpected advancement rule: %#v", rule)
	}
	winnerRule := tournament.AdvancementRules[1]
	if winnerRule.RuleType != "match_winner" || winnerRule.SourceMatchID != "match-49" || winnerRule.SourceMatchNumber != 49 || winnerRule.TargetMatchID != "match-57" || winnerRule.TargetMatchNumber != 57 || winnerRule.TargetSlot != "home" {
		t.Fatalf("unexpected match winner advancement rule: %#v", winnerRule)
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

func TestTournamentRepositoryGetBySlugReturnsMatchQueryError(t *testing.T) {
	queryErr := errors.New("match query failed")
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{
				row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
			}},
		},
		errQueue: []error{nil, queryErr},
	}

	_, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if !errors.Is(err, queryErr) {
		t.Fatalf("err = %v, want match query error", err)
	}
}

func TestTournamentRepositoryGetBySlugReturnsMatchRowsError(t *testing.T) {
	rowsErr := errors.New("match rows failed")
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{
				row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
			}},
			&fakeRows{
				values: [][]any{
					matchRow("match-1", "tournament-1", "stage-1", "Group Stage", "group", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled"),
				},
				err: rowsErr,
			},
		},
	}

	_, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if !errors.Is(err, rowsErr) {
		t.Fatalf("err = %v, want match rows error", err)
	}
}

func TestTournamentRepositoryGetBySlugReturnsMatchScanError(t *testing.T) {
	scanErr := errors.New("match scan failed")
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{
				row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
			}},
			&fakeRows{
				values: [][]any{
					matchRow("match-1", "tournament-1", "stage-1", "Group Stage", "group", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled"),
				},
				scanErr: scanErr,
			},
		},
	}

	_, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if !errors.Is(err, scanErr) {
		t.Fatalf("err = %v, want match scan error", err)
	}
}

func TestTournamentRepositoryGetBySlugReturnsAdvancementRulesQueryError(t *testing.T) {
	queryErr := errors.New("advancement rules query failed")
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{
				row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
			}},
			&fakeRows{},
		},
		errQueue: []error{nil, nil, queryErr},
	}

	_, err := NewTournamentRepository(db).GetBySlug(context.Background(), "fifa-world-cup-2026")
	if !errors.Is(err, queryErr) {
		t.Fatalf("err = %v, want advancement rules query error", err)
	}
}

func TestScanMatchesMapsOptionalFields(t *testing.T) {
	rows := &fakeRows{values: [][]any{
		matchRow("match-1", "tournament-1", "stage-1", "Group Stage", "group", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled"),
	}}

	matches, err := scanMatches(rows)
	if err != nil {
		t.Fatalf("scanMatches returned error: %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("len(matches) = %d, want 1", len(matches))
	}
	match := matches[0]
	if match.MatchNumber != 0 || match.GroupID != "" || match.HomeTeam.ID != "" || match.AwayTeam.ID != "" || !match.StartsAt.IsZero() {
		t.Fatalf("optional fields were not mapped as zero values: %#v", match)
	}
}

func TestScanMatchesReturnsScanError(t *testing.T) {
	scanErr := errors.New("match scan failed")
	rows := &fakeRows{
		values: [][]any{
			matchRow("match-1", "tournament-1", "stage-1", "Group Stage", "group", nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "scheduled"),
		},
		scanErr: scanErr,
	}

	_, err := scanMatches(rows)
	if !errors.Is(err, scanErr) {
		t.Fatalf("err = %v, want scan error", err)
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

func TestTournamentRepositorySaveGeneratedBracket(t *testing.T) {
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{{"saved-match-id"}}},
			&fakeRows{values: [][]any{{"saved-rule-id"}}},
		},
	}

	matches, rules, err := NewTournamentRepository(db).SaveGeneratedBracket(context.Background(), "tournament-1", []domain.Match{{
		ID:             "generated-match-1",
		StageID:        "stage-1",
		StageName:      "Round 1",
		StageType:      domain.StageTypeKnockout,
		StageRoundSize: 2,
		MatchNumber:    10,
		HomeSlot:       "Seed #1",
		AwaySlot:       "Seed #2",
		HomeSlotConfig: domain.MatchSlot{Type: domain.MatchSlotRankingTopN, SourceID: "rule-1", Rank: 1, Label: "Seed #1"},
		AwaySlotConfig: domain.MatchSlot{Type: domain.MatchSlotRankingTopN, SourceID: "rule-1", Rank: 2, Label: "Seed #2"},
	}}, []domain.AdvancementRule{{
		ID:            "generated-rule-1",
		RuleType:      domain.AdvancementRuleMatchWinner,
		FromStageID:   "previous-stage",
		ToStageID:     "stage-1",
		SourceMatchID: "previous-match-id",
		TargetMatchID: "generated-match-1",
		TargetSlot:    "home",
		Priority:      1,
		Label:         "Ganador partido 1",
	}})

	if err != nil {
		t.Fatalf("SaveGeneratedBracket returned error: %v", err)
	}
	if !db.committed || db.rolledBack {
		t.Fatalf("SaveGeneratedBracket should commit without rollback, committed=%v rolledBack=%v", db.committed, db.rolledBack)
	}
	if len(matches) != 1 || matches[0].ID != "saved-match-id" || matches[0].TournamentID != "tournament-1" {
		t.Fatalf("SaveGeneratedBracket returned unexpected matches: %#v", matches)
	}
	if matches[0].Status != domain.MatchStatusScheduled || db.argsHistory[0][16] != domain.MatchStatusScheduled {
		t.Fatalf("SaveGeneratedBracket should default blank match status, match=%#v arg=%#v", matches[0], db.argsHistory[0][16])
	}
	if len(rules) != 1 || rules[0].ID != "saved-rule-id" || rules[0].TargetMatchID != "saved-match-id" {
		t.Fatalf("SaveGeneratedBracket should remap rule target to saved match ID: %#v", rules)
	}
	if len(db.queries) != 2 || !strings.Contains(db.queries[0], "INSERT INTO matches") || !strings.Contains(db.queries[1], "INSERT INTO advancement_rules") {
		t.Fatalf("SaveGeneratedBracket executed unexpected queries: %#v", db.queries)
	}
	if db.argsHistory[1][8] != "saved-match-id" {
		t.Fatalf("advancement rule target arg = %#v, want saved-match-id", db.argsHistory[1][8])
	}
}

func TestTournamentRepositorySaveGeneratedBracketRollsBackOnError(t *testing.T) {
	queryErr := errors.New("insert failed")
	db := &fakeQueryer{errQueue: []error{queryErr}}

	_, _, err := NewTournamentRepository(db).SaveGeneratedBracket(context.Background(), "tournament-1", []domain.Match{{StageID: "stage-1"}}, nil)
	if !errors.Is(err, queryErr) {
		t.Fatalf("SaveGeneratedBracket error = %v, want query error", err)
	}
	if !db.rolledBack || db.committed {
		t.Fatalf("SaveGeneratedBracket should rollback without commit, committed=%v rolledBack=%v", db.committed, db.rolledBack)
	}
}

func TestTournamentRepositoryUpdateMatchSlotOverrideLocksStageBeforeUpdating(t *testing.T) {
	startsAt := time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC)
	endsAt := time.Date(2026, time.July, 19, 23, 59, 59, 0, time.UTC)
	db := &fakeQueryer{
		rowsQueue: []Rows{
			&fakeRows{values: [][]any{{"semifinals", "team-x", "team-z"}}},
			&fakeRows{values: [][]any{{"semi-1"}, {"semi-2"}}},
			&fakeRows{values: [][]any{{int64(1)}}},
			&fakeRows{values: [][]any{{int64(1)}}},
			&fakeRows{values: [][]any{
				row("tournament-1", "FIFA World Cup 2026", "fifa-world-cup-2026", "football", "groups", startsAt, endsAt, nil, nil, nil, nil, nil, nil, nil, nil),
			}},
			&fakeRows{},
			&fakeRows{},
		},
	}

	tournament, err := NewTournamentRepository(db).UpdateMatchSlotOverride(context.Background(), domain.MatchSlotOverride{
		TournamentID: "tournament-1",
		MatchID:      "semi-2",
		HomeTeamID:   "team-a",
		AwayTeamID:   "team-z",
		ActorUserID:  "admin-id",
		Reason:       "manual correction",
	})
	if err != nil {
		t.Fatalf("UpdateMatchSlotOverride returned error: %v", err)
	}

	if !db.committed || db.rolledBack {
		t.Fatalf("UpdateMatchSlotOverride should commit without rollback, committed=%v rolledBack=%v", db.committed, db.rolledBack)
	}
	if tournament.ID != "tournament-1" {
		t.Fatalf("UpdateMatchSlotOverride returned unexpected tournament: %#v", tournament)
	}
	if len(db.queries) < 5 {
		t.Fatalf("UpdateMatchSlotOverride executed too few queries: %#v", db.queries)
	}
	if !strings.Contains(db.queries[0], "FROM matches") || !strings.Contains(db.queries[0], "AND id = $2") {
		t.Fatalf("first query should read target match: %s", db.queries[0])
	}
	if !strings.Contains(db.queries[1], "FOR UPDATE") || !strings.Contains(db.queries[1], "ORDER BY id") {
		t.Fatalf("second query should lock stage matches before updates: %s", db.queries[1])
	}
	if len(db.execQueries) < 3 || !strings.Contains(db.execQueries[0], "UPDATE matches") || !strings.Contains(db.execQueries[1], "UPDATE matches") || !strings.Contains(db.execQueries[2], "INSERT INTO audit_logs") {
		t.Fatalf("unexpected exec order: %#v", db.execQueries)
	}
}

type fakeQueryer struct {
	query       string
	queries     []string
	args        []any
	argsHistory [][]any
	execQueries []string
	execArgs    [][]any
	rows        Rows
	rowsQueue   []Rows
	err         error
	errQueue    []error
	callCount   int
	committed   bool
	rolledBack  bool
}

func (f *fakeQueryer) Query(_ context.Context, query string, args ...any) (Rows, error) {
	f.query = query
	f.queries = append(f.queries, query)
	f.args = args
	f.argsHistory = append(f.argsHistory, args)
	callIndex := f.callCount
	f.callCount++
	if f.err != nil {
		return nil, f.err
	}
	if callIndex < len(f.errQueue) && f.errQueue[callIndex] != nil {
		return nil, f.errQueue[callIndex]
	}
	if callIndex < len(f.rowsQueue) {
		return f.rowsQueue[callIndex], nil
	}

	return f.rows, nil
}

func (f *fakeQueryer) Begin(context.Context) (PredictionTransaction, error) {
	return &fakeTournamentTx{fakeQueryer: f}, nil
}

type fakeTournamentTx struct {
	*fakeQueryer
}

func (f *fakeTournamentTx) QueryRow(context.Context, string, ...any) Row {
	return &fakeRows{}
}

func (f *fakeTournamentTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	f.execQueries = append(f.execQueries, query)
	f.execArgs = append(f.execArgs, args)
	return pgconn.CommandTag{}, nil
}

func (f *fakeTournamentTx) Commit(context.Context) error {
	f.committed = true
	return nil
}

func (f *fakeTournamentTx) Rollback(context.Context) error {
	if !f.committed {
		f.rolledBack = true
	}
	return nil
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
	if len(values) == 15 {
		expanded := make([]any, 0, 27)
		expanded = append(expanded, values[:7]...)
		expanded = append(expanded, "", "", "", "#0F766E", "#111827", "#F59E0B", []string{"points", "goal_difference", "goals_for"})
		expanded = append(expanded, values[7:14]...)
		expanded = append(expanded, []string{}, "", "", "", "national_team")
		expanded = append(expanded, values[14:]...)
		return expanded
	}

	return values
}

func matchRow(values ...any) []any {
	if len(values) == 22 {
		expanded := make([]any, 0, 38)
		expanded = append(expanded, values[:13]...)
		expanded = append(expanded, []string{}, "", "", "", "national_team")
		expanded = append(expanded, values[13:17]...)
		expanded = append(expanded, []string{}, "", "", "", "national_team")
		expanded = append(expanded, values[17:19]...)
		expanded = append(expanded, nil, nil, nil, nil, nil, nil)
		expanded = append(expanded, values[19:]...)
		return expanded
	}

	return values
}

func advancementRuleRow(values ...any) []any {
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
	case *[]string:
		if value == nil {
			*target = nil
			return
		}
		*target = value.([]string)
	default:
		panic("unsupported destination")
	}
}
