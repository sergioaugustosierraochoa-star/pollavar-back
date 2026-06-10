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

func TestPoolRepositoryCreateMapsPool(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{row: poolRow(
		"pool-id",
		"tournament-id",
		"Mundial",
		"Oficina",
		"ABC123",
		int64(5000000),
		"COP",
		"user-id",
		6,
		"user-id",
		now,
		now,
		"participant-id",
		"pool-id",
		"user-id",
		"pool_admin",
		"pending",
		true,
		now,
	)}

	pool, err := NewPoolRepository(db).Create(context.Background(), domain.Pool{
		TournamentID:                "tournament-id",
		Name:                        "Mundial",
		Description:                 "Oficina",
		InviteCode:                  "ABC123",
		EntryFeeCents:               5000000,
		Currency:                    "COP",
		CollectionResponsibleUserID: " user-id ",
		PredictionCloseHoursBefore:  6,
		CreatedBy:                   "user-id",
		CreatedAt:                   now,
		UpdatedAt:                   now,
		Theme: domain.PoolTheme{
			DisplayName:    "Oficina FC",
			LogoURL:        "https://cdn.example.com/logo.png",
			BannerURL:      "/assets/banner.png",
			MascotURL:      "",
			PrimaryColor:   "#0F766E",
			SecondaryColor: "#111827",
			AccentColor:    "#F59E0B",
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		ScoringRules: domain.DefaultScoringRules(),
	}, domain.PoolParticipant{
		UserID:        "user-id",
		Role:          domain.PoolParticipantRoleAdmin,
		PaymentStatus: domain.PaymentStatusPending,
		PrizeEligible: true,
		JoinedAt:      now,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if pool.ID != "pool-id" || pool.Participants[0].Role != domain.PoolParticipantRoleAdmin || pool.CurrentUserRole != domain.PoolParticipantRoleAdmin {
		t.Fatalf("Create returned unexpected pool: %#v", pool)
	}
	if !strings.Contains(db.queryRow, "INSERT INTO pools") {
		t.Fatalf("Create query = %q, want insert pools", db.queryRow)
	}
	if len(db.queryRowArgs) != 29 || db.queryRowArgs[2] != "Oficina" || db.queryRowArgs[6] != "user-id" || db.queryRowArgs[16] != "Oficina FC" || db.queryRowArgs[28] != float64(domain.DefaultPrizePoolPercentage) {
		t.Fatalf("Create args = %#v", db.queryRowArgs)
	}
	codes, ok := db.queryRowArgs[25].([]string)
	if !ok || len(codes) != 5 || codes[0] != domain.ScoringRuleExactScore || codes[1] != domain.ScoringRuleScoreDifference || codes[2] != domain.ScoringRuleMatchResult || codes[3] != domain.ScoringRuleGroupPositionExact || codes[4] != domain.ScoringRuleUnderdogBonus {
		t.Fatalf("Create scoring rule codes = %#v", db.queryRowArgs[25])
	}
	points, ok := db.queryRowArgs[26].([]int)
	if !ok || len(points) != 5 || points[0] != 5 || points[1] != 2 || points[2] != 3 || points[3] != 2 || points[4] != 2 {
		t.Fatalf("Create scoring rule points = %#v", db.queryRowArgs[26])
	}
	enabled, ok := db.queryRowArgs[27].([]bool)
	if !ok || len(enabled) != 5 || !enabled[0] || !enabled[1] || !enabled[2] || !enabled[3] || enabled[4] {
		t.Fatalf("Create scoring rule enabled flags = %#v", db.queryRowArgs[27])
	}
	if !strings.Contains(db.queryRow, "INSERT INTO scoring_rules") {
		t.Fatalf("Create query = %q, want insert scoring rules", db.queryRow)
	}
}

func TestPoolRepositoryListScoringRulesMapsRules(t *testing.T) {
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		poolValues(domain.ScoringRuleExactScore, 5, true),
		poolValues(domain.ScoringRuleScoreDifference, 2, true),
		poolValues(domain.ScoringRuleMatchResult, 3, false),
		poolValues(domain.ScoringRuleGroupPositionExact, 2, true),
	}}}

	rules, err := NewPoolRepository(db).ListScoringRules(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListScoringRules returned error: %v", err)
	}

	if len(rules) != 4 ||
		rules[0].Code != domain.ScoringRuleExactScore ||
		rules[0].Points != 5 ||
		!rules[0].Enabled ||
		rules[1].Code != domain.ScoringRuleScoreDifference ||
		rules[1].Points != 2 ||
		!rules[1].Enabled ||
		rules[2].Code != domain.ScoringRuleMatchResult ||
		rules[2].Points != 3 ||
		rules[2].Enabled ||
		rules[3].Code != domain.ScoringRuleGroupPositionExact ||
		rules[3].Points != 2 ||
		!rules[3].Enabled {
		t.Fatalf("ListScoringRules returned unexpected rules: %#v", rules)
	}
	if !strings.Contains(db.query, "FROM scoring_rules") {
		t.Fatalf("ListScoringRules query = %q, want scoring_rules", db.query)
	}
	if len(db.queryArgs) != 1 || db.queryArgs[0] != "pool-id" {
		t.Fatalf("ListScoringRules args = %#v", db.queryArgs)
	}
}

