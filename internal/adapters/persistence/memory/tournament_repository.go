package memory

import (
	"context"
	"slices"
	"time"

	"pollavar-back/internal/core/domain"
)

type TournamentRepository struct {
	tournaments []domain.Tournament
}

func NewTournamentRepository() TournamentRepository {
	return TournamentRepository{
		tournaments: []domain.Tournament{worldCup2026()},
	}
}

func (r TournamentRepository) List(ctx context.Context) ([]domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tournaments := slices.Clone(r.tournaments)
	return tournaments, nil
}

func (r TournamentRepository) GetBySlug(ctx context.Context, slug string) (domain.Tournament, error) {
	if err := ctx.Err(); err != nil {
		return domain.Tournament{}, err
	}

	for _, tournament := range r.tournaments {
		if tournament.Slug == slug {
			return tournament, nil
		}
	}

	return domain.Tournament{}, domain.ErrTournamentNotFound
}

func worldCup2026() domain.Tournament {
	return domain.Tournament{
		ID:         "fifa-world-cup-2026",
		Name:       "FIFA World Cup 2026",
		Slug:       "fifa-world-cup-2026",
		Sport:      "football",
		FormatCode: "groups_plus_knockout_48_12x4_best8_thirds",
		StartsAt:   time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2026, time.July, 19, 23, 59, 59, 0, time.UTC),
		Groups: []domain.Group{
			group("A", team("Mexico", "MEX", "MEX"), team("South Africa", "RSA", "ZAF"), team("Korea Republic", "KOR", "KOR"), team("Czechia", "CZE", "CZE")),
			group("B", team("Canada", "CAN", "CAN"), team("Bosnia and Herzegovina", "BIH", "BIH"), team("Qatar", "QAT", "QAT"), team("Switzerland", "SUI", "CHE")),
			group("C", team("Brazil", "BRA", "BRA"), team("Morocco", "MAR", "MAR"), team("Haiti", "HAI", "HTI"), team("Scotland", "SCO", "SCO")),
			group("D", team("United States", "USA", "USA"), team("Paraguay", "PAR", "PRY"), team("Australia", "AUS", "AUS"), team("Turkiye", "TUR", "TUR")),
			group("E", team("Germany", "GER", "DEU"), team("Curacao", "CUW", "CUW"), team("Cote d'Ivoire", "CIV", "CIV"), team("Ecuador", "ECU", "ECU")),
			group("F", team("Netherlands", "NED", "NLD"), team("Japan", "JPN", "JPN"), team("Tunisia", "TUN", "TUN"), team("Sweden", "SWE", "SWE")),
			group("G", team("Belgium", "BEL", "BEL"), team("Egypt", "EGY", "EGY"), team("IR Iran", "IRN", "IRN"), team("New Zealand", "NZL", "NZL")),
			group("H", team("Spain", "ESP", "ESP"), team("Cabo Verde", "CPV", "CPV"), team("Saudi Arabia", "KSA", "SAU"), team("Uruguay", "URU", "URY")),
			group("I", team("France", "FRA", "FRA"), team("Senegal", "SEN", "SEN"), team("Norway", "NOR", "NOR"), team("Iraq", "IRQ", "IRQ")),
			group("J", team("Argentina", "ARG", "ARG"), team("Algeria", "ALG", "DZA"), team("Austria", "AUT", "AUT"), team("Jordan", "JOR", "JOR")),
			group("K", team("Portugal", "POR", "PRT"), team("Colombia", "COL", "COL"), team("Uzbekistan", "UZB", "UZB"), team("DR Congo", "COD", "COD")),
			group("L", team("England", "ENG", "ENG"), team("Croatia", "CRO", "HRV"), team("Ghana", "GHA", "GHA"), team("Panama", "PAN", "PAN")),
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
