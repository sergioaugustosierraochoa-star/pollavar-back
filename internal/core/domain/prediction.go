package domain

import (
	"sort"
	"strings"
	"time"
)

type PredictionClosureStatus string
type PredictionMatchStatusCode string
type MatchOutcome string
type GlobalPredictionValueType string

const (
	PredictionClosureStatusOpen   PredictionClosureStatus = "open"
	PredictionClosureStatusClosed PredictionClosureStatus = "closed"

	PredictionMatchStatusPending        PredictionMatchStatusCode = "pending"
	PredictionMatchStatusComplete       PredictionMatchStatusCode = "complete"
	PredictionMatchStatusClosed         PredictionMatchStatusCode = "closed"
	PredictionMatchStatusOfficialResult PredictionMatchStatusCode = "official_result"
	PredictionMatchStatusScored         PredictionMatchStatusCode = "scored"

	MatchOutcomeHome MatchOutcome = "home"
	MatchOutcomeDraw MatchOutcome = "draw"
	MatchOutcomeAway MatchOutcome = "away"

	GlobalPredictionValueTypeTeam        GlobalPredictionValueType = "team"
	GlobalPredictionValueTypePlayer      GlobalPredictionValueType = "player"
	GlobalPredictionValueTypeText        GlobalPredictionValueType = "text"
	GlobalPredictionValueTypeNumber      GlobalPredictionValueType = "number"
	GlobalPredictionValueTypeNumberRange GlobalPredictionValueType = "number_range"
	GlobalPredictionValueTypeBoolean     GlobalPredictionValueType = "boolean"
)

