package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestPredictionRepositoryGetMatch(t *testing.T) {
	repository := NewPredictionRepository()

	match, err := repository.GetMatch(context.Background(), " fifa-world-cup-2026 ", " fifa-world-cup-2026-match-001 ")
	if err != nil {
		t.Fatalf("GetMatch returned error: %v", err)
	}
	if match.ID != "fifa-world-cup-2026-match-001" || match.MatchNumber != 1 || match.HomeSlot == "" || match.AwaySlot == "" {
		t.Fatalf("GetMatch returned unexpected match: %#v", match)
	}
}

func TestPredictionRepositoryGetMatchErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.GetMatch(ctx, "fifa-world-cup-2026", "fifa-world-cup-2026-match-001"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetMatch context error = %v", err)
	}
	if _, err := repository.GetMatch(context.Background(), "fifa-world-cup-2026", "missing"); !errors.Is(err, domain.ErrMatchNotFound) {
		t.Fatalf("GetMatch missing error = %v", err)
	}
}

func TestPredictionRepositoryListMatches(t *testing.T) {
	repository := NewPredictionRepository()

	matches, err := repository.ListMatches(context.Background(), " fifa-world-cup-2026 ")
	if err != nil {
		t.Fatalf("ListMatches returned error: %v", err)
	}
	if len(matches) != 72 {
		t.Fatalf("len(matches) = %d, want 72", len(matches))
	}
	if matches[0].ID != "fifa-world-cup-2026-match-001" || matches[71].ID != "fifa-world-cup-2026-match-072" {
		t.Fatalf("ListMatches returned unexpected ordering: first=%#v last=%#v", matches[0], matches[71])
	}

	matches[0].ID = "mutated"
	matchesAgain, err := repository.ListMatches(context.Background(), "fifa-world-cup-2026")
	if err != nil {
		t.Fatalf("ListMatches after mutation returned error: %v", err)
	}
	if matchesAgain[0].ID != "fifa-world-cup-2026-match-001" {
		t.Fatalf("ListMatches should return clones, got first=%#v", matchesAgain[0])
	}
}

func TestPredictionRepositoryListMatchesErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.ListMatches(ctx, "fifa-world-cup-2026"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListMatches context error = %v", err)
	}
}

func TestPredictionRepositoryUpsertAndListByPoolUser(t *testing.T) {
	repository := NewPredictionRepository()
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	created, err := repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		MatchID:   " fifa-world-cup-2026-match-002 ",
		HomeScore: 1,
		AwayScore: 0,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("Upsert create returned error: %v", err)
	}
	if created.ID == "" || !created.CreatedAt.Equal(createdAt) {
		t.Fatalf("Upsert create returned unexpected prediction: %#v", created)
	}

	updated, err := repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		MatchID:   " fifa-world-cup-2026-match-002 ",
		HomeScore: 2,
		AwayScore: 1,
		CreatedAt: updatedAt,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		t.Fatalf("Upsert update returned error: %v", err)
	}
	if updated.ID != created.ID || !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("Upsert update should preserve identity and creation date, got %#v", updated)
	}
	if updated.HomeScore != 2 || updated.AwayScore != 1 {
		t.Fatalf("Upsert update scores = %d-%d, want 2-1", updated.HomeScore, updated.AwayScore)
	}

	_, err = repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    "other-pool",
		UserID:    "user-id",
		MatchID:   "fifa-world-cup-2026-match-001",
		HomeScore: 0,
		AwayScore: 0,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("Upsert other pool returned error: %v", err)
	}

	predictions, err := repository.ListByPoolUser(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListByPoolUser returned error: %v", err)
	}
	if len(predictions) != 1 || predictions[0].ID != created.ID || predictions[0].HomeScore != 2 {
		t.Fatalf("ListByPoolUser returned unexpected predictions: %#v", predictions)
	}

	matchPredictions, err := repository.ListByPoolMatch(context.Background(), " pool-id ", " fifa-world-cup-2026-match-002 ")
	if err != nil {
		t.Fatalf("ListByPoolMatch returned error: %v", err)
	}
	if len(matchPredictions) != 1 || matchPredictions[0].ID != created.ID {
		t.Fatalf("ListByPoolMatch returned unexpected predictions: %#v", matchPredictions)
	}
}

