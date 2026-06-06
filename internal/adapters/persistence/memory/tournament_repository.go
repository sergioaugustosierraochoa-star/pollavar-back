package memory

import (
	"context"
	"fmt"
	"slices"
	"time"

	"pollavar-back/internal/core/domain"
)

type TournamentRepository struct {
	tournaments []domain.Tournament
}

func NewTournamentRepository() *TournamentRepository {
	return &TournamentRepository{
		tournaments: []domain.Tournament{worldCup2026()},
	}
}

func (r *TournamentRepository) List(ctx context.Context) ([]domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tournaments := make([]domain.Tournament, 0, len(r.tournaments))
	for _, tournament := range r.tournaments {
		summary := cloneTournament(tournament)
		summary.Matches = nil
		summary.AdvancementRules = nil
		tournaments = append(tournaments, summary)
	}

	return tournaments, nil
}

func (r *TournamentRepository) GetByID(ctx context.Context, id string) (domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return domain.Tournament{}, err
	}

	for _, tournament := range r.tournaments {
		if tournament.ID == id {
			return cloneTournament(tournament), nil
		}
	}

	return domain.Tournament{}, domain.ErrTournamentNotFound
}

func (r *TournamentRepository) GetBySlug(ctx context.Context, slug string) (domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return domain.Tournament{}, err
	}

	for _, tournament := range r.tournaments {
		if tournament.Slug == slug {
			return cloneTournament(tournament), nil
		}
	}

	return domain.Tournament{}, domain.ErrTournamentNotFound
}

func (r *TournamentRepository) SaveGeneratedBracket(ctx context.Context, tournamentID string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if tournamentID == "" || len(matches) == 0 {
		return nil, nil, domain.ErrInvalidInput
	}

	for tournamentIndex := range r.tournaments {
		if r.tournaments[tournamentIndex].ID != tournamentID {
			continue
		}

		savedMatches := slices.Clone(matches)
		matchIDs := make(map[string]string, len(savedMatches))
		for _, match := range savedMatches {
			matchIDs[match.ID] = match.ID
		}
		savedRules := make([]domain.AdvancementRule, 0, len(rules))
		for _, rule := range rules {
			savedRules = append(savedRules, remapGeneratedRuleMatchIDs(rule, matchIDs))
		}
		r.tournaments[tournamentIndex].Matches = append(r.tournaments[tournamentIndex].Matches, savedMatches...)
		r.tournaments[tournamentIndex].AdvancementRules = append(r.tournaments[tournamentIndex].AdvancementRules, savedRules...)
		return slices.Clone(savedMatches), slices.Clone(savedRules), nil
	}

	return nil, nil, domain.ErrTournamentNotFound
}

func (r *TournamentRepository) UpdateTiebreakers(ctx context.Context, tournamentID string, tiebreakers []domain.AdvancementTiebreaker) (domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return domain.Tournament{}, err
	}
	if tournamentID == "" || len(tiebreakers) == 0 {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	for tournamentIndex := range r.tournaments {
		if r.tournaments[tournamentIndex].ID != tournamentID {
			continue
		}
		r.tournaments[tournamentIndex].Tiebreakers = slices.Clone(tiebreakers)
		return cloneTournament(r.tournaments[tournamentIndex]), nil
	}

	return domain.Tournament{}, domain.ErrTournamentNotFound
}