func TestPoolRepositoryReplaceScoringRulesMapsRules(t *testing.T) {
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		poolValues(domain.ScoringRuleExactScore, 7, true),
		poolValues(domain.ScoringRuleScoreDifference, 3, true),
		poolValues(domain.ScoringRuleMatchResult, 2, false),
		poolValues(domain.ScoringRuleGroupPositionExact, 4, true),
	}}}

	rules, err := NewPoolRepository(db).ReplaceScoringRules(context.Background(), " pool-id ", []domain.ScoringRule{
		{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: true},
		{Code: domain.ScoringRuleScoreDifference, Points: 3, Enabled: true},
		{Code: domain.ScoringRuleMatchResult, Points: 2, Enabled: false},
		{Code: domain.ScoringRuleGroupPositionExact, Points: 4, Enabled: true},
	})
	if err != nil {
		t.Fatalf("ReplaceScoringRules returned error: %v", err)
	}

	if len(rules) != 4 ||
		rules[0].Code != domain.ScoringRuleExactScore ||
		rules[0].Points != 7 ||
		!rules[0].Enabled ||
		rules[1].Code != domain.ScoringRuleScoreDifference ||
		rules[1].Points != 3 ||
		!rules[1].Enabled ||
		rules[2].Code != domain.ScoringRuleMatchResult ||
		rules[2].Points != 2 ||
		rules[2].Enabled ||
		rules[3].Code != domain.ScoringRuleGroupPositionExact ||
		rules[3].Points != 4 ||
		!rules[3].Enabled {
		t.Fatalf("ReplaceScoringRules returned unexpected rules: %#v", rules)
	}
	if !strings.Contains(db.query, "INSERT INTO scoring_rules") || !strings.Contains(db.query, "ON CONFLICT (pool_id, code) DO UPDATE") {
		t.Fatalf("ReplaceScoringRules query = %q, want upsert", db.query)
	}
	if len(db.queryArgs) != 4 || db.queryArgs[0] != "pool-id" {
		t.Fatalf("ReplaceScoringRules args = %#v", db.queryArgs)
	}
	codes, ok := db.queryArgs[1].([]string)
	if !ok || len(codes) != 4 || codes[0] != domain.ScoringRuleExactScore || codes[1] != domain.ScoringRuleScoreDifference || codes[2] != domain.ScoringRuleMatchResult || codes[3] != domain.ScoringRuleGroupPositionExact {
		t.Fatalf("ReplaceScoringRules codes = %#v", db.queryArgs[1])
	}
	points, ok := db.queryArgs[2].([]int)
	if !ok || len(points) != 4 || points[0] != 7 || points[1] != 3 || points[2] != 2 || points[3] != 4 {
		t.Fatalf("ReplaceScoringRules points = %#v", db.queryArgs[2])
	}
	enabled, ok := db.queryArgs[3].([]bool)
	if !ok || len(enabled) != 4 || !enabled[0] || !enabled[1] || enabled[2] || !enabled[3] {
		t.Fatalf("ReplaceScoringRules enabled flags = %#v", db.queryArgs[3])
	}
}

func TestPoolRepositoryScoringRulesErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		run     func(*fakePoolQueryer) ([]domain.ScoringRule, error)
		db      *fakePoolQueryer
		wantErr error
	}{
		{
			name: "list query",
			run: func(db *fakePoolQueryer) ([]domain.ScoringRule, error) {
				return NewPoolRepository(db).ListScoringRules(context.Background(), "pool-id")
			},
			db:      &fakePoolQueryer{queryErr: queryErr},
			wantErr: queryErr,
		},
		{
			name: "list scan",
			run: func(db *fakePoolQueryer) ([]domain.ScoringRule, error) {
				return NewPoolRepository(db).ListScoringRules(context.Background(), "pool-id")
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{poolValues(domain.ScoringRuleExactScore, 5, true)}, scanErr: scanErr}},
			wantErr: scanErr,
		},
		{
			name: "list rows",
			run: func(db *fakePoolQueryer) ([]domain.ScoringRule, error) {
				return NewPoolRepository(db).ListScoringRules(context.Background(), "pool-id")
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}},
			wantErr: rowsErr,
		},
		{
			name: "replace query",
			run: func(db *fakePoolQueryer) ([]domain.ScoringRule, error) {
				return NewPoolRepository(db).ReplaceScoringRules(context.Background(), "pool-id", domain.DefaultScoringRules())
			},
			db:      &fakePoolQueryer{queryErr: queryErr},
			wantErr: queryErr,
		},
		{
			name: "replace scan",
			run: func(db *fakePoolQueryer) ([]domain.ScoringRule, error) {
				return NewPoolRepository(db).ReplaceScoringRules(context.Background(), "pool-id", domain.DefaultScoringRules())
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{poolValues(domain.ScoringRuleExactScore, 5, true)}, scanErr: scanErr}},
			wantErr: scanErr,
		},
		{
			name: "replace rows",
			run: func(db *fakePoolQueryer) ([]domain.ScoringRule, error) {
				return NewPoolRepository(db).ReplaceScoringRules(context.Background(), "pool-id", domain.DefaultScoringRules())
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.run(tt.db)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("scoring rules error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryListPredictionSettingsOverridesMapsOverrides(t *testing.T) {
	now := time.Date(2026, time.June, 1, 12, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		predictionSettingsOverrideValues(
			"override-id",
			"pool-id",
			"stage",
			sql.NullString{String: "stage-id", Valid: true},
			sql.NullString{},
			sql.NullString{String: "outcome", Valid: true},
			sql.NullString{String: "cumulative", Valid: true},
			sql.NullBool{Bool: true, Valid: true},
			sql.NullInt64{Int64: 5, Valid: true},
			now,
			now,
		),
	}}}

	overrides, err := NewPoolRepository(db).ListPredictionSettingsOverrides(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListPredictionSettingsOverrides returned error: %v", err)
	}

	if len(overrides) != 1 ||
		overrides[0].ID != "override-id" ||
		overrides[0].ScopeType != domain.PredictionSettingsOverrideScopeStage ||
		overrides[0].StageID != "stage-id" ||
		overrides[0].PredictionMode == nil ||
		*overrides[0].PredictionMode != domain.PredictionModeOutcome ||
		overrides[0].MatchResultScoringMode == nil ||
		*overrides[0].MatchResultScoringMode != domain.MatchResultScoringModeCumulative ||
		overrides[0].UnderdogBonusEnabled == nil ||
		!*overrides[0].UnderdogBonusEnabled ||
		overrides[0].UnderdogBonusPoints == nil ||
		*overrides[0].UnderdogBonusPoints != 5 {
		t.Fatalf("ListPredictionSettingsOverrides returned unexpected overrides: %#v", overrides)
	}
	if !strings.Contains(db.query, "FROM pool_prediction_settings_overrides") {
		t.Fatalf("ListPredictionSettingsOverrides query = %q", db.query)
	}
	if len(db.queryArgs) != 1 || db.queryArgs[0] != "pool-id" {
		t.Fatalf("ListPredictionSettingsOverrides args = %#v", db.queryArgs)
	}
}

