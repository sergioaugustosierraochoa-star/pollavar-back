package ports

import (
	"context"
	"time"

	"pollavar-back/internal/core/domain"
)

type SaveMatchPredictionInput struct {
	PoolID    string
	UserID    string
	MatchID   string
	HasScore  bool
	HomeScore int
	AwayScore int
	Outcome   string
}

type SaveMatchResultInput struct {
	PoolID       string
	UserID       string
	MatchID      string
	HomeScore    int
	AwayScore    int
	ResultStatus string
}

type ListAuditLogsInput struct {
	PoolID     string
	UserID     string
	EntityType string
	Action     string
	ActorID    string
	From       *time.Time
	To         *time.Time
	Limit      int
}

type RecalculatePoolInput struct {
	PoolID string
	UserID string
	Reason string
}

type SaveStandingPredictionInput struct {
	PoolID  string
	UserID  string
	GroupID string
	TeamIDs []string
}

type OfficialStandingInput struct {
	TeamID   string
	Position int
}

type ReplaceOfficialStandingsInput struct {
	PoolID    string
	UserID    string
	StageID   string
	GroupID   string
	Reason    string
	Standings []OfficialStandingInput
}

type SaveMatchUnderdogBonusInput struct {
	PoolID          string
	UserID          string
	MatchID         string
	Enabled         bool
	Outcome         string
	HomeProbability *float64
	DrawProbability *float64
	AwayProbability *float64
}

type PredictionSettingsOverrideInput struct {
	ScopeType              string
	StageID                string
	MatchID                string
	PredictionMode         *string
	MatchResultScoringMode *string
	UnderdogBonusEnabled   *bool
	UnderdogBonusPoints    *int
}

type UpdatePredictionSettingsOverridesInput struct {
	PoolID    string
	UserID    string
	Overrides []PredictionSettingsOverrideInput
}

type GlobalPredictionDefinitionInput struct {
	Code                  string
	Label                 string
	ValueType             string
	Enabled               bool
	PointsEnabled         bool
	PrizeEnabled          bool
	PrizeType             string
	PrizeFixedAmountCents int64
	PrizePercentage       float64
	PrizeSharePolicy      string
	Points                int
	SortOrder             int
	ClosesAt              *time.Time
}

type GlobalPredictionTemplateInput struct {
	PoolID         string
	UserID         string
	Code           string
	Label          string
	ValueType      string
	Sport          string
	Category       string
	ResolutionMode string
	Enabled        bool
	PointsEnabled  bool
	PrizeEnabled   bool
	Points         int
	SortOrder      int
	DefaultEnabled bool
}

type UpdateGlobalPredictionDefinitionsInput struct {
	PoolID      string
	UserID      string
	Definitions []GlobalPredictionDefinitionInput
}

type SaveGlobalPredictionInput struct {
	PoolID         string
	UserID         string
	DefinitionCode string
	ValueText      string
	ValueNumber    *int
	RangeMin       *int
	RangeMax       *int
}

type SaveGlobalPredictionResultInput struct {
	PoolID         string
	UserID         string
	DefinitionCode string
	ValueText      string
	ValueNumber    *int
	RangeMin       *int
	RangeMax       *int
}

type UpdateGlobalPredictionAliasesInput struct {
	PoolID         string
	UserID         string
	DefinitionCode string
	AliasValues    []string
}

type PredictionUseCase interface {
	SaveMatchPrediction(ctx context.Context, input SaveMatchPredictionInput) (domain.Prediction, error)
	SaveMatchResult(ctx context.Context, input SaveMatchResultInput) (domain.MatchResult, error)
	ListMatchUnderdogBonuses(ctx context.Context, poolID string, userID string) ([]domain.MatchUnderdogBonus, error)
	SaveMatchUnderdogBonus(ctx context.Context, input SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error)
	ListPredictionSettingsOverrides(ctx context.Context, poolID string, userID string) ([]domain.PredictionSettingsOverride, error)
	UpdatePredictionSettingsOverrides(ctx context.Context, input UpdatePredictionSettingsOverridesInput) ([]domain.PredictionSettingsOverride, error)
	ListEffectiveMatchPredictionSettings(ctx context.Context, poolID string, userID string) ([]domain.EffectiveMatchPredictionSettings, error)
	ListGlobalPredictionTemplates(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionTemplate, error)
	SaveGlobalPredictionTemplate(ctx context.Context, input GlobalPredictionTemplateInput) (domain.GlobalPredictionTemplate, error)
	ListGlobalPredictionDefinitions(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionDefinition, error)
	UpdateGlobalPredictionDefinitions(ctx context.Context, input UpdateGlobalPredictionDefinitionsInput) ([]domain.GlobalPredictionDefinition, error)
	ListUserGlobalPredictions(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error)
	SaveGlobalPrediction(ctx context.Context, input SaveGlobalPredictionInput) (domain.GlobalPrediction, error)
	ListGlobalPredictionResults(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionResult, error)
	SaveGlobalPredictionResult(ctx context.Context, input SaveGlobalPredictionResultInput) (domain.GlobalPredictionResult, error)
	GetGlobalPredictionAnswerSummary(ctx context.Context, poolID string, userID string, definitionCode string) (domain.GlobalPredictionAnswerSummary, error)
	UpdateGlobalPredictionAliases(ctx context.Context, input UpdateGlobalPredictionAliasesInput) (domain.GlobalPredictionAnswerSummary, error)
	GetGlobalPredictionPrizePreview(ctx context.Context, poolID string, userID string) (domain.GlobalPredictionPrizePreview, error)
	GeneratePredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error)
	GetPredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error)
	ListMatchResultAuditLogs(ctx context.Context, poolID string, userID string, matchID string) ([]domain.MatchResultAuditLog, error)
	ListAuditLogs(ctx context.Context, input ListAuditLogsInput) ([]domain.AuditLog, error)
	RecalculatePool(ctx context.Context, input RecalculatePoolInput) (domain.AuditLog, error)
	ListPredictionReportRows(ctx context.Context, poolID string, userID string) ([]domain.PredictionReportRow, error)
	ListOfficialStandings(ctx context.Context, poolID string, userID string, stageID string, groupID string) ([]domain.OfficialStanding, error)
	ReplaceOfficialStandings(ctx context.Context, input ReplaceOfficialStandingsInput) ([]domain.OfficialStanding, error)
	ListOfficialStandingAuditLogs(ctx context.Context, poolID string, userID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error)
	ListUserPredictions(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error)
	GetPredictionSummary(ctx context.Context, poolID string, userID string) (domain.PredictionSummary, error)
	ListUserPredictionStatuses(ctx context.Context, poolID string, userID string) ([]domain.PredictionMatchStatus, error)
	ListPoolRanking(ctx context.Context, poolID string, userID string) ([]domain.RankingEntry, error)
	ListUserPointDetails(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.PointEventDetail, error)
	ListUserClosedPredictions(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.ClosedPrediction, error)
	SaveStandingPrediction(ctx context.Context, input SaveStandingPredictionInput) (domain.StandingPrediction, error)
	ListUserStandingPredictions(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error)
}