func (r *TournamentRepository) UpdateMatchSlotOverride(ctx context.Context, override domain.MatchSlotOverride) (domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return domain.Tournament{}, err
	}
	if override.TournamentID == "" || override.MatchID == "" || override.ActorUserID == "" || override.Reason == "" || (override.HomeTeamID != "" && override.HomeTeamID == override.AwayTeamID) {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	for tournamentIndex := range r.tournaments {
		if r.tournaments[tournamentIndex].ID != override.TournamentID {
			continue
		}
		matchIndex := -1
		stageID := ""
		for index, match := range r.tournaments[tournamentIndex].Matches {
			if match.ID == override.MatchID {
				matchIndex = index
				stageID = match.StageID
				break
			}
		}
		if matchIndex < 0 {
			return domain.Tournament{}, domain.ErrInvalidInput
		}

		homeTeam, found := teamByID(r.tournaments[tournamentIndex], override.HomeTeamID)
		if !found {
			return domain.Tournament{}, domain.ErrInvalidInput
		}
		awayTeam, found := teamByID(r.tournaments[tournamentIndex], override.AwayTeamID)
		if !found {
			return domain.Tournament{}, domain.ErrInvalidInput
		}

		selectedTeams := map[string]bool{}
		if override.HomeTeamID != "" {
			selectedTeams[override.HomeTeamID] = true
		}
		if override.AwayTeamID != "" {
			selectedTeams[override.AwayTeamID] = true
		}
		for index := range r.tournaments[tournamentIndex].Matches {
			if index == matchIndex || r.tournaments[tournamentIndex].Matches[index].StageID != stageID {
				continue
			}
			if selectedTeams[r.tournaments[tournamentIndex].Matches[index].HomeTeam.ID] {
				r.tournaments[tournamentIndex].Matches[index].HomeTeam = domain.Team{}
			}
			if selectedTeams[r.tournaments[tournamentIndex].Matches[index].AwayTeam.ID] {
				r.tournaments[tournamentIndex].Matches[index].AwayTeam = domain.Team{}
			}
		}

		r.tournaments[tournamentIndex].Matches[matchIndex].HomeTeam = homeTeam
		r.tournaments[tournamentIndex].Matches[matchIndex].AwayTeam = awayTeam
		return cloneTournament(r.tournaments[tournamentIndex]), nil
	}

	return domain.Tournament{}, domain.ErrTournamentNotFound
}

func teamByID(tournament domain.Tournament, teamID string) (domain.Team, bool) {
	if teamID == "" {
		return domain.Team{}, true
	}
	for _, group := range tournament.Groups {
		for _, team := range group.Teams {
			if team.ID == teamID {
				return team, true
			}
		}
	}
	for _, match := range tournament.Matches {
		if match.HomeTeam.ID == teamID {
			return match.HomeTeam, true
		}
		if match.AwayTeam.ID == teamID {
			return match.AwayTeam, true
		}
	}
	return domain.Team{}, false
}

func cloneTournament(tournament domain.Tournament) domain.Tournament {
	tournament.Tiebreakers = slices.Clone(tournament.Tiebreakers)
	tournament.Groups = cloneGroups(tournament.Groups)
	tournament.Matches = slices.Clone(tournament.Matches)
	tournament.AdvancementRules = slices.Clone(tournament.AdvancementRules)

	return tournament
}

func cloneGroups(groups []domain.Group) []domain.Group {
	cloned := make([]domain.Group, 0, len(groups))
	for _, group := range groups {
		group.Teams = slices.Clone(group.Teams)
		cloned = append(cloned, group)
	}

	return cloned
}

func remapGeneratedRuleMatchIDs(rule domain.AdvancementRule, matchIDs map[string]string) domain.AdvancementRule {
	if savedID, exists := matchIDs[rule.SourceMatchID]; exists {
		rule.SourceMatchID = savedID
	}
	if savedID, exists := matchIDs[rule.TargetMatchID]; exists {
		rule.TargetMatchID = savedID
	}
	return rule
}

