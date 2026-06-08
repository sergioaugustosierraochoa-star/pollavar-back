package httpadapter

import (
	"time"

	"pollavar-back/internal/core/domain"
)

type tournamentSummaryResponse struct {
	ID            string                  `json:"id"`
	Name          string                  `json:"name"`
	Slug          string                  `json:"slug"`
	Sport         string                  `json:"sport"`
	FormatCode    string                  `json:"format_code"`
	StartsAt      time.Time               `json:"starts_at"`
	EndsAt        time.Time               `json:"ends_at"`
	ThemeTemplate tournamentThemeResponse `json:"theme_template"`
	Tiebreakers   []string                `json:"tiebreakers"`
	GroupCount    int                     `json:"group_count"`
	TeamCount     int                     `json:"team_count"`
}

type tournamentResponse struct {
	ID               string                    `json:"id"`
	Name             string                    `json:"name"`
	Slug             string                    `json:"slug"`
	Sport            string                    `json:"sport"`
	FormatCode       string                    `json:"format_code"`
	StartsAt         time.Time                 `json:"starts_at"`
	EndsAt           time.Time                 `json:"ends_at"`
	ThemeTemplate    tournamentThemeResponse   `json:"theme_template"`
	Tiebreakers      []string                  `json:"tiebreakers"`
	Groups           []groupResponse           `json:"groups"`
	Matches          []matchResponse           `json:"matches"`
	AdvancementRules []advancementRuleResponse `json:"advancement_rules"`
}

type tournamentThemeResponse struct {
	LogoURL        string `json:"logo_url"`
	BannerURL      string `json:"banner_url"`
	MascotURL      string `json:"mascot_url"`
	PrimaryColor   string `json:"primary_color"`
	SecondaryColor string `json:"secondary_color"`
	AccentColor    string `json:"accent_color"`
}

type groupResponse struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Teams []teamResponse `json:"teams"`
}

type teamResponse struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	ShortName      string   `json:"short_name"`
	CountryCode    string   `json:"country_code"`
	Aliases        []string `json:"aliases"`
	LogoURL        string   `json:"logo_url"`
	PrimaryColor   string   `json:"primary_color"`
	SecondaryColor string   `json:"secondary_color"`
	Kind           string   `json:"kind"`
}

type matchResponse struct {
	ID             string        `json:"id"`
	TournamentID   string        `json:"tournament_id"`
	StageID        string        `json:"stage_id"`
	StageName      string        `json:"stage_name"`
	StageType      string        `json:"stage_type"`
	StageRoundSize int           `json:"stage_round_size"`
	GroupID        string        `json:"group_id"`
	GroupName      string        `json:"group_name"`
	MatchNumber    int           `json:"match_number"`
	HomeTeam       *teamResponse `json:"home_team,omitempty"`
	AwayTeam       *teamResponse `json:"away_team,omitempty"`
	HomeSlot       string        `json:"home_slot"`
	AwaySlot       string        `json:"away_slot"`
	HomeSlotConfig slotResponse  `json:"home_slot_config"`
	AwaySlotConfig slotResponse  `json:"away_slot_config"`
	StartsAt       time.Time     `json:"starts_at"`
	Venue          string        `json:"venue"`
	Status         string        `json:"status"`
}

type slotResponse struct {
	Type     string `json:"type"`
	SourceID string `json:"source_id"`
	Rank     int    `json:"rank"`
	Label    string `json:"label"`
}

type advancementRuleResponse struct {
	ID                string `json:"id"`
	TournamentID      string `json:"tournament_id"`
	FromStageID       string `json:"from_stage_id"`
	FromStageName     string `json:"from_stage_name"`
	ToStageID         string `json:"to_stage_id"`
	ToStageName       string `json:"to_stage_name"`
	RuleType          string `json:"rule_type"`
	Rank              int    `json:"rank"`
	Qualifiers        int    `json:"qualifiers"`
	SourceRank        int    `json:"source_rank"`
	SourceMatchID     string `json:"source_match_id"`
	SourceMatchNumber int    `json:"source_match_number"`
	TargetMatchID     string `json:"target_match_id"`
	TargetMatchNumber int    `json:"target_match_number"`
	TargetSlot        string `json:"target_slot"`
	Priority          int    `json:"priority"`
	Label             string `json:"label"`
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
		ID:            tournament.ID,
		Name:          tournament.Name,
		Slug:          tournament.Slug,
		Sport:         tournament.Sport,
		FormatCode:    tournament.FormatCode,
		StartsAt:      tournament.StartsAt,
		EndsAt:        tournament.EndsAt,
		ThemeTemplate: mapTournamentTheme(tournament.ThemeTemplate),
		Tiebreakers:   mapTiebreakers(tournament.Tiebreakers),
		GroupCount:    len(tournament.Groups),
		TeamCount:     teamCount(tournament.Groups),
	}
}