func TestPredictionRepositoryUpsertAndListMatchUnderdogBonuses(t *testing.T) {
	repository := NewPredictionRepository()
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	homeProbability := 70.5
	drawProbability := 20.0
	awayProbability := 9.5

	created, err := repository.UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{
		PoolID:          " pool-id ",
		MatchID:         " fifa-world-cup-2026-match-002 ",
		Enabled:         true,
		Outcome:         domain.MatchOutcomeAway,
		Source:          " manual ",
		HomeProbability: &homeProbability,
		DrawProbability: &drawProbability,
		AwayProbability: &awayProbability,
		CreatedAt:       createdAt,
		UpdatedAt:       createdAt,
	})
	if err != nil {
		t.Fatalf("UpsertMatchUnderdogBonus create returned error: %v", err)
	}
	if created.ID == "" || created.PoolID != "pool-id" || created.MatchID != "fifa-world-cup-2026-match-002" || created.Source != "manual" {
		t.Fatalf("UpsertMatchUnderdogBonus create returned unexpected bonus: %#v", created)
	}
	if created.HomeProbability == nil || created.DrawProbability == nil || created.AwayProbability == nil ||
		*created.HomeProbability != homeProbability ||
		*created.DrawProbability != drawProbability ||
		*created.AwayProbability != awayProbability {
		t.Fatalf("UpsertMatchUnderdogBonus create probabilities = %#v", created)
	}

	*created.HomeProbability = 1
	listedAfterMutation, err := repository.ListMatchUnderdogBonuses(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListMatchUnderdogBonuses after mutation returned error: %v", err)
	}
	if len(listedAfterMutation) != 1 || listedAfterMutation[0].HomeProbability == nil || *listedAfterMutation[0].HomeProbability != homeProbability {
		t.Fatalf("ListMatchUnderdogBonuses should return clones, got %#v", listedAfterMutation)
	}

	updated, err := repository.UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{
		PoolID:    " pool-id ",
		MatchID:   " fifa-world-cup-2026-match-002 ",
		Enabled:   false,
		CreatedAt: updatedAt,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertMatchUnderdogBonus update returned error: %v", err)
	}
	if updated.ID != created.ID || !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(updatedAt) || updated.Enabled || updated.Outcome != "" {
		t.Fatalf("UpsertMatchUnderdogBonus update should preserve identity and disable bonus, got %#v", updated)
	}

	_, err = repository.UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{
		PoolID:    "other-pool",
		MatchID:   "fifa-world-cup-2026-match-001",
		Enabled:   true,
		Outcome:   domain.MatchOutcomeHome,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("UpsertMatchUnderdogBonus other pool returned error: %v", err)
	}

	bonuses, err := repository.ListMatchUnderdogBonuses(context.Background(), " pool-id ")
	if err != nil {
		t.Fatalf("ListMatchUnderdogBonuses returned error: %v", err)
	}
	if len(bonuses) != 1 || bonuses[0].ID != created.ID || bonuses[0].Enabled || bonuses[0].HomeProbability != nil {
		t.Fatalf("ListMatchUnderdogBonuses returned unexpected bonuses: %#v", bonuses)
	}
}

func TestPredictionRepositoryLocksMatchUnderdogBonusWithResult(t *testing.T) {
	repository := NewPredictionRepository()
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	lockedAt := now.Add(time.Hour)
	_, err := repository.UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{
		PoolID:    "pool-id",
		MatchID:   "fifa-world-cup-2026-match-001",
		Enabled:   true,
		Outcome:   domain.MatchOutcomeAway,
		Source:    "manual",
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("UpsertMatchUnderdogBonus returned error: %v", err)
	}

	_, err = repository.SaveMatchResultWithPointEvents(context.Background(), " pool-id ", domain.MatchResult{
		MatchID:      " fifa-world-cup-2026-match-001 ",
		HomeScore:    0,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   lockedAt,
	}, "admin-id", nil, "", &domain.MatchUnderdogBonus{LockedAt: &lockedAt})
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	bonuses, err := repository.ListMatchUnderdogBonuses(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListMatchUnderdogBonuses returned error: %v", err)
	}
	if len(bonuses) != 1 || bonuses[0].LockedAt == nil || !bonuses[0].LockedAt.Equal(lockedAt) || !bonuses[0].UpdatedAt.Equal(lockedAt) {
		t.Fatalf("SaveMatchResultWithPointEvents should lock underdog bonus, got %#v", bonuses)
	}
}