func worldCup2026() domain.Tournament {
	return domain.Tournament{
		ID:          "fifa-world-cup-2026",
		Name:        "FIFA World Cup 2026",
		Slug:        "fifa-world-cup-2026",
		Sport:       "football",
		FormatCode:  "groups_plus_knockout_48_12x4_best8_thirds",
		StartsAt:    time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC),
		EndsAt:      time.Date(2026, time.July, 19, 23, 59, 59, 0, time.UTC),
		Tiebreakers: domain.DefaultAdvancementTiebreakers(),
		ThemeTemplate: domain.TournamentTheme{
			PrimaryColor:   "#007A3D",
			SecondaryColor: "#111827",
			AccentColor:    "#C8A45D",
		},
		Groups: []domain.Group{
			group("A", team("Mexico", "MEX", "MEX"), team("South Africa", "RSA", "ZAF"), team("Korea Republic", "KOR", "KOR"), team("Czechia", "CZE", "CZE")),
			group("B", team("Canada", "CAN", "CAN"), team("Bosnia and Herzegovina", "BIH", "BIH"), team("Qatar", "QAT", "QAT"), team("Switzerland", "SUI", "CHE")),
			group("C", team("Brazil", "BRA", "BRA"), team("Morocco", "MAR", "MAR"), team("Haiti", "HAI", "HTI"), team("Scotland", "SCO", "SCO")),
			group("D", team("United States", "USA", "USA"), team("Paraguay", "PAR", "PRY"), team("Australia", "AUS", "AUS"), team("Turkiye", "TUR", "TUR")),
			group("E", team("Germany", "GER", "DEU"), team("Curacao", "CUW", "CUW"), team("Cote d'Ivoire", "CIV", "CIV"), team("Ecuador", "ECU", "ECU")),
			group("F", team("Netherlands", "NED", "NLD"), team("Japan", "JPN", "JPN"), team("Sweden", "SWE", "SWE"), team("Tunisia", "TUN", "TUN")),
			group("G", team("Belgium", "BEL", "BEL"), team("Egypt", "EGY", "EGY"), team("IR Iran", "IRN", "IRN"), team("New Zealand", "NZL", "NZL")),
			group("H", team("Spain", "ESP", "ESP"), team("Cabo Verde", "CPV", "CPV"), team("Saudi Arabia", "KSA", "SAU"), team("Uruguay", "URU", "URY")),
			group("I", team("France", "FRA", "FRA"), team("Senegal", "SEN", "SEN"), team("Iraq", "IRQ", "IRQ"), team("Norway", "NOR", "NOR")),
			group("J", team("Argentina", "ARG", "ARG"), team("Algeria", "ALG", "DZA"), team("Austria", "AUT", "AUT"), team("Jordan", "JOR", "JOR")),
			group("K", team("Portugal", "POR", "PRT"), team("DR Congo", "COD", "COD"), team("Uzbekistan", "UZB", "UZB"), team("Colombia", "COL", "COL")),
			group("L", team("England", "ENG", "ENG"), team("Croatia", "CRO", "HRV"), team("Ghana", "GHA", "GHA"), team("Panama", "PAN", "PAN")),
		},
		Matches:          worldCup2026Matches(),
		AdvancementRules: worldCup2026AdvancementRules(),
	}
}

func worldCup2026AdvancementRules() []domain.AdvancementRule {
	return []domain.AdvancementRule{
		{
			ID:            "fifa-world-cup-2026-advance-top-2",
			TournamentID:  "fifa-world-cup-2026",
			FromStageID:   "fifa-world-cup-2026-group-stage",
			FromStageName: "Group Stage",
			RuleType:      "top_n_per_group",
			Qualifiers:    2,
			Priority:      1,
			Label:         "Clasifican los dos primeros de cada grupo",
		},
		{
			ID:            "fifa-world-cup-2026-advance-best-thirds",
			TournamentID:  "fifa-world-cup-2026",
			FromStageID:   "fifa-world-cup-2026-group-stage",
			FromStageName: "Group Stage",
			RuleType:      "best_group_rank",
			SourceRank:    3,
			Qualifiers:    8,
			Priority:      2,
			Label:         "Clasifican los ocho mejores terceros",
		},
	}
}

func group(name string, teams ...domain.Team) domain.Group {
	return domain.Group{
		ID:    "group-" + name,
		Name:  name,
		Teams: teams,
	}
}

func team(name string, shortName string, countryCode string) domain.Team {
	return domain.Team{
		ID:          shortName,
		Name:        name,
		ShortName:   shortName,
		CountryCode: countryCode,
	}
}

