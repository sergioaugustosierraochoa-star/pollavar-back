package domain

import "time"

type PredictionClosureStatus string
type PredictionMatchStatusCode string
type MatchOutcome string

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
