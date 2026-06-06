package domain

import "time"

const (
	MaxPredictionCloseHoursBefore = 720
	MaxScoringRulePoints          = 1000
	MaxPrizeWinners               = 20
)

const (
	RankingTiePolicySplitEqual = "split_equal"
	RankingTiePolicyAutomatic  = "automatic"
	RankingTiePolicyManual     = "manual"
)

const (
	RankingTiebreakerExactScore      = "exact_score"
	RankingTiebreakerMatchResult     = "match_result"
	RankingTiebreakerGroupPosition   = "group_position_exact"
	RankingTiebreakerUnderdogBonus   = "underdog_bonus"
	RankingTiebreakerGlobalPoints    = "global_points"
	RankingTiebreakerTotalEventCount = "total_event_count"
)

const (
	ScoringRuleExactScore         = "exact_score"
	ScoringRuleScoreDifference    = "score_difference"
	ScoringRuleMatchResult        = "match_result"
	ScoringRuleGroupPositionExact = "group_position_exact"
	ScoringRuleUnderdogBonus      = "underdog_bonus"
	ScoringRuleGlobalChampion     = "global_champion"
	ScoringRuleGlobalRunnerUp     = "global_runner_up"
	ScoringRuleGlobalThirdPlace   = "global_third_place"
	ScoringRuleGlobalFourthPlace  = "global_fourth_place"
	ScoringRuleGlobalTopScorer    = "global_top_scorer"
	ScoringRuleGlobalTopAssistant = "global_top_assistant"
	ScoringRuleGlobalYellowExact  = "global_yellow_cards_exact"
	ScoringRuleGlobalYellowRange  = "global_yellow_cards_range"
	ScoringRuleGlobalRedExact     = "global_red_cards_exact"
	ScoringRuleGlobalRedRange     = "global_red_cards_range"
	ScoringRuleGlobalPenaltyExact = "global_penalties_exact"
	ScoringRuleGlobalPenaltyRange = "global_penalties_range"
	ScoringRuleGlobalBestDefense  = "global_best_defense"
)

const (
	PrizeRuleRanking = "ranking"

	GlobalPredictionPrizeTypeNone       = "none"
	GlobalPredictionPrizeTypeFixed      = "fixed"
	GlobalPredictionPrizeTypePercentage = "percentage"

	GlobalPredictionPrizeShareSplitEqual = "split_equal"
)

type PredictionMode string
type MatchResultScoringMode string
type PredictionSettingsOverrideScope string

const (
	PredictionModeScore            PredictionMode = "score"
	PredictionModeOutcome          PredictionMode = "outcome"
	PredictionModeScoreWithOutcome PredictionMode = "score_with_outcome"

	MatchResultScoringModeExclusive  MatchResultScoringMode = "exclusive"
	MatchResultScoringModeCumulative MatchResultScoringMode = "cumulative"

	PredictionSettingsOverrideScopeStage PredictionSettingsOverrideScope = "stage"
	PredictionSettingsOverrideScopeMatch PredictionSettingsOverrideScope = "match"

	PredictionSettingsSourcePool  = "pool"
	PredictionSettingsSourceStage = "stage"
	PredictionSettingsSourceMatch = "match"
)

type Pool struct {
	ID                          string
	TournamentID                string
	Name                        string
	Description                 string
	InviteCode                  string
	EntryFeeCents               int64
	Currency                    string
	CollectionResponsibleUserID string
	PredictionCloseHoursBefore  int
	PredictionMode              PredictionMode
	MatchResultScoringMode      MatchResultScoringMode
	RankingTiePolicy            string
	CreatedBy                   string
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
	CurrentUserID               string
	CurrentUserRole             PoolParticipantRole
	Theme                       PoolTheme
	Participants                []PoolParticipant
	PrizeRules                  []PrizeRule
	ScoringRules                []ScoringRule
}

type PoolTheme struct {
	ID             string
	PoolID         string
	DisplayName    string
	LogoURL        string
	BannerURL      string
	MascotURL      string
	PrimaryColor   string
	SecondaryColor string
	AccentColor    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PoolParticipantRole string

const (
	PoolParticipantRoleParticipant PoolParticipantRole = "participant"
	PoolParticipantRoleAdmin       PoolParticipantRole = "pool_admin"
)

type PaymentStatus string
type PaymentMethod string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusConfirmed PaymentStatus = "confirmed"
	PaymentStatusRejected  PaymentStatus = "rejected"

	PaymentMethodCash         PaymentMethod = "cash"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodDeposit      PaymentMethod = "deposit"
)

type PoolParticipant struct {
	ID            string
	PoolID        string
	UserID        string
	UserName      string
	Username      string
	Role          PoolParticipantRole
	PaymentStatus PaymentStatus
	PrizeEligible bool
	JoinedAt      time.Time
}