func worldCup2026Matches() []domain.Match {
	teams := worldCup2026TeamsByShortName()

	return []domain.Match{
		fixture(1, "A", "MEX", "RSA", et(2026, time.June, 11, 15, 0), "Mexico City Stadium", teams),
		fixture(2, "A", "KOR", "CZE", et(2026, time.June, 11, 22, 0), "Estadio Guadalajara", teams),
		fixture(3, "B", "CAN", "BIH", et(2026, time.June, 12, 15, 0), "Toronto Stadium", teams),
		fixture(4, "D", "USA", "PAR", et(2026, time.June, 12, 21, 0), "Los Angeles Stadium", teams),
		fixture(5, "C", "HAI", "SCO", et(2026, time.June, 13, 21, 0), "Boston Stadium", teams),
		fixture(6, "D", "AUS", "TUR", et(2026, time.June, 13, 0, 0), "BC Place Vancouver", teams),
		fixture(7, "C", "BRA", "MAR", et(2026, time.June, 13, 18, 0), "New York New Jersey Stadium", teams),
		fixture(8, "B", "QAT", "SUI", et(2026, time.June, 13, 15, 0), "San Francisco Bay Area Stadium", teams),
		fixture(9, "E", "CIV", "ECU", et(2026, time.June, 14, 19, 0), "Philadelphia Stadium", teams),
		fixture(10, "E", "GER", "CUW", et(2026, time.June, 14, 13, 0), "Houston Stadium", teams),
		fixture(11, "F", "NED", "JPN", et(2026, time.June, 14, 16, 0), "Dallas Stadium", teams),
		fixture(12, "F", "SWE", "TUN", et(2026, time.June, 14, 22, 0), "Estadio Monterrey", teams),
		fixture(13, "H", "KSA", "URU", et(2026, time.June, 15, 18, 0), "Miami Stadium", teams),
		fixture(14, "H", "ESP", "CPV", et(2026, time.June, 15, 12, 0), "Atlanta Stadium", teams),
		fixture(15, "G", "IRN", "NZL", et(2026, time.June, 15, 21, 0), "Los Angeles Stadium", teams),
		fixture(16, "G", "BEL", "EGY", et(2026, time.June, 15, 15, 0), "Seattle Stadium", teams),
		fixture(17, "I", "FRA", "SEN", et(2026, time.June, 16, 15, 0), "New York New Jersey Stadium", teams),
		fixture(18, "I", "IRQ", "NOR", et(2026, time.June, 16, 18, 0), "Boston Stadium", teams),
		fixture(19, "J", "ARG", "ALG", et(2026, time.June, 16, 21, 0), "Kansas City Stadium", teams),
		fixture(20, "J", "AUT", "JOR", et(2026, time.June, 16, 0, 0), "San Francisco Bay Area Stadium", teams),
		fixture(21, "L", "GHA", "PAN", et(2026, time.June, 17, 19, 0), "Toronto Stadium", teams),
		fixture(22, "L", "ENG", "CRO", et(2026, time.June, 17, 16, 0), "Dallas Stadium", teams),
		fixture(23, "K", "POR", "COD", et(2026, time.June, 17, 15, 0), "Houston Stadium", teams),
		fixture(24, "K", "UZB", "COL", et(2026, time.June, 17, 22, 0), "Mexico City Stadium", teams),
		fixture(25, "A", "CZE", "RSA", et(2026, time.June, 18, 12, 0), "Atlanta Stadium", teams),
		fixture(26, "B", "SUI", "BIH", et(2026, time.June, 18, 15, 0), "Los Angeles Stadium", teams),
		fixture(27, "B", "CAN", "QAT", et(2026, time.June, 18, 18, 0), "BC Place Vancouver", teams),
		fixture(28, "A", "MEX", "KOR", et(2026, time.June, 18, 21, 0), "Estadio Guadalajara", teams),
		fixture(29, "C", "BRA", "HAI", et(2026, time.June, 19, 20, 30), "Philadelphia Stadium", teams),
		fixture(30, "C", "SCO", "MAR", et(2026, time.June, 19, 18, 0), "Boston Stadium", teams),
		fixture(31, "D", "TUR", "PAR", et(2026, time.June, 19, 23, 0), "San Francisco Bay Area Stadium", teams),
		fixture(32, "D", "USA", "AUS", et(2026, time.June, 19, 15, 0), "Seattle Stadium", teams),
		fixture(33, "E", "GER", "CIV", et(2026, time.June, 20, 16, 0), "Toronto Stadium", teams),
		fixture(34, "E", "ECU", "CUW", et(2026, time.June, 20, 20, 0), "Kansas City Stadium", teams),
		fixture(35, "F", "NED", "SWE", et(2026, time.June, 20, 13, 0), "Houston Stadium", teams),
		fixture(36, "F", "TUN", "JPN", et(2026, time.June, 20, 0, 0), "Estadio Monterrey", teams),
		fixture(37, "H", "URU", "CPV", et(2026, time.June, 21, 18, 0), "Miami Stadium", teams),
		fixture(38, "H", "ESP", "KSA", et(2026, time.June, 21, 12, 0), "Atlanta Stadium", teams),
		fixture(39, "G", "BEL", "IRN", et(2026, time.June, 21, 15, 0), "Los Angeles Stadium", teams),
		fixture(40, "G", "NZL", "EGY", et(2026, time.June, 21, 21, 0), "BC Place Vancouver", teams),
		fixture(41, "I", "NOR", "SEN", et(2026, time.June, 22, 20, 0), "New York New Jersey Stadium", teams),
		fixture(42, "I", "FRA", "IRQ", et(2026, time.June, 22, 17, 0), "Philadelphia Stadium", teams),
		fixture(43, "J", "ARG", "AUT", et(2026, time.June, 22, 13, 0), "Dallas Stadium", teams),
		fixture(44, "J", "JOR", "ALG", et(2026, time.June, 22, 23, 0), "San Francisco Bay Area Stadium", teams),
		fixture(45, "L", "ENG", "GHA", et(2026, time.June, 23, 16, 0), "Boston Stadium", teams),
		fixture(46, "L", "PAN", "CRO", et(2026, time.June, 23, 19, 0), "Toronto Stadium", teams),
		fixture(47, "K", "POR", "UZB", et(2026, time.June, 23, 13, 0), "Houston Stadium", teams),
		fixture(48, "K", "COL", "COD", et(2026, time.June, 23, 22, 0), "Estadio Guadalajara", teams),
		fixture(49, "C", "SCO", "BRA", et(2026, time.June, 24, 18, 0), "Miami Stadium", teams),
		fixture(50, "C", "MAR", "HAI", et(2026, time.June, 24, 18, 0), "Atlanta Stadium", teams),
		fixture(51, "B", "SUI", "CAN", et(2026, time.June, 24, 15, 0), "BC Place Vancouver", teams),
		fixture(52, "B", "BIH", "QAT", et(2026, time.June, 24, 15, 0), "Seattle Stadium", teams),
		fixture(53, "A", "CZE", "MEX", et(2026, time.June, 24, 21, 0), "Mexico City Stadium", teams),
		fixture(54, "A", "RSA", "KOR", et(2026, time.June, 24, 21, 0), "Estadio Monterrey", teams),
		fixture(55, "E", "CUW", "CIV", et(2026, time.June, 25, 16, 0), "Philadelphia Stadium", teams),
		fixture(56, "E", "ECU", "GER", et(2026, time.June, 25, 16, 0), "New York New Jersey Stadium", teams),
		fixture(57, "F", "JPN", "SWE", et(2026, time.June, 25, 19, 0), "Dallas Stadium", teams),
		fixture(58, "F", "TUN", "NED", et(2026, time.June, 25, 19, 0), "Kansas City Stadium", teams),
		fixture(59, "D", "TUR", "USA", et(2026, time.June, 25, 22, 0), "Los Angeles Stadium", teams),
		fixture(60, "D", "PAR", "AUS", et(2026, time.June, 25, 22, 0), "San Francisco Bay Area Stadium", teams),
		fixture(61, "I", "NOR", "FRA", et(2026, time.June, 26, 15, 0), "Boston Stadium", teams),
		fixture(62, "I", "SEN", "IRQ", et(2026, time.June, 26, 15, 0), "Toronto Stadium", teams),
		fixture(63, "G", "EGY", "IRN", et(2026, time.June, 26, 23, 0), "Seattle Stadium", teams),
		fixture(64, "G", "NZL", "BEL", et(2026, time.June, 26, 23, 0), "BC Place Vancouver", teams),
		fixture(65, "H", "CPV", "KSA", et(2026, time.June, 26, 20, 0), "Houston Stadium", teams),
		fixture(66, "H", "URU", "ESP", et(2026, time.June, 26, 20, 0), "Estadio Guadalajara", teams),
		fixture(67, "L", "PAN", "ENG", et(2026, time.June, 27, 17, 0), "New York New Jersey Stadium", teams),
		fixture(68, "L", "CRO", "GHA", et(2026, time.June, 27, 17, 0), "Philadelphia Stadium", teams),
		fixture(69, "J", "ALG", "AUT", et(2026, time.June, 27, 22, 0), "Kansas City Stadium", teams),
		fixture(70, "J", "JOR", "ARG", et(2026, time.June, 27, 22, 0), "Dallas Stadium", teams),
		fixture(71, "K", "COL", "POR", et(2026, time.June, 27, 19, 30), "Miami Stadium", teams),
		fixture(72, "K", "COD", "UZB", et(2026, time.June, 27, 19, 30), "Atlanta Stadium", teams),
	}
}

