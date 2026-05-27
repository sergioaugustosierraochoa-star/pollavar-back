package httpadapter

import (
	"time"

	"pollavar-back/internal/core/domain"
)

type tournamentSummaryResponse struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	Sport      string    `json:"sport"`
	FormatCode string    `json:"format_code"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	GroupCount int       `json:"group_count"`
	TeamCount  int       `json:"team_count"`
}

type tournamentResponse struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Slug       string          `json:"slug"`
	Sport      string          `json:"sport"`
	FormatCode string          `json:"format_code"`
	StartsAt   time.Time       `json:"starts_at"`
	EndsAt     time.Time       `json:"ends_at"`
	Groups     []groupResponse `json:"groups"`
}

type groupResponse struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Teams []teamResponse `json:"teams"`
}

type teamResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ShortName   string `json:"short_name"`
	CountryCode string `json:"country_code"`
}

func mapTournamentSummaries(tournaments []domain.Tournament) []tournamentSummaryResponse {
	responses := make([]tournamentSummaryResponse, 0, len(tournaments))
	for _, tournament := range tournaments {
		responses = append(responses, mapTournamentSummary(tournament))
	}

	return responses
}

func mapTournamentSummary(tournament domain.Tournament) tournamentSummaryResponse {
	return tournamentSummaryResponse{
		ID:         tournament.ID,
		Name:       tournament.Name,
		Slug:       tournament.Slug,
		Sport:      tournament.Sport,
		FormatCode: tournament.FormatCode,
		StartsAt:   tournament.StartsAt,
		EndsAt:     tournament.EndsAt,
		GroupCount: len(tournament.Groups),
		TeamCount:  teamCount(tournament.Groups),
	}
}

func mapTournament(tournament domain.Tournament) tournamentResponse {
	groups := make([]groupResponse, 0, len(tournament.Groups))
	for _, group := range tournament.Groups {
		groups = append(groups, mapGroup(group))
	}

	return tournamentResponse{
		ID:         tournament.ID,
		Name:       tournament.Name,
		Slug:       tournament.Slug,
		Sport:      tournament.Sport,
		FormatCode: tournament.FormatCode,
		StartsAt:   tournament.StartsAt,
		EndsAt:     tournament.EndsAt,
		Groups:     groups,
	}
}

func mapGroup(group domain.Group) groupResponse {
	teams := make([]teamResponse, 0, len(group.Teams))
	for _, team := range group.Teams {
		teams = append(teams, mapTeam(team))
	}

	return groupResponse{
		ID:    group.ID,
		Name:  group.Name,
		Teams: teams,
	}
}

func mapTeam(team domain.Team) teamResponse {
	return teamResponse{
		ID:          team.ID,
		Name:        team.Name,
		ShortName:   team.ShortName,
		CountryCode: team.CountryCode,
	}
}

func teamCount(groups []domain.Group) int {
	total := 0
	for _, group := range groups {
		total += len(group.Teams)
	}

	return total
}
