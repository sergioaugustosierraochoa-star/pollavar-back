package domain

import "time"

type PredictionClosureStatus string

const (
	PredictionClosureStatusOpen   PredictionClosureStatus = "open"
	PredictionClosureStatusClosed PredictionClosureStatus = "closed"
)

type Prediction struct {
	ID        string
	PoolID    string
	UserID    string
	MatchID   string
	HomeScore int
	AwayScore int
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
	HomeScore       int
	AwayScore       int
	PredictedAt     time.Time
	UpdatedAt       time.Time
}
