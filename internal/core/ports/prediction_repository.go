package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type PredictionRepository interface {
	PredictionActivityReader
	GetMatch(ctx context.Context, tournamentID string, matchID string) (domain.Match, error)
	ListMatches(ctx context.Context, tournamentID string) ([]domain.Match, error)
	ListAdvancementRules(ctx context.Context, tournamentID string) ([]domain.AdvancementRule, error)
	ListOfficialStandings(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStanding, error)
	ReplaceOfficialStandings(ctx context.Context, poolID string, tournamentID string, stageID string, groupID string, standings []domain.OfficialStanding, actorUserID string, reason string) ([]domain.OfficialStanding, error)
	ListOfficialStandingAuditLogs(ctx context.Context, poolID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error)
	ListMatchResults(ctx context.Context, poolID string) ([]domain.MatchResult, error)
	ListMatchResultAuditLogs(ctx context.Context, poolID string, matchID string) ([]domain.MatchResultAuditLog, error)
	ListAuditLogs(ctx context.Context, poolID string, filter domain.AuditLogFilter) ([]domain.AuditLog, error)
	InsertPoolAuditLog(ctx context.Context, poolID string, actorUserID string, action string, metadata string) (domain.AuditLog, error)
	ListPredictionReportRows(ctx context.Context, poolID string) ([]domain.PredictionReportRow, error)
	ListMatchUnderdogBonuses(ctx context.Context, poolID string) ([]domain.MatchUnderdogBonus, error)
	UpsertMatchUnderdogBonus(ctx context.Context, bonus domain.MatchUnderdogBonus) (domain.MatchUnderdogBonus, error)
	ListGlobalPredictionTemplates(ctx context.Context, poolID string) ([]domain.GlobalPredictionTemplate, error)
	UpsertGlobalPredictionTemplate(ctx context.Context, template domain.GlobalPredictionTemplate) (domain.GlobalPredictionTemplate, error)
	ListGlobalPredictionDefinitions(ctx context.Context, poolID string) ([]domain.GlobalPredictionDefinition, error)
	ReplaceGlobalPredictionDefinitions(ctx context.Context, poolID string, definitions []domain.GlobalPredictionDefinition) ([]domain.GlobalPredictionDefinition, error)
	UpsertGlobalPrediction(ctx context.Context, prediction domain.GlobalPrediction) (domain.GlobalPrediction, error)
	ListGlobalPredictionsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error)
	ListGlobalPredictionsByPoolDefinition(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPrediction, error)
	ListGlobalPredictionResults(ctx context.Context, poolID string) ([]domain.GlobalPredictionResult, error)
	ListGlobalPredictionAliases(ctx context.Context, poolID string, definitionID string) ([]domain.GlobalPredictionAlias, error)
	SaveGlobalPredictionResultWithPointEvents(ctx context.Context, poolID string, result domain.GlobalPredictionResult, recordedBy string, events []domain.PointEvent) (domain.GlobalPredictionResult, error)
	ReplaceGlobalPredictionAliasesWithPointEvents(ctx context.Context, poolID string, definitionID string, targetKey string, aliases []domain.GlobalPredictionAlias, recordedBy string, events []domain.PointEvent) ([]domain.GlobalPredictionAlias, error)
	EnsurePredictionSnapshot(ctx context.Context, poolID string, matchID string, closesAt time.Time, generatedAt time.Time, checksum string, entries []domain.PredictionSnapshotEntry) (domain.PredictionSnapshot, error)
	Upsert(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error)
	ListByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error)
	ListByPoolMatch(ctx context.Context, poolID string, matchID string) ([]domain.Prediction, error)
	ListPointTotalsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PredictionPointTotal, error)
	ListPointTotalsByPool(ctx context.Context, poolID string) ([]domain.UserPointTotal, error)
	ListPointEventDetailsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.PointEventDetail, error)
	SaveMatchResultWithPointEvents(ctx context.Context, poolID string, result domain.MatchResult, recordedBy string, events []domain.PointEvent, standingGroupID string, underdogBonus *domain.MatchUnderdogBonus) (domain.MatchResult, error)
	UpsertStanding(ctx context.Context, prediction domain.StandingPrediction) (domain.StandingPrediction, error)
	ListStandingsByPoolUser(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error)
	ListStandingsByPoolGroup(ctx context.Context, poolID string, groupID string) ([]domain.StandingPrediction, error)
}
