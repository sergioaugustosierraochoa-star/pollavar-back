package domain

import "time"

type Tournament struct {
	ID         string
	Name       string
	Slug       string
	Sport      string
	FormatCode string
	StartsAt   time.Time
	EndsAt     time.Time
	Groups     []Group
	Matches    []Match
}

type Group struct {
	ID    string
	Name  string
	Teams []Team
}

type Team struct {
	ID          string
	Name        string
	ShortName   string
	CountryCode string
}

type Match struct {
	ID           string
	TournamentID string
	StageID      string
	GroupID      string
	GroupName    string
	MatchNumber  int
	HomeTeam     Team
	AwayTeam     Team
	HomeSlot     string
	AwaySlot     string
	StartsAt     time.Time
	Venue        string
	Status       string
}
