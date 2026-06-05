package domain

import "time"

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
}

type RankingEntry struct {
	Position    int
	Participant PoolParticipant
	Points      int
	EventCount  int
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
	ID            string
	PoolID        string
	Code          string
	Label         string
	ValueType     GlobalPredictionValueType
	Enabled       bool
	PointsEnabled bool
	PrizeEnabled  bool
	Points        int
	SortOrder     int
	ClosesAt      *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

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

func DefaultGlobalPredictionDefinitions(poolID string, now time.Time) []GlobalPredictionDefinition {
	return []GlobalPredictionDefinition{
		{PoolID: poolID, Code: ScoringRuleGlobalChampion, Label: "Campeon", ValueType: GlobalPredictionValueTypeTeam, Enabled: true, PointsEnabled: true, Points: 10, SortOrder: 10, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalRunnerUp, Label: "Subcampeon", ValueType: GlobalPredictionValueTypeTeam, Enabled: true, PointsEnabled: true, Points: 8, SortOrder: 20, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalThirdPlace, Label: "Tercer puesto", ValueType: GlobalPredictionValueTypeTeam, Enabled: true, PointsEnabled: true, Points: 6, SortOrder: 30, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalFourthPlace, Label: "Cuarto puesto", ValueType: GlobalPredictionValueTypeTeam, Enabled: true, PointsEnabled: true, Points: 5, SortOrder: 40, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalTopScorer, Label: "Goleador", ValueType: GlobalPredictionValueTypePlayer, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 50, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalTopAssistant, Label: "Asistente", ValueType: GlobalPredictionValueTypePlayer, Enabled: true, PointsEnabled: true, Points: 3, SortOrder: 60, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalYellowExact, Label: "Total amarillas exacto", ValueType: GlobalPredictionValueTypeNumber, Enabled: true, PointsEnabled: true, Points: 10, SortOrder: 70, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalYellowRange, Label: "Total amarillas por rango", ValueType: GlobalPredictionValueTypeNumberRange, Enabled: true, PointsEnabled: true, Points: 5, SortOrder: 80, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalRedExact, Label: "Total rojas exacto", ValueType: GlobalPredictionValueTypeNumber, Enabled: true, PointsEnabled: true, Points: 8, SortOrder: 90, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalRedRange, Label: "Total rojas por rango", ValueType: GlobalPredictionValueTypeNumberRange, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 100, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalPenaltyExact, Label: "Penales cobrados exacto", ValueType: GlobalPredictionValueTypeNumber, Enabled: true, PointsEnabled: true, Points: 8, SortOrder: 110, CreatedAt: now, UpdatedAt: now},
		{PoolID: poolID, Code: ScoringRuleGlobalPenaltyRange, Label: "Penales cobrados por rango", ValueType: GlobalPredictionValueTypeNumberRange, Enabled: true, PointsEnabled: true, Points: 4, SortOrder: 120, CreatedAt: now, UpdatedAt: now},
	}
}