func TestPredictionRepositoryGlobalPredictionsAndResults(t *testing.T) {
	repository := NewPredictionRepository()
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	resultAt := now.Add(time.Hour)
	definitions, err := repository.ReplaceGlobalPredictionDefinitions(context.Background(), " pool-id ", []domain.GlobalPredictionDefinition{
		{
			PoolID:        "pool-id",
			Code:          domain.ScoringRuleGlobalChampion,
			Label:         "Campeon",
			ValueType:     domain.GlobalPredictionValueTypeTeam,
			Enabled:       true,
			PointsEnabled: true,
			Points:        10,
			SortOrder:     1,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	})
	if err != nil {
		t.Fatalf("ReplaceGlobalPredictionDefinitions returned error: %v", err)
	}
	if len(definitions) != 1 || definitions[0].ID == "" || definitions[0].Code != domain.ScoringRuleGlobalChampion {
		t.Fatalf("ReplaceGlobalPredictionDefinitions returned unexpected definitions: %#v", definitions)
	}

	prediction, err := repository.UpsertGlobalPrediction(context.Background(), domain.GlobalPrediction{
		PoolID:       " pool-id ",
		UserID:       " user-id ",
		DefinitionID: definitions[0].ID,
		Code:         domain.ScoringRuleGlobalChampion,
		ValueType:    domain.GlobalPredictionValueTypeTeam,
		ValueText:    "team-colombia",
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	if err != nil {
		t.Fatalf("UpsertGlobalPrediction returned error: %v", err)
	}
	if prediction.ID == "" || prediction.PoolID != "pool-id" || prediction.UserID != "user-id" {
		t.Fatalf("UpsertGlobalPrediction returned unexpected prediction: %#v", prediction)
	}

	byUser, err := repository.ListGlobalPredictionsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListGlobalPredictionsByPoolUser returned error: %v", err)
	}
	if len(byUser) != 1 || byUser[0].ID != prediction.ID {
		t.Fatalf("ListGlobalPredictionsByPoolUser returned unexpected predictions: %#v", byUser)
	}

	result, err := repository.SaveGlobalPredictionResultWithPointEvents(context.Background(), " pool-id ", domain.GlobalPredictionResult{
		PoolID:       "pool-id",
		DefinitionID: definitions[0].ID,
		Code:         domain.ScoringRuleGlobalChampion,
		ValueType:    domain.GlobalPredictionValueTypeTeam,
		ValueText:    "team-colombia",
		RecordedBy:   "admin-id",
		RecordedAt:   resultAt,
		CreatedAt:    resultAt,
		UpdatedAt:    resultAt,
	}, "admin-id", []domain.PointEvent{
		{PoolID: "pool-id", UserID: "user-id", GlobalPredictionID: prediction.ID, RuleCode: domain.ScoringRuleGlobalChampion, Points: 10, Explanation: "Prediccion global acertada: Campeon", CreatedAt: resultAt},
	})
	if err != nil {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents returned error: %v", err)
	}
	if result.ID == "" || result.PoolID != "pool-id" || result.RecordedBy != "admin-id" {
		t.Fatalf("SaveGlobalPredictionResultWithPointEvents returned unexpected result: %#v", result)
	}

	totals, err := repository.ListPointTotalsByPool(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPool returned error: %v", err)
	}
	if len(totals) != 1 || totals[0].UserID != "user-id" || totals[0].Points != 10 {
		t.Fatalf("ListPointTotalsByPool should include global events, got %#v", totals)
	}
	details, err := repository.ListPointEventDetailsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointEventDetailsByPoolUser returned error: %v", err)
	}
	if len(details) != 1 || details[0].GlobalPredictionID != prediction.ID || details[0].MatchID != "" || details[0].Points != 10 {
		t.Fatalf("ListPointEventDetailsByPoolUser should include global event detail, got %#v", details)
	}
}

func TestPredictionRepositoryHasPoolPredictionActivity(t *testing.T) {
	now := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		setup func(*PredictionRepository) error
		want  bool
	}{
		{name: "none", want: false},
		{
			name: "match prediction",
			setup: func(repository *PredictionRepository) error {
				_, err := repository.Upsert(context.Background(), domain.Prediction{
					PoolID:    " pool-id ",
					UserID:    "user-id",
					MatchID:   "fifa-world-cup-2026-match-001",
					HomeScore: 1,
					AwayScore: 0,
					CreatedAt: now,
					UpdatedAt: now,
				})
				return err
			},
			want: true,
		},
		{
			name: "standing prediction",
			setup: func(repository *PredictionRepository) error {
				_, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{
					PoolID:    " pool-id ",
					UserID:    "user-id",
					GroupID:   "group-a",
					TeamIDs:   []string{"team-mexico", "team-canada"},
					CreatedAt: now,
					UpdatedAt: now,
				})
				return err
			},
			want: true,
		},
		{
			name: "match result",
			setup: func(repository *PredictionRepository) error {
				_, err := repository.SaveMatchResultWithPointEvents(context.Background(), " pool-id ", domain.MatchResult{
					MatchID:      "fifa-world-cup-2026-match-001",
					HomeScore:    1,
					AwayScore:    0,
					ResultStatus: "final",
					RecordedAt:   now,
				}, "admin-id", nil, "", nil)
				return err
			},
			want: true,
		},
		{
			name: "prediction snapshot",
			setup: func(repository *PredictionRepository) error {
				_, err := repository.EnsurePredictionSnapshot(context.Background(), " pool-id ", " fifa-world-cup-2026-match-001 ", now, now, "checksum", nil)
				return err
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := NewPredictionRepository()
			if tt.setup != nil {
				if err := tt.setup(repository); err != nil {
					t.Fatalf("setup returned error: %v", err)
				}
			}

			hasActivity, err := repository.HasPoolPredictionActivity(context.Background(), " pool-id ")
			if err != nil {
				t.Fatalf("HasPoolPredictionActivity returned error: %v", err)
			}
			if hasActivity != tt.want {
				t.Fatalf("HasPoolPredictionActivity = %v, want %v", hasActivity, tt.want)
			}

			otherPoolActivity, err := repository.HasPoolPredictionActivity(context.Background(), "other-pool")
			if err != nil {
				t.Fatalf("HasPoolPredictionActivity other pool returned error: %v", err)
			}
			if otherPoolActivity {
				t.Fatalf("HasPoolPredictionActivity should ignore activity from other pools")
			}
		})
	}
}

func TestPredictionRepositoryUpsertAndListErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.Upsert(ctx, domain.Prediction{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Upsert context error = %v", err)
	}
	if _, err := repository.ListByPoolUser(ctx, "pool-id", "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListByPoolUser context error = %v", err)
	}
	if _, err := repository.ListByPoolMatch(ctx, "pool-id", "match-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListByPoolMatch context error = %v", err)
	}
	if _, err := repository.ListPointTotalsByPool(ctx, "pool-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListPointTotalsByPool context error = %v", err)
	}
	if _, err := repository.ListPointEventDetailsByPoolUser(ctx, "pool-id", "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListPointEventDetailsByPoolUser context error = %v", err)
	}
	if _, err := repository.HasPoolPredictionActivity(ctx, "pool-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("HasPoolPredictionActivity context error = %v", err)
	}
	if _, err := repository.ListMatchResultAuditLogs(ctx, "pool-id", "match-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListMatchResultAuditLogs context error = %v", err)
	}
	if _, err := repository.ListMatchUnderdogBonuses(ctx, "pool-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListMatchUnderdogBonuses context error = %v", err)
	}
	if _, err := repository.UpsertMatchUnderdogBonus(ctx, domain.MatchUnderdogBonus{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("UpsertMatchUnderdogBonus context error = %v", err)
	}
	if _, err := repository.EnsurePredictionSnapshot(ctx, "pool-id", "match-id", time.Now(), time.Now(), "checksum", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("EnsurePredictionSnapshot context error = %v", err)
	}
	if _, err := repository.UpsertMatchUnderdogBonus(context.Background(), domain.MatchUnderdogBonus{PoolID: "pool-id", MatchID: "match-id", Enabled: true}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("UpsertMatchUnderdogBonus invalid error = %v", err)
	}

	previousReader := randomReader
	randomReader = failingRandomReader{}
	t.Cleanup(func() {
		randomReader = previousReader
	})

	if _, err := repository.Upsert(context.Background(), domain.Prediction{PoolID: "pool-id", UserID: "user-id", MatchID: "match-id"}); err == nil || err.Error() != "random failed" {
		t.Fatalf("Upsert random error = %v, want random failed", err)
	}
}