func TestPoolRepositoryReplacePredictionSettingsOverridesMapsOverrides(t *testing.T) {
	now := time.Date(2026, time.June, 1, 12, 0, 0, 0, time.UTC)
	predictionMode := domain.PredictionModeOutcome
	scoringMode := domain.MatchResultScoringModeCumulative
	underdogEnabled := true
	underdogPoints := 5
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		predictionSettingsOverrideValues(
			"override-id",
			"pool-id",
			"stage",
			sql.NullString{String: "stage-id", Valid: true},
			sql.NullString{},
			sql.NullString{String: "outcome", Valid: true},
			sql.NullString{String: "cumulative", Valid: true},
			sql.NullBool{Bool: true, Valid: true},
			sql.NullInt64{Int64: 5, Valid: true},
			now,
			now,
		),
	}}}

	overrides, err := NewPoolRepository(db).ReplacePredictionSettingsOverrides(context.Background(), " pool-id ", []domain.PredictionSettingsOverride{{
		ScopeType:              domain.PredictionSettingsOverrideScopeStage,
		StageID:                "stage-id",
		PredictionMode:         &predictionMode,
		MatchResultScoringMode: &scoringMode,
		UnderdogBonusEnabled:   &underdogEnabled,
		UnderdogBonusPoints:    &underdogPoints,
		CreatedAt:              now,
		UpdatedAt:              now,
	}})
	if err != nil {
		t.Fatalf("ReplacePredictionSettingsOverrides returned error: %v", err)
	}

	if len(overrides) != 1 || overrides[0].ID != "override-id" {
		t.Fatalf("ReplacePredictionSettingsOverrides returned unexpected overrides: %#v", overrides)
	}
	if !strings.Contains(db.query, "DELETE FROM pool_prediction_settings_overrides") || !strings.Contains(db.query, "INSERT INTO pool_prediction_settings_overrides") {
		t.Fatalf("ReplacePredictionSettingsOverrides query = %q", db.query)
	}
	if len(db.queryArgs) != 10 || db.queryArgs[0] != "pool-id" {
		t.Fatalf("ReplacePredictionSettingsOverrides args = %#v", db.queryArgs)
	}
	scopeTypes, ok := db.queryArgs[1].([]string)
	if !ok || len(scopeTypes) != 1 || scopeTypes[0] != "stage" {
		t.Fatalf("ReplacePredictionSettingsOverrides scope types = %#v", db.queryArgs[1])
	}
	stageIDs, ok := db.queryArgs[2].([]string)
	if !ok || len(stageIDs) != 1 || stageIDs[0] != "stage-id" {
		t.Fatalf("ReplacePredictionSettingsOverrides stage IDs = %#v", db.queryArgs[2])
	}
	predictionModes, ok := db.queryArgs[4].([]string)
	if !ok || len(predictionModes) != 1 || predictionModes[0] != "outcome" {
		t.Fatalf("ReplacePredictionSettingsOverrides prediction modes = %#v", db.queryArgs[4])
	}
	enabled, ok := db.queryArgs[6].([]string)
	if !ok || len(enabled) != 1 || enabled[0] != "true" {
		t.Fatalf("ReplacePredictionSettingsOverrides enabled = %#v", db.queryArgs[6])
	}
	points, ok := db.queryArgs[7].([]string)
	if !ok || len(points) != 1 || points[0] != "5" {
		t.Fatalf("ReplacePredictionSettingsOverrides points = %#v", db.queryArgs[7])
	}
}