func mapTournament(tournament domain.Tournament) tournamentResponse {
	groups := make([]groupResponse, 0, len(tournament.Groups))
	for _, group := range tournament.Groups {
		groups = append(groups, mapGroup(group))
	}
	matches := make([]matchResponse, 0, len(tournament.Matches))
	for _, match := range tournament.Matches {
		matches = append(matches, mapMatch(match))
	}
	advancementRules := make([]advancementRuleResponse, 0, len(tournament.AdvancementRules))
	for _, rule := range tournament.AdvancementRules {
		advancementRules = append(advancementRules, mapAdvancementRule(rule))
	}

	return tournamentResponse{
		ID:               tournament.ID,
		Name:             tournament.Name,
		Slug:             tournament.Slug,
		Sport:            tournament.Sport,
		FormatCode:       tournament.FormatCode,
		StartsAt:         tournament.StartsAt,
		EndsAt:           tournament.EndsAt,
		ThemeTemplate:    mapTournamentTheme(tournament.ThemeTemplate),
		Tiebreakers:      mapTiebreakers(tournament.Tiebreakers),
		Groups:           groups,
		Matches:          matches,
		AdvancementRules: advancementRules,
	}
}

func mapTiebreakers(tiebreakers []domain.AdvancementTiebreaker) []string {
	normalized, valid := domain.NormalizeAdvancementTiebreakers(tiebreakers)
	if !valid {
		return nil
	}
	response := make([]string, 0, len(normalized))
	for _, tiebreaker := range normalized {
		response = append(response, string(tiebreaker))
	}
	return response
}

func mapTournamentTheme(theme domain.TournamentTheme) tournamentThemeResponse {
	return tournamentThemeResponse{
		LogoURL:        theme.LogoURL,
		BannerURL:      theme.BannerURL,
		MascotURL:      theme.MascotURL,
		PrimaryColor:   theme.PrimaryColor,
		SecondaryColor: theme.SecondaryColor,
		AccentColor:    theme.AccentColor,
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
		ID:             team.ID,
		Name:           team.Name,
		ShortName:      team.ShortName,
		CountryCode:    team.CountryCode,
		Aliases:        team.Aliases,
		LogoURL:        team.LogoURL,
		PrimaryColor:   team.PrimaryColor,
		SecondaryColor: team.SecondaryColor,
		Kind:           team.Kind,
	}
}

func mapMatch(match domain.Match) matchResponse {
	return matchResponse{
		ID:             match.ID,
		TournamentID:   match.TournamentID,
		StageID:        match.StageID,
		StageName:      match.StageName,
		StageType:      match.StageType,
		StageRoundSize: match.StageRoundSize,
		GroupID:        match.GroupID,
		GroupName:      match.GroupName,
		MatchNumber:    match.MatchNumber,
		HomeTeam:       mapOptionalTeam(match.HomeTeam),
		AwayTeam:       mapOptionalTeam(match.AwayTeam),
		HomeSlot:       match.HomeSlot,
		AwaySlot:       match.AwaySlot,
		HomeSlotConfig: mapSlot(match.HomeSlotConfig, match.HomeSlot),
		AwaySlotConfig: mapSlot(match.AwaySlotConfig, match.AwaySlot),
		StartsAt:       match.StartsAt,
		Venue:          match.Venue,
		Status:         match.Status,
	}
}

func mapSlot(slot domain.MatchSlot, fallbackLabel string) slotResponse {
	if slot.Label == "" {
		slot.Label = fallbackLabel
	}
	return slotResponse{
		Type:     slot.Type,
		SourceID: slot.SourceID,
		Rank:     slot.Rank,
		Label:    slot.Label,
	}
}

func mapAdvancementRule(rule domain.AdvancementRule) advancementRuleResponse {
	return advancementRuleResponse{
		ID:                rule.ID,
		TournamentID:      rule.TournamentID,
		FromStageID:       rule.FromStageID,
		FromStageName:     rule.FromStageName,
		ToStageID:         rule.ToStageID,
		ToStageName:       rule.ToStageName,
		RuleType:          rule.RuleType,
		Rank:              rule.Rank,
		Qualifiers:        rule.Qualifiers,
		SourceRank:        rule.SourceRank,
		SourceMatchID:     rule.SourceMatchID,
		SourceMatchNumber: rule.SourceMatchNumber,
		TargetMatchID:     rule.TargetMatchID,
		TargetMatchNumber: rule.TargetMatchNumber,
		TargetSlot:        rule.TargetSlot,
		Priority:          rule.Priority,
		Label:             rule.Label,
	}
}

func mapOptionalTeam(team domain.Team) *teamResponse {
	if team.ID == "" {
		return nil
	}

	response := mapTeam(team)
	return &response
}

func teamCount(groups []domain.Group) int {
	total := 0
	for _, group := range groups {
		total += len(group.Teams)
	}

	return total
}