func TestPredictionRepositoryEnsurePredictionSnapshot(t *testing.T) {
	repository := NewPredictionRepository()
	generatedAt := time.Date(2026, time.June, 11, 18, 0, 0, 0, time.UTC)
	predictedAt := generatedAt.Add(-time.Hour)
	homeScore := 2
	awayScore := 1

	snapshot, err := repository.EnsurePredictionSnapshot(context.Background(), " pool-id ", " fifa-world-cup-2026-match-001 ", generatedAt, generatedAt, "checksum", []domain.PredictionSnapshotEntry{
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
	if snapshot.ID == "" || snapshot.PoolID != "pool-id" || snapshot.MatchID != "fifa-world-cup-2026-match-001" || snapshot.RowCount != 2 || snapshot.Checksum != "checksum" {
		t.Fatalf("EnsurePredictionSnapshot returned unexpected snapshot: %#v", snapshot)
	}
	if len(snapshot.Entries) != 2 || snapshot.Entries[0].SnapshotID != snapshot.ID || snapshot.Entries[0].HomeScore == nil || *snapshot.Entries[0].HomeScore != 2 || snapshot.Entries[1].HasPrediction {
		t.Fatalf("EnsurePredictionSnapshot returned unexpected entries: %#v", snapshot.Entries)
	}

	mutatedScore := 9
	snapshot.Entries[0].HomeScore = &mutatedScore
	existing, err := repository.EnsurePredictionSnapshot(context.Background(), "pool-id", "fifa-world-cup-2026-match-001", generatedAt, generatedAt.Add(time.Hour), "changed", []domain.PredictionSnapshotEntry{
		{UserID: "other-user", ParticipantName: "Other"},
	})
	if err != nil {
		t.Fatalf("EnsurePredictionSnapshot existing returned error: %v", err)
	}
	if existing.ID != snapshot.ID || existing.Checksum != "checksum" || len(existing.Entries) != 2 || existing.Entries[0].HomeScore == nil || *existing.Entries[0].HomeScore != 2 {
		t.Fatalf("EnsurePredictionSnapshot should return immutable existing snapshot, got %#v", existing)
	}
}

func TestPredictionRepositoryUpsertAndListGlobalPredictionTemplates(t *testing.T) {
	repository := NewPredictionRepository()
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	created, err := repository.UpsertGlobalPredictionTemplate(context.Background(), domain.GlobalPredictionTemplate{
		PoolID:         " pool-id ",
		Code:           " global_best_defense ",
		Label:          " Valla menos vencida ",
		ValueType:      domain.GlobalPredictionValueTypeTeam,
		Sport:          " football ",
		Category:       " teams ",
		ResolutionMode: " manual ",
		Enabled:        true,
		PointsEnabled:  true,
		Points:         4,
		SortOrder:      65,
		CreatedAt:      createdAt,
		UpdatedAt:      createdAt,
	})
	if err != nil {
		t.Fatalf("UpsertGlobalPredictionTemplate create returned error: %v", err)
	}
	if created.ID == "" || created.PoolID != "pool-id" || created.Code != "global_best_defense" || !created.CreatedAt.Equal(createdAt) {
		t.Fatalf("created template unexpected: %#v", created)
	}

	updated, err := repository.UpsertGlobalPredictionTemplate(context.Background(), domain.GlobalPredictionTemplate{
		PoolID:         "pool-id",
		Code:           "global_best_defense",
		Label:          "Mejor defensa",
		ValueType:      domain.GlobalPredictionValueTypeTeam,
		Sport:          "football",
		Category:       "teams",
		ResolutionMode: "manual",
		Enabled:        false,
		PointsEnabled:  true,
		Points:         6,
		SortOrder:      70,
		CreatedAt:      updatedAt,
		UpdatedAt:      updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertGlobalPredictionTemplate update returned error: %v", err)
	}
	if updated.ID != created.ID || !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(updatedAt) || updated.Enabled {
		t.Fatalf("updated template should preserve identity and creation date, got %#v", updated)
	}

	_, err = repository.UpsertGlobalPredictionTemplate(context.Background(), domain.GlobalPredictionTemplate{
		PoolID:         "other-pool",
		Code:           "global_best_defense",
		Label:          "Otra defensa",
		ValueType:      domain.GlobalPredictionValueTypeTeam,
		Sport:          "football",
		Category:       "teams",
		ResolutionMode: "manual",
		Enabled:        true,
		PointsEnabled:  true,
		Points:         8,
		SortOrder:      80,
		CreatedAt:      updatedAt,
		UpdatedAt:      updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertGlobalPredictionTemplate other pool returned error: %v", err)
	}

	templates, err := repository.ListGlobalPredictionTemplates(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListGlobalPredictionTemplates returned error: %v", err)
	}
	if len(templates) != 1 || templates[0].Label != "Mejor defensa" || templates[0].Points != 6 {
		t.Fatalf("ListGlobalPredictionTemplates returned unexpected templates: %#v", templates)
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEvents(t *testing.T) {
	repository := NewPredictionRepository()
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	prediction, err := repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    "pool-id",
		UserID:    "user-id",
		MatchID:   "fifa-world-cup-2026-match-001",
		HomeScore: 2,
		AwayScore: 1,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("Upsert returned error: %v", err)
	}

	result, err := repository.SaveMatchResultWithPointEvents(context.Background(), " pool-id ", domain.MatchResult{
		MatchID:      " fifa-world-cup-2026-match-001 ",
		HomeScore:    2,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   now,
	}, "admin-id", []domain.PointEvent{
		{PoolID: "pool-id", UserID: "user-id", PredictionID: prediction.ID, RuleCode: domain.ScoringRuleExactScore, Points: 5, Explanation: "Marcador exacto", CreatedAt: now},
	}, "", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}
	if result.MatchID != "fifa-world-cup-2026-match-001" || result.HomeScore != 2 {
		t.Fatalf("SaveMatchResultWithPointEvents returned unexpected result: %#v", result)
	}

	_, err = repository.SaveMatchResultWithPointEvents(context.Background(), "other-pool-id", domain.MatchResult{
		MatchID:      "fifa-world-cup-2026-match-001",
		HomeScore:    0,
		AwayScore:    3,
		ResultStatus: "final",
		RecordedAt:   now,
	}, "admin-id", nil, "", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents other pool returned error: %v", err)
	}

	results, err := repository.ListMatchResults(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListMatchResults returned error: %v", err)
	}
	if len(results) != 1 || results[0].PoolID != "pool-id" || results[0].AwayScore != 1 {
		t.Fatalf("ListMatchResults returned unexpected results: %#v", results)
	}
	auditLogs, err := repository.ListMatchResultAuditLogs(context.Background(), " pool-id ", " fifa-world-cup-2026-match-001 ")
	if err != nil {
		t.Fatalf("ListMatchResultAuditLogs returned error: %v", err)
	}
	if len(auditLogs) != 1 ||
		auditLogs[0].Action != domain.MatchResultAuditActionCreated ||
		auditLogs[0].ActorUserID != "admin-id" ||
		auditLogs[0].Previous != nil ||
		auditLogs[0].Current.HomeScore != 2 ||
		auditLogs[0].Current.AwayScore != 1 {
		t.Fatalf("ListMatchResultAuditLogs returned unexpected logs after create: %#v", auditLogs)
	}

	totals, err := repository.ListPointTotalsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPoolUser returned error: %v", err)
	}
	if len(totals) != 1 || totals[0].PredictionID != prediction.ID || totals[0].Points != 5 || totals[0].EventCount != 1 {
		t.Fatalf("ListPointTotalsByPoolUser returned unexpected totals: %#v", totals)
	}
	poolTotals, err := repository.ListPointTotalsByPool(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPool returned error: %v", err)
	}
	if len(poolTotals) != 1 || poolTotals[0].UserID != "user-id" || poolTotals[0].Points != 5 || poolTotals[0].EventCount != 1 {
		t.Fatalf("ListPointTotalsByPool returned unexpected totals: %#v", poolTotals)
	}
	details, err := repository.ListPointEventDetailsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointEventDetailsByPoolUser returned error: %v", err)
	}
	if len(details) != 1 || details[0].PredictionID != prediction.ID || details[0].MatchID != "fifa-world-cup-2026-match-001" || details[0].Points != 5 {
		t.Fatalf("ListPointEventDetailsByPoolUser returned unexpected details: %#v", details)
	}

	_, err = repository.SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "fifa-world-cup-2026-match-001",
		HomeScore:    0,
		AwayScore:    0,
		ResultStatus: "final",
		RecordedAt:   now.Add(time.Hour),
	}, "admin-id", nil, "", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents update returned error: %v", err)
	}
	totals, err = repository.ListPointTotalsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPoolUser after update returned error: %v", err)
	}
	if len(totals) != 0 {
		t.Fatalf("SaveMatchResultWithPointEvents should replace old point events, got %#v", totals)
	}
	auditLogs, err = repository.ListMatchResultAuditLogs(context.Background(), "pool-id", "fifa-world-cup-2026-match-001")
	if err != nil {
		t.Fatalf("ListMatchResultAuditLogs after update returned error: %v", err)
	}
	if len(auditLogs) != 2 ||
		auditLogs[1].Action != domain.MatchResultAuditActionUpdated ||
		auditLogs[1].Previous == nil ||
		auditLogs[1].Previous.HomeScore != 2 ||
		auditLogs[1].Previous.AwayScore != 1 ||
		auditLogs[1].Current.HomeScore != 0 ||
		auditLogs[1].Current.AwayScore != 0 {
		t.Fatalf("ListMatchResultAuditLogs returned unexpected logs after update: %#v", auditLogs)
	}
}