func fixture(number int, groupName string, home string, away string, startsAt time.Time, venue string, teams map[string]domain.Team) domain.Match {
	return domain.Match{
		ID:             fmt.Sprintf("fifa-world-cup-2026-match-%03d", number),
		TournamentID:   "fifa-world-cup-2026",
		StageID:        "fifa-world-cup-2026-group-stage",
		StageName:      "Group Stage",
		StageType:      "group",
		StageRoundSize: 0,
		GroupID:        "group-" + groupName,
		GroupName:      groupName,
		MatchNumber:    number,
		HomeTeam:       teams[home],
		AwayTeam:       teams[away],
		HomeSlot:       home,
		AwaySlot:       away,
		HomeSlotConfig: domain.MatchSlot{Type: "team", SourceID: teams[home].ID, Label: home},
		AwaySlotConfig: domain.MatchSlot{Type: "team", SourceID: teams[away].ID, Label: away},
		StartsAt:       startsAt,
		Venue:          venue,
		Status:         "scheduled",
	}
}

func et(year int, month time.Month, day int, hour int, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.FixedZone("ET", -4*60*60)).UTC()
}

func worldCup2026TeamsByShortName() map[string]domain.Team {
	teams := []domain.Team{
		team("Mexico", "MEX", "MEX"),
		team("South Africa", "RSA", "ZAF"),
		team("Korea Republic", "KOR", "KOR"),
		team("Czechia", "CZE", "CZE"),
		team("Canada", "CAN", "CAN"),
		team("Bosnia and Herzegovina", "BIH", "BIH"),
		team("Qatar", "QAT", "QAT"),
		team("Switzerland", "SUI", "CHE"),
		team("Brazil", "BRA", "BRA"),
		team("Morocco", "MAR", "MAR"),
		team("Haiti", "HAI", "HTI"),
		team("Scotland", "SCO", "SCO"),
		team("United States", "USA", "USA"),
		team("Paraguay", "PAR", "PRY"),
		team("Australia", "AUS", "AUS"),
		team("Turkiye", "TUR", "TUR"),
		team("Germany", "GER", "DEU"),
		team("Curacao", "CUW", "CUW"),
		team("Cote d'Ivoire", "CIV", "CIV"),
		team("Ecuador", "ECU", "ECU"),
		team("Netherlands", "NED", "NLD"),
		team("Japan", "JPN", "JPN"),
		team("Sweden", "SWE", "SWE"),
		team("Tunisia", "TUN", "TUN"),
		team("Belgium", "BEL", "BEL"),
		team("Egypt", "EGY", "EGY"),
		team("IR Iran", "IRN", "IRN"),
		team("New Zealand", "NZL", "NZL"),
		team("Spain", "ESP", "ESP"),
		team("Cabo Verde", "CPV", "CPV"),
		team("Saudi Arabia", "KSA", "SAU"),
		team("Uruguay", "URU", "URY"),
		team("France", "FRA", "FRA"),
		team("Senegal", "SEN", "SEN"),
		team("Iraq", "IRQ", "IRQ"),
		team("Norway", "NOR", "NOR"),
		team("Argentina", "ARG", "ARG"),
		team("Algeria", "ALG", "DZA"),
		team("Austria", "AUT", "AUT"),
		team("Jordan", "JOR", "JOR"),
		team("Portugal", "POR", "PRT"),
		team("DR Congo", "COD", "COD"),
		team("Uzbekistan", "UZB", "UZB"),
		team("Colombia", "COL", "COL"),
		team("England", "ENG", "ENG"),
		team("Croatia", "CRO", "HRV"),
		team("Ghana", "GHA", "GHA"),
		team("Panama", "PAN", "PAN"),
	}

	byShortName := make(map[string]domain.Team, len(teams))
	for _, team := range teams {
		byShortName[team.ShortName] = team
	}

	return byShortName
}