type Prediction struct {
	ID        string
	PoolID    string
	UserID    string
	MatchID   string
	HasScore  bool
	HomeScore int
	AwayScore int
	Outcome   MatchOutcome
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ClosedPrediction struct {
	Prediction Prediction
	Match      Match
	ClosesAt   time.Time
}

type StandingPrediction struct {
	ID        string
	PoolID    string
	UserID    string
	GroupID   string
	TeamIDs   []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PredictionSummary struct {
	TotalMatches     int
	PredictedMatches int
	MissingMatches   int
	OpenMatches      int
	ClosedMatches    int
	ScoredMatches    int
}

type MatchResult struct {
	PoolID       string
	MatchID      string
	HomeScore    int
	AwayScore    int
	ResultStatus string
	RecordedAt   time.Time
}

type MatchResultAuditAction string

const (
	MatchResultAuditActionCreated MatchResultAuditAction = "match_result_created"
	MatchResultAuditActionUpdated MatchResultAuditAction = "match_result_updated"
)

type MatchResultSnapshot struct {
	HomeScore    int
	AwayScore    int
	ResultStatus string
}

type MatchResultAuditLog struct {
	ID          string
	PoolID      string
	MatchID     string
	ActorUserID string
	Action      MatchResultAuditAction
	Previous    *MatchResultSnapshot
	Current     MatchResultSnapshot
	CreatedAt   time.Time
}

type PointEvent struct {
	PoolID               string
	UserID               string
	PredictionID         string
	StandingPredictionID string
	GlobalPredictionID   string
	RuleCode             string
	Points               int
	Explanation          string
	CreatedAt            time.Time
}

type PredictionPointTotal struct {
	PredictionID string
	Points       int
	EventCount   int
}

type UserPointTotal struct {
	UserID     string
	Points     int
	EventCount int
	RuleCounts map[string]int
}

type RankingEntry struct {
	Position    int
	Participant PoolParticipant
	Points      int
	EventCount  int
	RuleCounts  map[string]int
}

type PointEventDetail struct {
	PoolID               string
	UserID               string
	PredictionID         string
	StandingPredictionID string
	GlobalPredictionID   string
	MatchID              string
	MatchNumber          int
	RuleCode             string
	Points               int
	Explanation          string
	CreatedAt            time.Time
}

type PredictionReportRow struct {
	Type            string
	PoolID          string
	UserID          string
	UserName        string
	Username        string
	PredictionID    string
	MatchID         string
	MatchNumber     int
	DefinitionCode  string
	DefinitionLabel string
	ValueType       string
	HomeScore       *int
	AwayScore       *int
	Outcome         MatchOutcome
	ValueText       string
	ValueNumber     *int
	RangeMin        *int
	RangeMax        *int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type RankingPaymentReportRow struct {
	PoolID        string
	UserID        string
	UserName      string
	Username      string
	Position      int
	Points        int
	EventCount    int
	PrizeCents    int64
	PaymentCents  int64
	Currency      string
	PaymentStatus string
}

type AuditLogFilter struct {
	EntityType string
	Action     string
	ActorID    string
	From       *time.Time
	To         *time.Time
	Limit      int
}

type AuditLog struct {
	ID          string
	ActorUserID string
	ActorName   string
	EntityType  string
	EntityID    string
	Action      string
	Metadata    string
	CreatedAt   time.Time
}

type PredictionMatchStatus struct {
	MatchID           string
	PredictionID      string
	Status            PredictionMatchStatusCode
	HasPrediction     bool
	Closed            bool
	HasOfficialResult bool
	Scored            bool
	Points            int
	OfficialResult    *MatchResult
	ResolvedHomeTeam  Team
	ResolvedAwayTeam  Team
}

type PredictionClosure struct {
	ID                  string
	PoolID              string
	MatchID             string
	ClosesAt            time.Time
	ClosedAt            *time.Time
	Status              PredictionClosureStatus
	SnapshotGeneratedAt *time.Time
	CreatedAt           time.Time
}

type PredictionSnapshot struct {
	ID          string
	PoolID      string
	MatchID     string
	GeneratedAt time.Time
	RowCount    int
	Checksum    string
	Entries     []PredictionSnapshotEntry
}

type PredictionSnapshotEntry struct {
	ID              string
	SnapshotID      string
	PredictionID    string
	UserID          string
	ParticipantName string
	HasPrediction   bool
	HomeScore       *int
	AwayScore       *int
	Outcome         MatchOutcome
	PredictedAt     *time.Time
	UpdatedAt       *time.Time
}

type MatchUnderdogBonus struct {
	ID              string
	PoolID          string
	MatchID         string
	Enabled         bool
	Outcome         MatchOutcome
	Source          string
	HomeProbability *float64
	DrawProbability *float64
	AwayProbability *float64
	LockedAt        *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type GlobalPredictionDefinition struct {
	ID                    string
	PoolID                string
	Code                  string
	Label                 string
	ValueType             GlobalPredictionValueType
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
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type GlobalPredictionTemplate struct {
	ID             string
	PoolID         string
	Code           string
	Label          string
	ValueType      GlobalPredictionValueType
	Sport          string
	Category       string
	ResolutionMode string
	Enabled        bool
	PointsEnabled  bool
	PrizeEnabled   bool
	Points         int
	SortOrder      int
	DefaultEnabled bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

const (
	GlobalPredictionSportGeneral  = "general"
	GlobalPredictionSportFootball = "football"

	GlobalPredictionResolutionManual    = "manual"
	GlobalPredictionResolutionAutomatic = "automatic"
)

type GlobalPrediction struct {
	ID           string
	PoolID       string
	UserID       string
	DefinitionID string
	Code         string
	ValueType    GlobalPredictionValueType
	ValueText    string
	ValueNumber  *int
	RangeMin     *int
	RangeMax     *int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type GlobalPredictionResult struct {
	ID           string
	PoolID       string
	DefinitionID string
	Code         string
	ValueType    GlobalPredictionValueType
	ValueText    string
	ValueNumber  *int
	RangeMin     *int
	RangeMax     *int
	RecordedBy   string
	RecordedAt   time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type GlobalPredictionAlias struct {
	ID           string
	PoolID       string
	DefinitionID string
	Code         string
	AliasText    string
	AliasKey     string
	TargetText   string
	TargetKey    string
	CreatedBy    string
	UpdatedBy    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type GlobalPredictionAnswerSummary struct {
	PoolID                string
	DefinitionID          string
	Code                  string
	Label                 string
	ValueType             GlobalPredictionValueType
	ResultRecorded        bool
	ResultValueText       string
	ResultNormalizedValue string
	Answers               []GlobalPredictionAnswerGroup
}

type GlobalPredictionAnswerGroup struct {
	ValueText             string
	NormalizedValue       string
	PredictionCount       int
	Approved              bool
	AliasID               string
	TargetValueText       string
	TargetNormalizedValue string
	UpdatedBy             string
	UpdatedAt             time.Time
}

func DefaultGlobalPredictionDefinitions(poolID string, now time.Time) []GlobalPredictionDefinition {
	return DefaultGlobalPredictionDefinitionsForSport(poolID, GlobalPredictionSportFootball, now)
}

func DefaultGlobalPredictionDefinitionsForSport(poolID string, sport string, now time.Time) []GlobalPredictionDefinition {
	templates := GlobalPredictionTemplatesForSport(sport)
	definitions := make([]GlobalPredictionDefinition, 0, len(templates))
	for _, template := range templates {
		if !template.Enabled || !template.DefaultEnabled {
			continue
		}
		definitions = append(definitions, GlobalPredictionDefinitionFromTemplate(poolID, template, now))
	}

	return definitions
}

func GlobalPredictionDefinitionFromTemplate(poolID string, template GlobalPredictionTemplate, now time.Time) GlobalPredictionDefinition {
	return GlobalPredictionDefinition{
		PoolID:           poolID,
		Code:             template.Code,
		Label:            template.Label,
		ValueType:        template.ValueType,
		Enabled:          true,
		PointsEnabled:    template.PointsEnabled,
		PrizeEnabled:     false,
		PrizeType:        GlobalPredictionPrizeTypeNone,
		PrizeSharePolicy: GlobalPredictionPrizeShareSplitEqual,
		Points:           template.Points,
		SortOrder:        template.SortOrder,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

func GlobalPredictionTemplatesForSport(sport string) []GlobalPredictionTemplate {
	normalizedSport := normalizeGlobalPredictionSport(sport)
	allTemplates := DefaultGlobalPredictionTemplates()
	templates := make([]GlobalPredictionTemplate, 0, len(allTemplates))
	for _, template := range allTemplates {
		if template.Sport == GlobalPredictionSportGeneral || template.Sport == normalizedSport {
			templates = append(templates, template)
		}
	}
	sortGlobalPredictionTemplates(templates)

	return templates
}

func DefaultGlobalPredictionTemplates() []GlobalPredictionTemplate {
	templates := append(globalPredictionGeneralTemplates(), globalPredictionFootballTemplates()...)
	for index := range templates {
		if templates[index].ID == "" {
			templates[index].ID = "builtin-" + templates[index].Code
		}
	}
	sortGlobalPredictionTemplates(templates)

	return templates
}

func sortGlobalPredictionTemplates(templates []GlobalPredictionTemplate) {
	sort.Slice(templates, func(i int, j int) bool {
		if templates[i].SortOrder != templates[j].SortOrder {
			return templates[i].SortOrder < templates[j].SortOrder
		}
		return templates[i].Code < templates[j].Code
	})
}

func globalPredictionGeneralTemplates() []GlobalPredictionTemplate {
	return []GlobalPredictionTemplate{
		{Code: ScoringRuleGlobalChampion, Label: "Campeon", ValueType: GlobalPredictionValueTypeTeam, Sport: GlobalPredictionSportGeneral, Category: "positions", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 10, SortOrder: 10, DefaultEnabled: true},
		{Code: ScoringRuleGlobalRunnerUp, Label: "Subcampeon", ValueType: GlobalPredictionValueTypeTeam, Sport: GlobalPredictionSportGeneral, Category: "positions", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 8, SortOrder: 20, DefaultEnabled: true},
		{Code: ScoringRuleGlobalThirdPlace, Label: "Tercer puesto", ValueType: GlobalPredictionValueTypeTeam, Sport: GlobalPredictionSportGeneral, Category: "positions", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 6, SortOrder: 30, DefaultEnabled: true},
		{Code: ScoringRuleGlobalFourthPlace, Label: "Cuarto puesto", ValueType: GlobalPredictionValueTypeTeam, Sport: GlobalPredictionSportGeneral, Category: "positions", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 5, SortOrder: 40, DefaultEnabled: true},
	}
}

func globalPredictionFootballTemplates() []GlobalPredictionTemplate {
	return []GlobalPredictionTemplate{
		{Code: ScoringRuleGlobalTopScorer, Label: "Goleador", ValueType: GlobalPredictionValueTypePlayer, Sport: GlobalPredictionSportFootball, Category: "players", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 50, DefaultEnabled: true},
		{Code: ScoringRuleGlobalTopAssistant, Label: "Asistente", ValueType: GlobalPredictionValueTypePlayer, Sport: GlobalPredictionSportFootball, Category: "players", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 3, SortOrder: 60, DefaultEnabled: true},
		{Code: ScoringRuleGlobalBestDefense, Label: "Valla menos vencida", ValueType: GlobalPredictionValueTypeTeam, Sport: GlobalPredictionSportFootball, Category: "teams", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 65, DefaultEnabled: false},
		{Code: ScoringRuleGlobalYellowExact, Label: "Total amarillas exacto", ValueType: GlobalPredictionValueTypeNumber, Sport: GlobalPredictionSportFootball, Category: "discipline", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 10, SortOrder: 70, DefaultEnabled: true},
		{Code: ScoringRuleGlobalYellowRange, Label: "Total amarillas por rango", ValueType: GlobalPredictionValueTypeNumberRange, Sport: GlobalPredictionSportFootball, Category: "discipline", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 5, SortOrder: 80, DefaultEnabled: true},
		{Code: ScoringRuleGlobalRedExact, Label: "Total rojas exacto", ValueType: GlobalPredictionValueTypeNumber, Sport: GlobalPredictionSportFootball, Category: "discipline", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 8, SortOrder: 90, DefaultEnabled: true},
		{Code: ScoringRuleGlobalRedRange, Label: "Total rojas por rango", ValueType: GlobalPredictionValueTypeNumberRange, Sport: GlobalPredictionSportFootball, Category: "discipline", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 100, DefaultEnabled: true},
		{Code: ScoringRuleGlobalPenaltyExact, Label: "Penales cobrados exacto", ValueType: GlobalPredictionValueTypeNumber, Sport: GlobalPredictionSportFootball, Category: "events", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 8, SortOrder: 110, DefaultEnabled: true},
		{Code: ScoringRuleGlobalPenaltyRange, Label: "Penales cobrados por rango", ValueType: GlobalPredictionValueTypeNumberRange, Sport: GlobalPredictionSportFootball, Category: "events", ResolutionMode: GlobalPredictionResolutionManual, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 120, DefaultEnabled: true},
	}
}

func normalizeGlobalPredictionSport(sport string) string {
	switch strings.ToLower(strings.TrimSpace(sport)) {
	case "football", "futbol", "soccer":
		return GlobalPredictionSportFootball
	default:
		return GlobalPredictionSportGeneral
	}
}