func TestPredictionRepositoryPointDetailsDoNotResolveForeignPrediction(t *testing.T) {
	repository := NewPredictionRepository()
	now := time.Date(2026, time.June, 11, 22, 0, 0, 0, time.UTC)
	foreignPrediction, err := repository.Upsert(context.Background(), domain.Prediction{
		PoolID:    "other-pool",
		UserID:    "other-user",
		MatchID:   "fifa-world-cup-2026-match-001",
		HomeScore: 2,
		AwayScore: 1,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("Upsert returned error: %v", err)
	}

	repository.pointEvents = []domain.PointEvent{
		{
			PoolID:       "pool-id",
			UserID:       "user-id",
			PredictionID: foreignPrediction.ID,
			RuleCode:     domain.ScoringRuleExactScore,
			Points:       5,
			Explanation:  "Evento inconsistente",
			CreatedAt:    now,
		},
	}

	details, err := repository.ListPointEventDetailsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPointEventDetailsByPoolUser returned error: %v", err)
	}
	if len(details) != 1 {
		t.Fatalf("details length = %d, want 1: %#v", len(details), details)
	}
	if details[0].PredictionID != foreignPrediction.ID || details[0].MatchID != "" || details[0].MatchNumber != 0 {
		t.Fatalf("point detail should not resolve foreign prediction match data: %#v", details[0])
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsReplacesStandingEvents(t *testing.T) {
	repository := NewPredictionRepository()
	now := time.Date(2026, time.June, 15, 22, 0, 0, 0, time.UTC)
	standingA, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    "pool-id",
		UserID:    "user-a",
		GroupID:   "group-a",
		TeamIDs:   []string{"team-a", "team-b"},
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("UpsertStanding A returned error: %v", err)
	}
	standingB, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    "pool-id",
		UserID:    "user-b",
		GroupID:   "group-a",
		TeamIDs:   []string{"team-b", "team-a"},
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("UpsertStanding B returned error: %v", err)
	}
	otherGroupStanding, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    "pool-id",
		UserID:    "user-a",
		GroupID:   "group-b",
		TeamIDs:   []string{"team-c", "team-d"},
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("UpsertStanding other group returned error: %v", err)
	}
	repository.pointEvents = []domain.PointEvent{
		{PoolID: "pool-id", UserID: "user-a", StandingPredictionID: standingA.ID, RuleCode: domain.ScoringRuleGroupPositionExact, Points: 2, Explanation: "viejo", CreatedAt: now},
		{PoolID: "pool-id", UserID: "user-b", StandingPredictionID: standingB.ID, RuleCode: domain.ScoringRuleGroupPositionExact, Points: 2, Explanation: "viejo", CreatedAt: now},
		{PoolID: "pool-id", UserID: "user-a", StandingPredictionID: otherGroupStanding.ID, RuleCode: domain.ScoringRuleGroupPositionExact, Points: 2, Explanation: "otro grupo", CreatedAt: now},
	}

	_, err = repository.SaveMatchResultWithPointEvents(context.Background(), "pool-id", domain.MatchResult{
		MatchID:      "match-id",
		HomeScore:    1,
		AwayScore:    0,
		ResultStatus: "final",
		RecordedAt:   now,
	}, "admin-id", []domain.PointEvent{
		{PoolID: "pool-id", UserID: "user-a", StandingPredictionID: standingA.ID, RuleCode: domain.ScoringRuleGroupPositionExact, Points: 4, Explanation: "nuevo", CreatedAt: now},
	}, "group-a", nil)
	if err != nil {
		t.Fatalf("SaveMatchResultWithPointEvents returned error: %v", err)
	}

	totals, err := repository.ListPointTotalsByPool(context.Background(), "pool-id")
	if err != nil {
		t.Fatalf("ListPointTotalsByPool returned error: %v", err)
	}
	if len(totals) != 1 || totals[0].UserID != "user-a" || totals[0].Points != 6 || totals[0].EventCount != 2 {
		t.Fatalf("SaveMatchResultWithPointEvents should replace only group-a standing events, got %#v", totals)
	}
}

