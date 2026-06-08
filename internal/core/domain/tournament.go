package domain

import "time"

type Tournament struct {
	ID               string
	Name             string
	Slug             string
	Sport            string
	FormatCode       string
	StartsAt         time.Time
	EndsAt           time.Time
	ThemeTemplate    TournamentTheme
	Tiebreakers      []AdvancementTiebreaker
	Groups           []Group
	Matches          []Match
	AdvancementRules []AdvancementRule
}

type TournamentTheme struct {
	LogoURL        string
	BannerURL      string
	MascotURL      string
	PrimaryColor   string
	SecondaryColor string
	AccentColor    string
}

type Group struct {
	ID    string
	Name  string
	Teams []Team
}

type Team struct {
	ID             string
	Name           string
	ShortName      string
	CountryCode    string
	Aliases        []string
	LogoURL        string
	PrimaryColor   string
	SecondaryColor string
	Kind           string
}

type Match struct {
	ID             string
	TournamentID   string
	StageID        string
	StageName      string
	StageType      string
	StageRoundSize int
	GroupID        string
	GroupName      string
	MatchNumber    int
	HomeTeam       Team
	AwayTeam       Team
	HomeSlot       string
	AwaySlot       string
	HomeSlotConfig MatchSlot
	AwaySlotConfig MatchSlot
	StartsAt       time.Time
	Venue          string
	Status         string
}

const MatchStatusScheduled = "scheduled"

type MatchSlot struct {
	Type     string
	SourceID string
	Rank     int
	Label    string
}

type AdvancementRule struct {
	ID                string
	TournamentID      string
	FromStageID       string
	FromStageName     string
	ToStageID         string
	ToStageName       string
	RuleType          string
	Rank              int
	Qualifiers        int
	SourceRank        int
	SourceMatchID     string
	SourceMatchNumber int
	TargetMatchID     string
	TargetMatchNumber int
	TargetSlot        string
	Priority          int
	Label             string
}

type OfficialStanding struct {
	PoolID       string
	TournamentID string
	StageID      string
	GroupID      string
	Team         Team
	Position     int
	Reason       string
	UpdatedBy    string
	UpdatedAt    time.Time
}

type OfficialStandingAuditAction string

const (
	OfficialStandingAuditActionReplaced OfficialStandingAuditAction = "official_standing_replaced"
)

type OfficialStandingAuditLog struct {
	ID           string
	PoolID       string
	TournamentID string
	StageID      string
	GroupID      string
	ActorUserID  string
	Action       OfficialStandingAuditAction
	Previous     []OfficialStanding
	Current      []OfficialStanding
	Reason       string
	CreatedAt    time.Time
}

type MatchSlotOverride struct {
	TournamentID string
	MatchID      string
	StageID      string
	HomeTeamID   string
	AwayTeamID   string
	ActorUserID  string
	Reason       string
	UpdatedAt    time.Time
}
