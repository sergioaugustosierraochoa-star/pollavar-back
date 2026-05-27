package postgres

import (
	"context"
	"database/sql"
	"time"

	"pollavar-back/internal/core/domain"
)

type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
}

type Rows interface {
	Close()
	Err() error
	Next() bool
	Scan(dest ...any) error
}

type TournamentRepository struct {
	db Queryer
}

func NewTournamentRepository(db Queryer) TournamentRepository {
	return TournamentRepository{db: db}
}

func (r TournamentRepository) List(ctx context.Context) ([]domain.Tournament, error) {
	return r.queryTournaments(ctx, "")
}

func (r TournamentRepository) GetBySlug(ctx context.Context, slug string) (domain.Tournament, error) {
	tournaments, err := r.queryTournaments(ctx, slug)
	if err != nil {
		return domain.Tournament{}, err
	}
	if len(tournaments) == 0 {
		return domain.Tournament{}, domain.ErrTournamentNotFound
	}

	return tournaments[0], nil
}

func (r TournamentRepository) queryTournaments(ctx context.Context, slug string) ([]domain.Tournament, error) {
	query := listTournamentsQuery
	args := []any(nil)
	if slug != "" {
		query = tournamentBySlugQuery
		args = []any{slug}
	}

	resultRows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer resultRows.Close()

	tournaments, err := scanTournaments(resultRows)
	if err != nil {
		return nil, err
	}
	if err := resultRows.Err(); err != nil {
		return nil, err
	}

	return tournaments, nil
}

func scanTournaments(resultRows Rows) ([]domain.Tournament, error) {
	tournaments := make([]domain.Tournament, 0)
	tournamentIndexes := make(map[string]int)
	groupIndexes := make(map[string]map[string]int)

	for resultRows.Next() {
		var tournamentID string
		var tournamentName string
		var tournamentSlug string
		var sport string
		var formatCode string
		var startsAt sql.NullTime
		var endsAt sql.NullTime
		var groupID sql.NullString
		var groupName sql.NullString
		var groupSortOrder sql.NullInt64
		var teamID sql.NullString
		var teamName sql.NullString
		var teamShortName sql.NullString
		var teamCountryCode sql.NullString
		var positionLabel sql.NullString

		if err := resultRows.Scan(
			&tournamentID,
			&tournamentName,
			&tournamentSlug,
			&sport,
			&formatCode,
			&startsAt,
			&endsAt,
			&groupID,
			&groupName,
			&groupSortOrder,
			&teamID,
			&teamName,
			&teamShortName,
			&teamCountryCode,
			&positionLabel,
		); err != nil {
			return nil, err
		}

		tournamentIndex, exists := tournamentIndexes[tournamentID]
		if !exists {
			tournaments = append(tournaments, domain.Tournament{
				ID:         tournamentID,
				Name:       tournamentName,
				Slug:       tournamentSlug,
				Sport:      sport,
				FormatCode: formatCode,
				StartsAt:   timeValue(startsAt),
				EndsAt:     timeValue(endsAt),
				Groups:     []domain.Group{},
			})
			tournamentIndex = len(tournaments) - 1
			tournamentIndexes[tournamentID] = tournamentIndex
			groupIndexes[tournamentID] = make(map[string]int)
		}

		if !groupID.Valid {
			continue
		}

		groups := groupIndexes[tournamentID]
		groupIndex, exists := groups[groupID.String]
		if !exists {
			tournaments[tournamentIndex].Groups = append(tournaments[tournamentIndex].Groups, domain.Group{
				ID:    groupID.String,
				Name:  stringValue(groupName),
				Teams: []domain.Team{},
			})
			groupIndex = len(tournaments[tournamentIndex].Groups) - 1
			groups[groupID.String] = groupIndex
		}

		if !teamID.Valid {
			continue
		}

		tournaments[tournamentIndex].Groups[groupIndex].Teams = append(
			tournaments[tournamentIndex].Groups[groupIndex].Teams,
			domain.Team{
				ID:          teamID.String,
				Name:        stringValue(teamName),
				ShortName:   stringValue(teamShortName),
				CountryCode: stringValue(teamCountryCode),
			},
		)
	}

	return tournaments, nil
}

func timeValue(value sql.NullTime) time.Time {
	if value.Valid {
		return value.Time
	}

	return time.Time{}
}

func stringValue(value sql.NullString) string {
	if value.Valid {
		return value.String
	}

	return ""
}

const tournamentRowsQuery = `
SELECT
    t.id::text,
    t.name,
    t.slug,
    t.sport,
    t.format_code,
    t.starts_at,
    t.ends_at,
    g.id::text,
    g.name,
    g.sort_order,
    tm.id::text,
    tm.name,
    tm.short_name,
    tm.country_code,
    gt.position_label
FROM tournaments t
LEFT JOIN tournament_groups g ON g.tournament_id = t.id
LEFT JOIN group_teams gt ON gt.group_id = g.id
LEFT JOIN teams tm ON tm.id = gt.team_id
`

const listTournamentsQuery = tournamentRowsQuery + `
ORDER BY t.starts_at NULLS LAST, t.name, g.sort_order NULLS LAST, gt.position_label NULLS LAST
`

const tournamentBySlugQuery = tournamentRowsQuery + `
WHERE t.slug = $1
ORDER BY g.sort_order NULLS LAST, gt.position_label NULLS LAST
`