func TestPredictionRepositorySaveMatchResultWithPointEventsErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.SaveMatchResultWithPointEvents(ctx, "pool-id", domain.MatchResult{MatchID: "match-id"}, "admin-id", nil, "", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("SaveMatchResultWithPointEvents context error = %v", err)
	}
	if _, err := repository.SaveMatchResultWithPointEvents(context.Background(), "", domain.MatchResult{MatchID: "match-id"}, "admin-id", nil, "", nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("SaveMatchResultWithPointEvents invalid pool error = %v", err)
	}
}

func TestPredictionRepositoryUpsertStandingAndListStandingsByPoolUser(t *testing.T) {
	repository := NewPredictionRepository()
	createdAt := time.Date(2026, time.June, 11, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	created, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		GroupID:   " group-a ",
		TeamIDs:   []string{"team-a", "team-b"},
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("UpsertStanding create returned error: %v", err)
	}
	if created.ID == "" || !created.CreatedAt.Equal(createdAt) {
		t.Fatalf("UpsertStanding create returned unexpected prediction: %#v", created)
	}

	created.TeamIDs[0] = "mutated"
	listedAfterMutation, err := repository.ListStandingsByPoolUser(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListStandingsByPoolUser after mutation returned error: %v", err)
	}
	if listedAfterMutation[0].TeamIDs[0] != "team-a" {
		t.Fatalf("standing team ids should be cloned, got %#v", listedAfterMutation[0].TeamIDs)
	}

	updated, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    " pool-id ",
		UserID:    " user-id ",
		GroupID:   " group-a ",
		TeamIDs:   []string{"team-b", "team-a"},
		CreatedAt: updatedAt,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		t.Fatalf("UpsertStanding update returned error: %v", err)
	}
	if updated.ID != listedAfterMutation[0].ID || !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("UpsertStanding update should preserve identity and creation date, got %#v", updated)
	}

	_, err = repository.UpsertStanding(context.Background(), domain.StandingPrediction{
		PoolID:    "other-pool",
		UserID:    "user-id",
		GroupID:   "group-a",
		TeamIDs:   []string{"team-a", "team-b"},
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("UpsertStanding other pool returned error: %v", err)
	}

	standings, err := repository.ListStandingsByPoolUser(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListStandingsByPoolUser returned error: %v", err)
	}
	if len(standings) != 1 || standings[0].ID != created.ID || standings[0].TeamIDs[0] != "team-b" {
		t.Fatalf("ListStandingsByPoolUser returned unexpected standings: %#v", standings)
	}

	groupStandings, err := repository.ListStandingsByPoolGroup(context.Background(), " pool-id ", " group-a ")
	if err != nil {
		t.Fatalf("ListStandingsByPoolGroup returned error: %v", err)
	}
	if len(groupStandings) != 1 || groupStandings[0].ID != created.ID || groupStandings[0].UserID != "user-id" {
		t.Fatalf("ListStandingsByPoolGroup returned unexpected standings: %#v", groupStandings)
	}
}

func TestPredictionRepositoryUpsertStandingAndListStandingsErrors(t *testing.T) {
	repository := NewPredictionRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repository.UpsertStanding(ctx, domain.StandingPrediction{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("UpsertStanding context error = %v", err)
	}
	if _, err := repository.ListStandingsByPoolUser(ctx, "pool-id", "user-id"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListStandingsByPoolUser context error = %v", err)
	}
	if _, err := repository.ListStandingsByPoolGroup(ctx, "pool-id", "group-a"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListStandingsByPoolGroup context error = %v", err)
	}

	previousReader := randomReader
	randomReader = failingRandomReader{}
	t.Cleanup(func() {
		randomReader = previousReader
	})

	if _, err := repository.UpsertStanding(context.Background(), domain.StandingPrediction{PoolID: "pool-id", UserID: "user-id", GroupID: "group-a"}); err == nil || err.Error() != "random failed" {
		t.Fatalf("UpsertStanding random error = %v, want random failed", err)
	}
}