func TestPoolRepositoryUpdatePredictionSettings(t *testing.T) {
	now := time.Date(2026, time.June, 4, 12, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{row: fakePoolRow{values: []any{"pool-id"}}}

	err := NewPoolRepository(db).UpdatePredictionSettings(
		context.Background(),
		" pool-id ",
		domain.PredictionModeOutcome,
		domain.MatchResultScoringModeCumulative,
		now,
	)
	if err != nil {
		t.Fatalf("UpdatePredictionSettings returned error: %v", err)
	}

	if !strings.Contains(db.queryRow, "UPDATE pools") || !strings.Contains(db.queryRow, "prediction_mode") {
		t.Fatalf("UpdatePredictionSettings query = %q, want pools update", db.queryRow)
	}
	if len(db.queryRowArgs) != 4 ||
		db.queryRowArgs[0] != "pool-id" ||
		db.queryRowArgs[1] != string(domain.PredictionModeOutcome) ||
		db.queryRowArgs[2] != string(domain.MatchResultScoringModeCumulative) ||
		db.queryRowArgs[3] != now {
		t.Fatalf("UpdatePredictionSettings args = %#v", db.queryRowArgs)
	}
}

func TestPoolRepositoryUpdatePredictionSettingsErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "not found", rowErr: pgx.ErrNoRows, wantErr: domain.ErrPoolNotFound},
		{name: "query", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePoolQueryer{row: fakePoolRow{err: tt.rowErr}}

			err := NewPoolRepository(db).UpdatePredictionSettings(
				context.Background(),
				"pool-id",
				domain.PredictionModeOutcome,
				domain.MatchResultScoringModeCumulative,
				time.Now(),
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdatePredictionSettings error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryUpdateTheme(t *testing.T) {
	createdAt := time.Date(2026, time.June, 5, 9, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	db := &fakePoolQueryer{row: fakePoolRow{values: []any{"pool-id"}}}

	err := NewPoolRepository(db).UpdateTheme(context.Background(), " pool-id ", domain.PoolTheme{
		DisplayName:    " Mundialistas ",
		LogoURL:        " https://cdn.example.com/logo.png ",
		BannerURL:      " /assets/banner.png ",
		MascotURL:      "",
		PrimaryColor:   "#007A3D",
		SecondaryColor: "#101828",
		AccentColor:    "#C8A45D",
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	})
	if err != nil {
		t.Fatalf("UpdateTheme returned error: %v", err)
	}

	if !strings.Contains(db.queryRow, "INSERT INTO pool_themes") || !strings.Contains(db.queryRow, "ON CONFLICT (pool_id)") {
		t.Fatalf("UpdateTheme query = %q, want theme upsert", db.queryRow)
	}
	if len(db.queryRowArgs) != 10 ||
		db.queryRowArgs[0] != "pool-id" ||
		db.queryRowArgs[1] != "Mundialistas" ||
		db.queryRowArgs[2] != "https://cdn.example.com/logo.png" ||
		db.queryRowArgs[3] != "/assets/banner.png" ||
		db.queryRowArgs[4] != nil ||
		db.queryRowArgs[5] != "#007A3D" ||
		db.queryRowArgs[6] != "#101828" ||
		db.queryRowArgs[7] != "#C8A45D" ||
		db.queryRowArgs[8] != createdAt ||
		db.queryRowArgs[9] != updatedAt {
		t.Fatalf("UpdateTheme args = %#v", db.queryRowArgs)
	}
}

func TestPoolRepositoryUpdateThemeErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "not found", rowErr: pgx.ErrNoRows, wantErr: domain.ErrPoolNotFound},
		{name: "query", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePoolQueryer{row: fakePoolRow{err: tt.rowErr}}

			err := NewPoolRepository(db).UpdateTheme(context.Background(), "pool-id", domain.PoolTheme{
				DisplayName:    "Tema",
				PrimaryColor:   "#0F766E",
				SecondaryColor: "#111827",
				AccentColor:    "#F59E0B",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateTheme error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryListPrizeRulesMapsRules(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		prizeRuleValues("rule-1", "pool-id", domain.PrizeRuleRanking, 1, 70.0, int64(0), "COP", "Primero", now),
		prizeRuleValues("rule-2", "pool-id", domain.PrizeRuleRanking, 2, 30.0, int64(0), "COP", "Segundo", now.Add(time.Minute)),
	}}}

	rules, err := NewPoolRepository(db).ListPrizeRules(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListPrizeRules returned error: %v", err)
	}

	if len(rules) != 2 ||
		rules[0].ID != "rule-1" ||
		rules[0].Position != 1 ||
		rules[0].Percentage != 70 ||
		rules[0].Currency != "COP" ||
		!rules[0].CreatedAt.Equal(now) ||
		rules[1].Position != 2 {
		t.Fatalf("ListPrizeRules returned unexpected rules: %#v", rules)
	}
	if !strings.Contains(db.query, "FROM prize_rules") || !strings.Contains(db.query, "prize_type = 'ranking'") {
		t.Fatalf("ListPrizeRules query = %q, want ranking prize rules", db.query)
	}
	if len(db.queryArgs) != 1 || db.queryArgs[0] != "pool-id" {
		t.Fatalf("ListPrizeRules args = %#v", db.queryArgs)
	}
}

func TestPoolRepositoryReplacePrizeRulesMapsRules(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		prizeRuleValues("rule-1", "pool-id", domain.PrizeRuleRanking, 1, 70.0, int64(0), "COP", "Primero", now),
		prizeRuleValues("rule-2", "pool-id", domain.PrizeRuleRanking, 2, 30.0, int64(0), "COP", "Segundo", now.Add(time.Minute)),
	}}}

	rules, err := NewPoolRepository(db).ReplacePrizeRules(context.Background(), " pool-id ", []domain.PrizeRule{
		{Position: 1, Percentage: 70, Currency: "COP", Description: "Primero"},
		{Position: 2, Percentage: 30, Currency: "COP", Description: "Segundo"},
	})
	if err != nil {
		t.Fatalf("ReplacePrizeRules returned error: %v", err)
	}

	if len(rules) != 2 || rules[0].Position != 1 || rules[1].Position != 2 {
		t.Fatalf("ReplacePrizeRules returned unexpected rules: %#v", rules)
	}
	if db.tx == nil || len(db.tx.execQueries) != 1 || !strings.Contains(db.tx.execQueries[0], "DELETE FROM prize_rules") {
		t.Fatalf("ReplacePrizeRules exec queries = %#v, want delete", db.tx.execQueries)
	}
	if !strings.Contains(db.tx.query, "INSERT INTO prize_rules") {
		t.Fatalf("ReplacePrizeRules query = %q, want insert", db.tx.query)
	}
	if len(db.tx.queryArgs) != 5 || db.tx.queryArgs[0] != "pool-id" || db.tx.queryArgs[1] != "COP" {
		t.Fatalf("ReplacePrizeRules args = %#v", db.tx.queryArgs)
	}
	positions, ok := db.tx.queryArgs[2].([]int)
	if !ok || len(positions) != 2 || positions[0] != 1 || positions[1] != 2 {
		t.Fatalf("ReplacePrizeRules positions = %#v", db.tx.queryArgs[2])
	}
	percentages, ok := db.tx.queryArgs[3].([]float64)
	if !ok || len(percentages) != 2 || percentages[0] != 70 || percentages[1] != 30 {
		t.Fatalf("ReplacePrizeRules percentages = %#v", db.tx.queryArgs[3])
	}
	descriptions, ok := db.tx.queryArgs[4].([]string)
	if !ok || len(descriptions) != 2 || descriptions[0] != "Primero" || descriptions[1] != "Segundo" {
		t.Fatalf("ReplacePrizeRules descriptions = %#v", db.tx.queryArgs[4])
	}
}

func TestPoolRepositoryPrizeRuleErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		run     func(*fakePoolQueryer) ([]domain.PrizeRule, error)
		db      *fakePoolQueryer
		wantErr error
	}{
		{
			name: "list query",
			run: func(db *fakePoolQueryer) ([]domain.PrizeRule, error) {
				return NewPoolRepository(db).ListPrizeRules(context.Background(), "pool-id")
			},
			db:      &fakePoolQueryer{queryErr: queryErr},
			wantErr: queryErr,
		},
		{
			name: "list scan",
			run: func(db *fakePoolQueryer) ([]domain.PrizeRule, error) {
				return NewPoolRepository(db).ListPrizeRules(context.Background(), "pool-id")
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{prizeRuleValues()}, scanErr: scanErr}},
			wantErr: scanErr,
		},
		{
			name: "list rows",
			run: func(db *fakePoolQueryer) ([]domain.PrizeRule, error) {
				return NewPoolRepository(db).ListPrizeRules(context.Background(), "pool-id")
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}},
			wantErr: rowsErr,
		},
		{
			name: "replace query",
			run: func(db *fakePoolQueryer) ([]domain.PrizeRule, error) {
				return NewPoolRepository(db).ReplacePrizeRules(context.Background(), "pool-id", []domain.PrizeRule{{Position: 1, Percentage: 100, Currency: "COP", Description: "Ganador"}})
			},
			db:      &fakePoolQueryer{queryErr: queryErr},
			wantErr: queryErr,
		},
		{
			name: "replace scan",
			run: func(db *fakePoolQueryer) ([]domain.PrizeRule, error) {
				return NewPoolRepository(db).ReplacePrizeRules(context.Background(), "pool-id", []domain.PrizeRule{{Position: 1, Percentage: 100, Currency: "COP", Description: "Ganador"}})
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{prizeRuleValues()}, scanErr: scanErr}},
			wantErr: scanErr,
		},
		{
			name: "replace rows",
			run: func(db *fakePoolQueryer) ([]domain.PrizeRule, error) {
				return NewPoolRepository(db).ReplacePrizeRules(context.Background(), "pool-id", []domain.PrizeRule{{Position: 1, Percentage: 100, Currency: "COP", Description: "Ganador"}})
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}},
			wantErr: rowsErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.run(tt.db)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("prize rules error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryListPaymentsMapsPayments(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	confirmedAt := now.Add(time.Minute)
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		paymentValues("payment-1", "pool-id", "user-1", int64(5000000), "COP", "bank_transfer", "confirmed", "TRX-123", "owner-id", confirmedAt, now, now.Add(time.Minute)),
		paymentValues("payment-2", "pool-id", "user-2", int64(5000000), "COP", "cash", "pending", "", "", nil, now, now),
	}}}

	payments, err := NewPoolRepository(db).ListPayments(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListPayments returned error: %v", err)
	}

	if len(payments) != 2 ||
		payments[0].ID != "payment-1" ||
		payments[0].Method != domain.PaymentMethodBankTransfer ||
		payments[0].Status != domain.PaymentStatusConfirmed ||
		payments[0].ConfirmedAt == nil ||
		!payments[0].ConfirmedAt.Equal(confirmedAt) ||
		payments[1].ConfirmedAt != nil {
		t.Fatalf("ListPayments returned unexpected payments: %#v", payments)
	}
	if !strings.Contains(db.query, "FROM payments") {
		t.Fatalf("ListPayments query = %q, want payments", db.query)
	}
	if len(db.queryArgs) != 1 || db.queryArgs[0] != "pool-id" {
		t.Fatalf("ListPayments args = %#v", db.queryArgs)
	}
}

func TestPoolRepositoryUpsertPaymentMapsPayment(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	confirmedAt := now.Add(time.Minute)
	db := &fakePoolQueryer{row: paymentRow("payment-id", "pool-id", "user-id", int64(5000000), "COP", "bank_transfer", "confirmed", "TRX-123", "owner-id", confirmedAt, now, now.Add(time.Minute))}

	payment, err := NewPoolRepository(db).UpsertPayment(context.Background(), domain.Payment{
		PoolID:      " pool-id ",
		UserID:      " user-id ",
		AmountCents: 5000000,
		Currency:    "COP",
		Method:      domain.PaymentMethodBankTransfer,
		Status:      domain.PaymentStatusConfirmed,
		Reference:   " TRX-123 ",
		ConfirmedBy: " owner-id ",
		ConfirmedAt: &confirmedAt,
		CreatedAt:   now,
		UpdatedAt:   now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("UpsertPayment returned error: %v", err)
	}

	if payment.ID != "payment-id" || payment.Method != domain.PaymentMethodBankTransfer || payment.Status != domain.PaymentStatusConfirmed {
		t.Fatalf("UpsertPayment returned unexpected payment: %#v", payment)
	}
	if !strings.Contains(db.queryRow, "ON CONFLICT (pool_id, user_id) DO UPDATE") ||
		!strings.Contains(db.queryRow, "UPDATE pool_participants") ||
		!strings.Contains(db.queryRow, "INSERT INTO pool_join_requests") ||
		!strings.Contains(db.queryRow, "DELETE FROM pool_participants") {
		t.Fatalf("UpsertPayment query = %q, want payment upsert, participant sync, and pending-request reopening", db.queryRow)
	}
	if len(db.queryRowArgs) != 11 ||
		db.queryRowArgs[0] != "pool-id" ||
		db.queryRowArgs[1] != "user-id" ||
		db.queryRowArgs[4] != string(domain.PaymentMethodBankTransfer) ||
		db.queryRowArgs[5] != string(domain.PaymentStatusConfirmed) ||
		db.queryRowArgs[6] != "TRX-123" ||
		db.queryRowArgs[7] != "owner-id" ||
		db.queryRowArgs[8] != &confirmedAt {
		t.Fatalf("UpsertPayment args = %#v", db.queryRowArgs)
	}
}

func TestPoolRepositoryPaymentErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		run     func(*fakePoolQueryer) error
		db      *fakePoolQueryer
		wantErr error
	}{
		{
			name: "list query",
			run: func(db *fakePoolQueryer) error {
				_, err := NewPoolRepository(db).ListPayments(context.Background(), "pool-id")
				return err
			},
			db:      &fakePoolQueryer{queryErr: queryErr},
			wantErr: queryErr,
		},
		{
			name: "list scan",
			run: func(db *fakePoolQueryer) error {
				_, err := NewPoolRepository(db).ListPayments(context.Background(), "pool-id")
				return err
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{paymentValues()}, scanErr: scanErr}},
			wantErr: scanErr,
		},
		{
			name: "list rows",
			run: func(db *fakePoolQueryer) error {
				_, err := NewPoolRepository(db).ListPayments(context.Background(), "pool-id")
				return err
			},
			db:      &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}},
			wantErr: rowsErr,
		},
		{
			name: "upsert not found",
			run: func(db *fakePoolQueryer) error {
				_, err := NewPoolRepository(db).UpsertPayment(context.Background(), domain.Payment{})
				return err
			},
			db:      &fakePoolQueryer{row: fakePoolRow{err: pgx.ErrNoRows}},
			wantErr: domain.ErrUserNotFound,
		},
		{
			name: "upsert query",
			run: func(db *fakePoolQueryer) error {
				_, err := NewPoolRepository(db).UpsertPayment(context.Background(), domain.Payment{})
				return err
			},
			db:      &fakePoolQueryer{row: fakePoolRow{err: queryErr}},
			wantErr: queryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run(tt.db)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("payment error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryCreateUsesNilForBlankOptionalFields(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{row: poolRow(
		"pool-id", "tournament-id", "Mundial", "", "ABC123", int64(0), "COP", "", 0, "", now, now,
		"participant-id", "pool-id", "user-id", "pool_admin", "pending", true, now,
	)}

	_, err := NewPoolRepository(db).Create(context.Background(), domain.Pool{
		TournamentID: "tournament-id",
		Name:         "Mundial",
		InviteCode:   "ABC123",
		Currency:     "COP",
		CreatedAt:    now,
		UpdatedAt:    now,
	}, domain.PoolParticipant{UserID: "user-id", Role: domain.PoolParticipantRoleAdmin, PaymentStatus: domain.PaymentStatusPending, PrizeEligible: true, JoinedAt: now})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if db.queryRowArgs[2] != nil || db.queryRowArgs[6] != nil || db.queryRowArgs[8] != nil {
		t.Fatalf("Create should send nil optional pool fields, args=%#v", db.queryRowArgs)
	}
	if db.queryRowArgs[16] != "Mundial" || db.queryRowArgs[20] != "#0F766E" || db.queryRowArgs[21] != "#111827" || db.queryRowArgs[22] != "#F59E0B" {
		t.Fatalf("Create should send default theme fields, args=%#v", db.queryRowArgs)
	}
}