func (p Pool) IsPoolAdmin() bool {
	return p.CurrentUserRole == PoolParticipantRoleAdmin
}

func (p Pool) CanManagePool() bool {
	return p.IsPoolAdmin()
}

func (p Pool) CanManagePayments(userID string) bool {
	return p.IsPoolAdmin() || p.CollectionResponsibleUserID == userID
}

func (p Pool) CanManagePrizeRules() bool {
	return p.IsPoolAdmin()
}

func (p Pool) CanManageResults() bool {
	return p.IsPoolAdmin()
}

func (p Pool) CanManageScoringRules() bool {
	return p.IsPoolAdmin()
}

func (p Pool) CanManagePredictionSettings() bool {
	return p.IsPoolAdmin()
}

func (p Pool) CanManageTheme() bool {
	return p.IsPoolAdmin()
}

func (p Pool) CanManageUnderdogBonuses() bool {
	return p.IsPoolAdmin()
}

type ScoringRule struct {
	Code    string
	Points  int
	Enabled bool
}

type PredictionSettingsOverride struct {
	ID                     string
	PoolID                 string
	ScopeType              PredictionSettingsOverrideScope
	StageID                string
	MatchID                string
	PredictionMode         *PredictionMode
	MatchResultScoringMode *MatchResultScoringMode
	UnderdogBonusEnabled   *bool
	UnderdogBonusPoints    *int
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type EffectiveMatchPredictionSettings struct {
	PoolID                       string
	MatchID                      string
	StageID                      string
	PredictionMode               PredictionMode
	MatchResultScoringMode       MatchResultScoringMode
	UnderdogBonusEnabled         bool
	UnderdogBonusPoints          int
	PredictionModeSource         string
	MatchResultScoringModeSource string
	UnderdogBonusEnabledSource   string
	UnderdogBonusPointsSource    string
}

func DefaultScoringRules() []ScoringRule {
	return []ScoringRule{
		{Code: ScoringRuleExactScore, Points: 5, Enabled: true},
		{Code: ScoringRuleScoreDifference, Points: 2, Enabled: true},
		{Code: ScoringRuleMatchResult, Points: 3, Enabled: true},
		{Code: ScoringRuleGroupPositionExact, Points: 2, Enabled: true},
		{Code: ScoringRuleUnderdogBonus, Points: 2, Enabled: false},
	}
}

func DefaultPredictionMode() PredictionMode {
	return PredictionModeScoreWithOutcome
}

func DefaultMatchResultScoringMode() MatchResultScoringMode {
	return MatchResultScoringModeExclusive
}

type PrizeRule struct {
	ID               string
	PoolID           string
	Type             string
	Position         int
	Percentage       float64
	FixedAmountCents int64
	Currency         string
	Description      string
	CreatedAt        time.Time
}

type PrizePayout struct {
	Position             int
	Percentage           float64
	EstimatedAmountCents int64
	Description          string
}

type PrizePreview struct {
	PoolID              string
	Currency            string
	ConfirmedTotalCents int64
	RankingTiePolicy    string
	Rules               []PrizeRule
	Payouts             []PrizePayout
}

type RankingTiebreaker struct {
	ID        string
	PoolID    string
	Code      string
	Priority  int
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RankingManualTiebreaker struct {
	ID        string
	PoolID    string
	UserID    string
	Priority  int
	Reason    string
	UpdatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RankingManualTiebreakerAuditLog struct {
	ID        string
	PoolID    string
	ActorID   string
	Reason    string
	Previous  []RankingManualTiebreaker
	Current   []RankingManualTiebreaker
	CreatedAt time.Time
}

type GlobalPredictionPrizePreview struct {
	PoolID              string
	Currency            string
	ConfirmedTotalCents int64
	Prizes              []GlobalPredictionPrize
}

type GlobalPredictionPrize struct {
	DefinitionID          string
	Code                  string
	Label                 string
	PrizeType             string
	PrizeFixedAmountCents int64
	PrizePercentage       float64
	PrizeSharePolicy      string
	EstimatedTotalCents   int64
	ResultRecorded        bool
	Winners               []GlobalPredictionPrizeWinner
}

type GlobalPredictionPrizeWinner struct {
	UserID               string
	UserName             string
	Username             string
	PredictionID         string
	EstimatedAmountCents int64
}

type Payment struct {
	ID          string
	PoolID      string
	UserID      string
	AmountCents int64
	Currency    string
	Method      PaymentMethod
	Status      PaymentStatus
	Reference   string
	ConfirmedBy string
	ConfirmedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PaymentCollection struct {
	PoolID              string
	Currency            string
	ConfirmedTotalCents int64
	Payments            []Payment
}