func TestPoolRepositoryCreateErrors(t *testing.T) {
	duplicateErr := &pgconn.PgError{Code: "23505"}
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "duplicate invite code", rowErr: duplicateErr, wantErr: domain.ErrPoolInviteCodeAlreadyExists},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePoolQueryer{row: fakePoolRow{err: tt.rowErr}}

			_, err := NewPoolRepository(db).Create(context.Background(), domain.Pool{}, domain.PoolParticipant{})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryListByUserMapsPools(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		poolValues("pool-2", "tournament-id", "Second", "", "SECOND", int64(0), "COP", "", 0, "user-id", now.Add(time.Hour), now.Add(time.Hour), "participant-2", "pool-2", "user-id", "participant", "pending", true, now),
		poolValues("pool-1", "tournament-id", "First", "", "FIRST", int64(0), "COP", "", 0, "user-id", now, now, "participant-1", "pool-1", "user-id", "pool_admin", "confirmed", false, now),
	}}}

	pools, err := NewPoolRepository(db).ListByUser(context.Background(), "user-id")
	if err != nil {
		t.Fatalf("ListByUser returned error: %v", err)
	}

	if len(pools) != 2 || pools[0].ID != "pool-2" || pools[1].Participants[0].PaymentStatus != domain.PaymentStatusConfirmed {
		t.Fatalf("ListByUser returned unexpected pools: %#v", pools)
	}
	if !strings.Contains(db.query, "WHERE pp.user_id = $1") {
		t.Fatalf("ListByUser query = %q", db.query)
	}
	if len(db.queryArgs) != 1 || db.queryArgs[0] != "user-id" {
		t.Fatalf("ListByUser args = %#v", db.queryArgs)
	}
}

func TestPoolRepositoryListByUserErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	scanErr := errors.New("scan failed")
	rowsErr := errors.New("rows failed")
	tests := []struct {
		name    string
		db      *fakePoolQueryer
		wantErr error
	}{
		{name: "query", db: &fakePoolQueryer{queryErr: queryErr}, wantErr: queryErr},
		{name: "scan", db: &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{poolValues()}, scanErr: scanErr}}, wantErr: scanErr},
		{name: "rows", db: &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}}, wantErr: rowsErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPoolRepository(tt.db).ListByUser(context.Background(), "user-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ListByUser error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryGetByIDForUserMapsPool(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{
		poolValues("pool-id", "tournament-id", "Mundial", "Oficina", "ABC123", int64(5000000), "COP", "user-id", 6, "user-id", now, now, "participant-owner", "pool-id", "user-id", "Admin", "admin", "pool_admin", "pending", true, now, "pool_admin", "theme-id", "pool-id", "Oficina FC", "https://cdn.example.com/logo.png", "/assets/banner.png", "", "#0F766E", "#111827", "#F59E0B", now, now),
		poolValues("pool-id", "tournament-id", "Mundial", "Oficina", "ABC123", int64(5000000), "COP", "user-id", 6, "user-id", now, now, "participant-guest", "pool-id", "guest-id", "Invitado", "guest", "participant", "confirmed", true, now.Add(time.Minute), "pool_admin", "theme-id", "pool-id", "Oficina FC", "https://cdn.example.com/logo.png", "/assets/banner.png", "", "#0F766E", "#111827", "#F59E0B", now, now),
	}}}

	pool, err := NewPoolRepository(db).GetByIDForUser(context.Background(), " pool-id ", "user-id")
	if err != nil {
		t.Fatalf("GetByIDForUser returned error: %v", err)
	}
	if pool.ID != "pool-id" || pool.CurrentUserRole != domain.PoolParticipantRoleAdmin || len(pool.Participants) != 2 {
		t.Fatalf("GetByIDForUser returned unexpected pool: %#v", pool)
	}
	if pool.Theme.DisplayName != "Oficina FC" || pool.Theme.LogoURL != "https://cdn.example.com/logo.png" {
		t.Fatalf("GetByIDForUser returned unexpected theme: %#v", pool.Theme)
	}
	if pool.Participants[1].UserName != "Invitado" || pool.Participants[1].Username != "guest" {
		t.Fatalf("GetByIDForUser returned unexpected participants: %#v", pool.Participants)
	}
	if !strings.Contains(db.query, "JOIN pool_participants viewer") {
		t.Fatalf("GetByIDForUser query = %q", db.query)
	}
	if len(db.queryArgs) != 2 || db.queryArgs[0] != "pool-id" || db.queryArgs[1] != "user-id" {
		t.Fatalf("GetByIDForUser args = %#v", db.queryArgs)
	}
}

func TestPoolRepositoryGetByIDForUserErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	rowsErr := errors.New("rows failed")
	scanErr := errors.New("scan failed")
	tests := []struct {
		name    string
		db      *fakePoolQueryer
		wantErr error
	}{
		{name: "not found", db: &fakePoolQueryer{rows: &fakePoolRows{}}, wantErr: domain.ErrPoolNotFound},
		{name: "query error", db: &fakePoolQueryer{queryErr: queryErr}, wantErr: queryErr},
		{name: "scan error", db: &fakePoolQueryer{rows: &fakePoolRows{values: [][]any{poolValues()}, scanErr: scanErr}}, wantErr: scanErr},
		{name: "rows error", db: &fakePoolQueryer{rows: &fakePoolRows{err: rowsErr}}, wantErr: rowsErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPoolRepository(tt.db).GetByIDForUser(context.Background(), "pool-id", "user-id")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetByIDForUser error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolRepositoryCreateJoinRequestByInviteCodeMapsRequest(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{row: fakePoolRow{values: []any{
		"request-id", "pool-id", "user-id", "User", "user", string(domain.PoolJoinRequestStatusPending), now, nil, "",
	}}}

	request, err := NewPoolRepository(db).CreateJoinRequestByInviteCode(context.Background(), " abc123 ", "user-id", now)
	if err != nil {
		t.Fatalf("CreateJoinRequestByInviteCode returned error: %v", err)
	}

	if request.ID != "request-id" || request.PoolID != "pool-id" || request.UserID != "user-id" || request.Status != domain.PoolJoinRequestStatusPending {
		t.Fatalf("CreateJoinRequestByInviteCode returned unexpected request: %#v", request)
	}
	if !strings.Contains(db.queryRow, "pool_join_requests") {
		t.Fatalf("CreateJoinRequestByInviteCode query = %q", db.queryRow)
	}
	if len(db.queryRowArgs) != 3 || db.queryRowArgs[0] != "ABC123" || db.queryRowArgs[1] != "user-id" || db.queryRowArgs[2] != now {
		t.Fatalf("CreateJoinRequestByInviteCode args = %#v", db.queryRowArgs)
	}
}

func TestPoolRepositoryApproveJoinRequestRequiresConfirmedPaymentInQuery(t *testing.T) {
	reviewedAt := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	db := &fakePoolQueryer{row: fakePoolRow{values: []any{
		"request-id", "pool-id", "user-id", "User", "user", string(domain.PoolJoinRequestStatusApproved), reviewedAt, reviewedAt, "admin-id",
	}}}

	request, err := NewPoolRepository(db).ApproveJoinRequest(context.Background(), " pool-id ", " request-id ", " admin-id ", reviewedAt)
	if err != nil {
		t.Fatalf("ApproveJoinRequest returned error: %v", err)
	}

	if request.ID != "request-id" || request.Status != domain.PoolJoinRequestStatusApproved {
		t.Fatalf("ApproveJoinRequest returned unexpected request: %#v", request)
	}
	if !strings.Contains(db.queryRow, "FROM payments") ||
		!strings.Contains(db.queryRow, "p.status = $8") {
		t.Fatalf("ApproveJoinRequest query does not enforce confirmed payment: %q", db.queryRow)
	}
	if strings.Contains(db.queryRow, "p.amount_cents >=") {
		t.Fatalf("ApproveJoinRequest query should not enforce payment amounts: %q", db.queryRow)
	}
	if len(db.queryRowArgs) != 8 ||
		db.queryRowArgs[0] != "pool-id" ||
		db.queryRowArgs[1] != "request-id" ||
		db.queryRowArgs[2] != "admin-id" ||
		db.queryRowArgs[7] != string(domain.PaymentStatusConfirmed) {
		t.Fatalf("ApproveJoinRequest args = %#v", db.queryRowArgs)
	}
}

func TestPoolRepositoryCreateJoinRequestByInviteCodeErrors(t *testing.T) {
	queryErr := errors.New("query failed")
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "not found", rowErr: pgx.ErrNoRows, wantErr: domain.ErrPoolNotFound},
		{name: "query error", rowErr: queryErr, wantErr: queryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePoolQueryer{row: fakePoolRow{err: tt.rowErr}}

			_, err := NewPoolRepository(db).CreateJoinRequestByInviteCode(context.Background(), "invite", "user-id", time.Now())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateJoinRequestByInviteCode error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

type fakePoolQueryer struct {
	query        string
	queryArgs    []any
	queryErr     error
	rows         Rows
	queryRow     string
	queryRowArgs []any
	row          Row
	beginErr     error
	tx           *fakePoolTx
}

func (f *fakePoolQueryer) Query(_ context.Context, query string, args ...any) (Rows, error) {
	f.query = query
	f.queryArgs = args
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	return f.rows, nil
}

func (f *fakePoolQueryer) QueryRow(_ context.Context, query string, args ...any) Row {
	f.queryRow = query
	f.queryRowArgs = args
	return f.row
}

func (f *fakePoolQueryer) Begin(context.Context) (PredictionTransaction, error) {
	if f.beginErr != nil {
		return nil, f.beginErr
	}
	if f.tx == nil {
		f.tx = &fakePoolTx{rows: f.rows, queryErr: f.queryErr}
	}
	return f.tx, nil
}

type fakePoolTx struct {
	query       string
	queryArgs   []any
	queryErr    error
	rows        Rows
	execQueries []string
	execArgs    [][]any
	execErr     error
	committed   bool
	rolledBack  bool
	commitErr   error
}

func (f *fakePoolTx) Query(_ context.Context, query string, args ...any) (Rows, error) {
	f.query = query
	f.queryArgs = args
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	return f.rows, nil
}

func (f *fakePoolTx) QueryRow(context.Context, string, ...any) Row {
	return fakePoolRow{}
}

func (f *fakePoolTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	f.execQueries = append(f.execQueries, query)
	f.execArgs = append(f.execArgs, args)
	return pgconn.CommandTag{}, f.execErr
}

func (f *fakePoolTx) Commit(context.Context) error {
	f.committed = true
	return f.commitErr
}

func (f *fakePoolTx) Rollback(context.Context) error {
	f.rolledBack = true
	return nil
}

type fakePoolRows struct {
	values  [][]any
	index   int
	scanErr error
	err     error
}

func (f *fakePoolRows) Close() {}

func (f *fakePoolRows) Err() error {
	return f.err
}

func (f *fakePoolRows) Next() bool {
	return f.index < len(f.values)
}

func (f *fakePoolRows) Scan(dest ...any) error {
	if f.scanErr != nil {
		return f.scanErr
	}
	values := f.values[f.index]
	f.index++
	assignPoolValues(dest, values)
	return nil
}

type fakePoolRow struct {
	values []any
	err    error
}

func poolRow(values ...any) fakePoolRow {
	return fakePoolRow{values: poolValues(values...)}
}

func paymentRow(values ...any) fakePoolRow {
	return fakePoolRow{values: paymentValues(values...)}
}

func (f fakePoolRow) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}
	assignPoolValues(dest, f.values)
	return nil
}

func poolValues(values ...any) []any {
	if len(values) == 33 {
		expanded := make([]any, 0, 38)
		expanded = append(expanded, values[:9]...)
		expanded = append(expanded,
			string(domain.DefaultPredictionMode()),
			string(domain.DefaultMatchResultScoringMode()),
			domain.RankingTiePolicySplitEqual,
			float64(domain.DefaultPrizePoolPercentage),
		)
		expanded = append(expanded, values[9:21]...)
		expanded = append(expanded, values[9])
		expanded = append(expanded, values[21:]...)
		return expanded
	}
	if len(values) != 19 {
		return values
	}

	now := values[10].(time.Time)
	expanded := make([]any, 0, 38)
	expanded = append(expanded, values[:9]...)
	expanded = append(expanded,
		string(domain.DefaultPredictionMode()),
		string(domain.DefaultMatchResultScoringMode()),
		domain.RankingTiePolicySplitEqual,
		float64(domain.DefaultPrizePoolPercentage),
	)
	expanded = append(expanded, values[9:15]...)
	expanded = append(expanded,
		"Participant",
		"participant",
		values[15],
		values[16],
		values[17],
		values[18],
		values[14],
		values[15],
		"theme-id",
		values[0],
		values[2],
		"",
		"",
		"",
		"#0F766E",
		"#111827",
		"#F59E0B",
		now,
		now,
	)
	return expanded
}

func paymentValues(values ...any) []any {
	return values
}

func prizeRuleValues(values ...any) []any {
	return values
}

func predictionSettingsOverrideValues(values ...any) []any {
	return values
}

func assignPoolValues(dest []any, values []any) {
	for i := range dest {
		switch target := dest[i].(type) {
		case *string:
			*target = values[i].(string)
		case *domain.PoolJoinRequestStatus:
			*target = domain.PoolJoinRequestStatus(values[i].(string))
		case *int64:
			*target = values[i].(int64)
		case *int:
			*target = values[i].(int)
		case *float64:
			*target = values[i].(float64)
		case *bool:
			*target = values[i].(bool)
		case *sql.NullString:
			switch value := values[i].(type) {
			case nil:
				*target = sql.NullString{}
			case string:
				*target = sql.NullString{String: value, Valid: true}
			case sql.NullString:
				*target = value
			default:
				panic("unsupported nullable string value")
			}
		case *sql.NullBool:
			switch value := values[i].(type) {
			case nil:
				*target = sql.NullBool{}
			case bool:
				*target = sql.NullBool{Bool: value, Valid: true}
			case sql.NullBool:
				*target = value
			default:
				panic("unsupported nullable bool value")
			}
		case *sql.NullInt64:
			switch value := values[i].(type) {
			case nil:
				*target = sql.NullInt64{}
			case int:
				*target = sql.NullInt64{Int64: int64(value), Valid: true}
			case int64:
				*target = sql.NullInt64{Int64: value, Valid: true}
			case sql.NullInt64:
				*target = value
			default:
				panic("unsupported nullable int value")
			}
		case *sql.NullTime:
			switch value := values[i].(type) {
			case nil:
				*target = sql.NullTime{}
			case time.Time:
				*target = sql.NullTime{Time: value, Valid: true}
			case sql.NullTime:
				*target = value
			default:
				panic("unsupported nullable time value")
			}
		case *time.Time:
			*target = values[i].(time.Time)
		case **time.Time:
			switch value := values[i].(type) {
			case nil:
				*target = nil
			case time.Time:
				copied := value
				*target = &copied
			case *time.Time:
				if value == nil {
					*target = nil
				} else {
					copied := *value
					*target = &copied
				}
			default:
				panic("unsupported nullable time value")
			}
		default:
			panic("unsupported destination")
		}
	}
}
