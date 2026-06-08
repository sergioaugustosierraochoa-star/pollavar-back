package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
}

type TournamentQueryer interface {
	Queryer
	Begin(ctx context.Context) (PredictionTransaction, error)
}

type Rows interface {
	Close()
	Err() error
	Next() bool
	Scan(dest ...any) error
}

type TournamentRepository struct {
	db TournamentQueryer
}

func NewTournamentRepository(db TournamentQueryer) TournamentRepository {
	return TournamentRepository{db: db}
}

func (r TournamentRepository) List(ctx context.Context) ([]domain.Tournament, error) {
	return r.queryTournaments(ctx, "")
}

func (r TournamentRepository) GetByID(ctx context.Context, id string) (domain.Tournament, error) {
	tournaments, err := r.queryTournamentRows(ctx, tournamentByIDQuery, id)
	if err != nil {
		return domain.Tournament{}, err
	}
	if len(tournaments) == 0 {
		return domain.Tournament{}, domain.ErrTournamentNotFound
	}

	tournament := tournaments[0]
	matches, err := r.queryMatches(ctx, tournament.ID)
	if err != nil {
		return domain.Tournament{}, err
	}
	tournament.Matches = matches
	advancementRules, err := r.queryAdvancementRules(ctx, tournament.ID)
	if err != nil {
		return domain.Tournament{}, err
	}
	tournament.AdvancementRules = advancementRules

	return tournament, nil
}

func (r TournamentRepository) GetBySlug(ctx context.Context, slug string) (domain.Tournament, error) {
	tournaments, err := r.queryTournaments(ctx, slug)
	if err != nil {
		return domain.Tournament{}, err
	}
	if len(tournaments) == 0 {
		return domain.Tournament{}, domain.ErrTournamentNotFound
	}

	tournament := tournaments[0]
	matches, err := r.queryMatches(ctx, tournament.ID)
	if err != nil {
		return domain.Tournament{}, err
	}
	tournament.Matches = matches
	advancementRules, err := r.queryAdvancementRules(ctx, tournament.ID)
	if err != nil {
		return domain.Tournament{}, err
	}
	tournament.AdvancementRules = advancementRules

	return tournament, nil
}

func (r TournamentRepository) SaveGeneratedBracket(ctx context.Context, tournamentID string, matches []domain.Match, rules []domain.AdvancementRule) ([]domain.Match, []domain.AdvancementRule, error) {
	if tournamentID == "" || len(matches) == 0 {
		return nil, nil, domain.ErrInvalidInput
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	savedMatches := make([]domain.Match, 0, len(matches))
	matchIDs := make(map[string]string, len(matches))
	for _, match := range matches {
		savedMatch, err := insertGeneratedMatch(ctx, tx, tournamentID, match)
		if err != nil {
			return nil, nil, err
		}
		matchIDs[match.ID] = savedMatch.ID
		savedMatches = append(savedMatches, savedMatch)
	}

	savedRules := make([]domain.AdvancementRule, 0, len(rules))
	for _, rule := range rules {
		remappedRule := remapGeneratedRuleMatchIDs(rule, matchIDs)
		savedRule, err := insertGeneratedAdvancementRule(ctx, tx, tournamentID, remappedRule)
		if err != nil {
			return nil, nil, err
		}
		savedRules = append(savedRules, savedRule)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return savedMatches, savedRules, nil
}

func (r TournamentRepository) UpdateTiebreakers(ctx context.Context, tournamentID string, tiebreakers []domain.AdvancementTiebreaker) (domain.Tournament, error) {
	if tournamentID == "" || len(tiebreakers) == 0 {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	values := make([]string, 0, len(tiebreakers))
	for _, tiebreaker := range tiebreakers {
		values = append(values, string(tiebreaker))
	}

	rows, err := r.db.Query(ctx, updateTournamentTiebreakersQuery, tournamentID, values)
	if err != nil {
		return domain.Tournament{}, err
	}

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			rows.Close()
			return domain.Tournament{}, err
		}
		rows.Close()
		return domain.Tournament{}, domain.ErrTournamentNotFound
	}
	var updatedID string
	if err := rows.Scan(&updatedID); err != nil {
		rows.Close()
		return domain.Tournament{}, err
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return domain.Tournament{}, err
	}
	rows.Close()

	return r.GetByID(ctx, updatedID)
}

func (r TournamentRepository) UpdateMatchSlotOverride(ctx context.Context, override domain.MatchSlotOverride) (domain.Tournament, error) {
	if override.TournamentID == "" || override.MatchID == "" || override.ActorUserID == "" || override.Reason == "" || (override.HomeTeamID != "" && override.HomeTeamID == override.AwayTeamID) {
		return domain.Tournament{}, domain.ErrInvalidInput
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Tournament{}, err
	}
	defer tx.Rollback(ctx)

	target, err := queryMatchSlotOverrideTarget(ctx, tx, override.TournamentID, override.MatchID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.Tournament{}, domain.ErrInvalidInput
		}
		return domain.Tournament{}, err
	}

	if err := lockMatchSlotsByStage(ctx, tx, override.TournamentID, target.StageID); err != nil {
		return domain.Tournament{}, err
	}

	if err := ensureOverrideTeamExists(ctx, tx, override.TournamentID, override.HomeTeamID); err != nil {
		return domain.Tournament{}, err
	}
	if err := ensureOverrideTeamExists(ctx, tx, override.TournamentID, override.AwayTeamID); err != nil {
		return domain.Tournament{}, err
	}

	selectedTeamIDs := selectedOverrideTeamIDs(override)
	if len(selectedTeamIDs) > 0 {
		if _, err := tx.Exec(ctx, clearDuplicateMatchSlotsQuery, override.TournamentID, override.MatchID, target.StageID, selectedTeamIDs); err != nil {
			return domain.Tournament{}, err
		}
	}

	if _, err := tx.Exec(ctx, updateMatchSlotOverrideQuery, nullableString(override.HomeTeamID), nullableString(override.AwayTeamID), override.TournamentID, override.MatchID); err != nil {
		return domain.Tournament{}, err
	}

	metadata, err := json.Marshal(map[string]any{
		"tournament_id":         override.TournamentID,
		"stage_id":              target.StageID,
		"reason":                override.Reason,
		"previous_home_team_id": target.HomeTeamID,
		"previous_away_team_id": target.AwayTeamID,
		"override_home_team_id": override.HomeTeamID,
		"override_away_team_id": override.AwayTeamID,
		"cleared_duplicate_ids": selectedTeamIDs,
	})
	if err != nil {
		return domain.Tournament{}, err
	}
	if _, err := tx.Exec(ctx, insertMatchSlotOverrideAuditQuery, override.ActorUserID, override.MatchID, string(metadata)); err != nil {
		return domain.Tournament{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Tournament{}, err
	}

	return r.GetByID(ctx, override.TournamentID)
}

func insertGeneratedMatch(ctx context.Context, tx PredictionTransaction, tournamentID string, match domain.Match) (domain.Match, error) {
	match.Status = normalizedMatchStatus(match.Status)
	rows, err := tx.Query(ctx, insertGeneratedMatchQuery,
		tournamentID,
		match.StageID,
		nullableString(match.GroupID),
		nullableInt(match.MatchNumber),
		nullableString(match.HomeTeam.ID),
		nullableString(match.AwayTeam.ID),
		nullableString(match.HomeSlot),
		nullableString(match.AwaySlot),
		nullableString(match.HomeSlotConfig.Type),
		nullableString(match.HomeSlotConfig.SourceID),
		nullableInt(match.HomeSlotConfig.Rank),
		nullableString(match.AwaySlotConfig.Type),
		nullableString(match.AwaySlotConfig.SourceID),
		nullableInt(match.AwaySlotConfig.Rank),
		nullableTime(match.StartsAt),
		nullableString(match.Venue),
		match.Status,
	)
	if err != nil {
		return domain.Match{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return domain.Match{}, err
		}
		return domain.Match{}, pgx.ErrNoRows
	}

	var savedID string
	if err := rows.Scan(&savedID); err != nil {
		return domain.Match{}, err
	}
	if err := rows.Err(); err != nil {
		return domain.Match{}, err
	}

	match.ID = savedID
	match.TournamentID = tournamentID
	return match, nil
}

func insertGeneratedAdvancementRule(ctx context.Context, tx PredictionTransaction, tournamentID string, rule domain.AdvancementRule) (domain.AdvancementRule, error) {
	rows, err := tx.Query(ctx, insertGeneratedAdvancementRuleQuery,
		tournamentID,
		nullableString(rule.FromStageID),
		nullableString(rule.ToStageID),
		rule.RuleType,
		nullableInt(rule.Rank),
		nullableInt(rule.Qualifiers),
		nullableInt(rule.SourceRank),
		nullableString(rule.SourceMatchID),
		nullableString(rule.TargetMatchID),
		nullableString(rule.TargetSlot),
		rule.Priority,
		rule.Label,
	)
	if err != nil {
		return domain.AdvancementRule{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return domain.AdvancementRule{}, err
		}
		return domain.AdvancementRule{}, pgx.ErrNoRows
	}

	var savedID string
	if err := rows.Scan(&savedID); err != nil {
		return domain.AdvancementRule{}, err
	}
	if err := rows.Err(); err != nil {
		return domain.AdvancementRule{}, err
	}

	rule.ID = savedID
	rule.TournamentID = tournamentID
	return rule, nil
}

type matchSlotOverrideTarget struct {
	StageID    string
	HomeTeamID string
	AwayTeamID string
}

func queryMatchSlotOverrideTarget(ctx context.Context, queryer Queryer, tournamentID string, matchID string) (matchSlotOverrideTarget, error) {
	rows, err := queryer.Query(ctx, matchSlotOverrideTargetQuery, tournamentID, matchID)
	if err != nil {
		return matchSlotOverrideTarget{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return matchSlotOverrideTarget{}, err
		}
		return matchSlotOverrideTarget{}, pgx.ErrNoRows
	}

	var target matchSlotOverrideTarget
	var homeTeamID sql.NullString
	var awayTeamID sql.NullString
	if err := rows.Scan(&target.StageID, &homeTeamID, &awayTeamID); err != nil {
		return matchSlotOverrideTarget{}, err
	}
	if err := rows.Err(); err != nil {
		return matchSlotOverrideTarget{}, err
	}

	target.HomeTeamID = stringValue(homeTeamID)
	target.AwayTeamID = stringValue(awayTeamID)
	return target, nil
}

func ensureOverrideTeamExists(ctx context.Context, queryer Queryer, tournamentID string, teamID string) error {
	if teamID == "" {
		return nil
	}

	rows, err := queryer.Query(ctx, matchSlotOverrideTeamExistsQuery, tournamentID, teamID)
	if err != nil {
		return err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return domain.ErrInvalidInput
	}
	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

func lockMatchSlotsByStage(ctx context.Context, queryer Queryer, tournamentID string, stageID string) error {
	rows, err := queryer.Query(ctx, lockMatchSlotsByStageQuery, tournamentID, stageID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
	}
	return rows.Err()
}

func selectedOverrideTeamIDs(override domain.MatchSlotOverride) []string {
	teamIDs := make([]string, 0, 2)
	if override.HomeTeamID != "" {
		teamIDs = append(teamIDs, override.HomeTeamID)
	}
	if override.AwayTeamID != "" {
		teamIDs = append(teamIDs, override.AwayTeamID)
	}
	return teamIDs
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

func normalizedMatchStatus(status string) string {
	normalizedStatus := strings.TrimSpace(status)
	if normalizedStatus == "" {
		return domain.MatchStatusScheduled
	}

	return normalizedStatus
}

func (r TournamentRepository) queryTournaments(ctx context.Context, slug string) ([]domain.Tournament, error) {
	query := listTournamentsQuery
	args := []any(nil)
	if slug != "" {
		query = tournamentBySlugQuery
		args = []any{slug}
	}

	return r.queryTournamentRows(ctx, query, args...)
}

func (r TournamentRepository) queryTournamentRows(ctx context.Context, query string, args ...any) ([]domain.Tournament, error) {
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
		var themeLogoURL sql.NullString
		var themeBannerURL sql.NullString
		var themeMascotURL sql.NullString
		var themePrimaryColor string
		var themeSecondaryColor string
		var themeAccentColor string
		var advancementTiebreakers []string
		var groupID sql.NullString
		var groupName sql.NullString
		var groupSortOrder sql.NullInt64
		var teamID sql.NullString
		var teamName sql.NullString
		var teamShortName sql.NullString
		var teamCountryCode sql.NullString
		var teamAliases []string
		var teamLogoURL sql.NullString
		var teamPrimaryColor sql.NullString
		var teamSecondaryColor sql.NullString
		var teamKind sql.NullString
		var positionLabel sql.NullString

		if err := resultRows.Scan(
			&tournamentID,
			&tournamentName,
			&tournamentSlug,
			&sport,
			&formatCode,
			&startsAt,
			&endsAt,
			&themeLogoURL,
			&themeBannerURL,
			&themeMascotURL,
			&themePrimaryColor,
			&themeSecondaryColor,
			&themeAccentColor,
			&advancementTiebreakers,
			&groupID,
			&groupName,
			&groupSortOrder,
			&teamID,
			&teamName,
			&teamShortName,
			&teamCountryCode,
			&teamAliases,
			&teamLogoURL,
			&teamPrimaryColor,
			&teamSecondaryColor,
			&teamKind,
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
				ThemeTemplate: domain.TournamentTheme{
					LogoURL:        stringValue(themeLogoURL),
					BannerURL:      stringValue(themeBannerURL),
					MascotURL:      stringValue(themeMascotURL),
					PrimaryColor:   themePrimaryColor,
					SecondaryColor: themeSecondaryColor,
					AccentColor:    themeAccentColor,
				},
				Tiebreakers: tiebreakerValues(advancementTiebreakers),
				Groups:      []domain.Group{},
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
				ID:             teamID.String,
				Name:           stringValue(teamName),
				ShortName:      stringValue(teamShortName),
				CountryCode:    stringValue(teamCountryCode),
				Aliases:        teamAliases,
				LogoURL:        stringValue(teamLogoURL),
				PrimaryColor:   stringValue(teamPrimaryColor),
				SecondaryColor: stringValue(teamSecondaryColor),
				Kind:           stringValue(teamKind),
			},
		)
	}

	return tournaments, nil
}

func (r TournamentRepository) queryMatches(ctx context.Context, tournamentID string) ([]domain.Match, error) {
	resultRows, err := r.db.Query(ctx, matchesByTournamentQuery, tournamentID)
	if err != nil {
		return nil, err
	}
	defer resultRows.Close()

	matches, err := scanMatches(resultRows)
	if err != nil {
		return nil, err
	}
	if err := resultRows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}

func (r TournamentRepository) queryAdvancementRules(ctx context.Context, tournamentID string) ([]domain.AdvancementRule, error) {
	resultRows, err := r.db.Query(ctx, advancementRulesByTournamentQuery, tournamentID)
	if err != nil {
		return nil, err
	}
	defer resultRows.Close()

	rules, err := scanAdvancementRules(resultRows)
	if err != nil {
		return nil, err
	}
	if err := resultRows.Err(); err != nil {
		return nil, err
	}

	return rules, nil
}

func scanMatches(resultRows Rows) ([]domain.Match, error) {
	matches := make([]domain.Match, 0)
	for resultRows.Next() {
		var matchID string
		var tournamentID string
		var stageID string
		var stageName string
		var stageType string
		var stageRoundSize sql.NullInt64
		var groupID sql.NullString
		var groupName sql.NullString
		var matchNumber sql.NullInt64
		var homeTeamID sql.NullString
		var homeTeamName sql.NullString
		var homeTeamShortName sql.NullString
		var homeTeamCountryCode sql.NullString
		var homeTeamAliases []string
		var homeTeamLogoURL sql.NullString
		var homeTeamPrimaryColor sql.NullString
		var homeTeamSecondaryColor sql.NullString
		var homeTeamKind sql.NullString
		var awayTeamID sql.NullString
		var awayTeamName sql.NullString
		var awayTeamShortName sql.NullString
		var awayTeamCountryCode sql.NullString
		var awayTeamAliases []string
		var awayTeamLogoURL sql.NullString
		var awayTeamPrimaryColor sql.NullString
		var awayTeamSecondaryColor sql.NullString
		var awayTeamKind sql.NullString
		var homeSlot sql.NullString
		var awaySlot sql.NullString
		var homeSlotType sql.NullString
		var homeSlotSourceID sql.NullString
		var homeSlotRank sql.NullInt64
		var awaySlotType sql.NullString
		var awaySlotSourceID sql.NullString
		var awaySlotRank sql.NullInt64
		var startsAt sql.NullTime
		var venue sql.NullString
		var status string

		if err := resultRows.Scan(
			&matchID,
			&tournamentID,
			&stageID,
			&stageName,
			&stageType,
			&stageRoundSize,
			&groupID,
			&groupName,
			&matchNumber,
			&homeTeamID,
			&homeTeamName,
			&homeTeamShortName,
			&homeTeamCountryCode,
			&homeTeamAliases,
			&homeTeamLogoURL,
			&homeTeamPrimaryColor,
			&homeTeamSecondaryColor,
			&homeTeamKind,
			&awayTeamID,
			&awayTeamName,
			&awayTeamShortName,
			&awayTeamCountryCode,
			&awayTeamAliases,
			&awayTeamLogoURL,
			&awayTeamPrimaryColor,
			&awayTeamSecondaryColor,
			&awayTeamKind,
			&homeSlot,
			&awaySlot,
			&homeSlotType,
			&homeSlotSourceID,
			&homeSlotRank,
			&awaySlotType,
			&awaySlotSourceID,
			&awaySlotRank,
			&startsAt,
			&venue,
			&status,
		); err != nil {
			return nil, err
		}

		matches = append(matches, domain.Match{
			ID:             matchID,
			TournamentID:   tournamentID,
			StageID:        stageID,
			StageName:      stageName,
			StageType:      stageType,
			StageRoundSize: intValue(stageRoundSize),
			GroupID:        stringValue(groupID),
			GroupName:      stringValue(groupName),
			MatchNumber:    intValue(matchNumber),
			HomeTeam:       teamValue(homeTeamID, homeTeamName, homeTeamShortName, homeTeamCountryCode, homeTeamAliases, homeTeamLogoURL, homeTeamPrimaryColor, homeTeamSecondaryColor, homeTeamKind),
			AwayTeam:       teamValue(awayTeamID, awayTeamName, awayTeamShortName, awayTeamCountryCode, awayTeamAliases, awayTeamLogoURL, awayTeamPrimaryColor, awayTeamSecondaryColor, awayTeamKind),
			HomeSlot:       stringValue(homeSlot),
			AwaySlot:       stringValue(awaySlot),
			HomeSlotConfig: slotValue(homeSlotType, homeSlotSourceID, homeSlotRank, homeSlot),
			AwaySlotConfig: slotValue(awaySlotType, awaySlotSourceID, awaySlotRank, awaySlot),
			StartsAt:       timeValue(startsAt),
			Venue:          stringValue(venue),
			Status:         status,
		})
	}

	return matches, nil
}

func slotValue(slotType sql.NullString, sourceID sql.NullString, rank sql.NullInt64, label sql.NullString) domain.MatchSlot {
	return domain.MatchSlot{
		Type:     stringValue(slotType),
		SourceID: stringValue(sourceID),
		Rank:     intValue(rank),
		Label:    stringValue(label),
	}
}

func scanAdvancementRules(resultRows Rows) ([]domain.AdvancementRule, error) {
	rules := make([]domain.AdvancementRule, 0)
	for resultRows.Next() {
		var rule domain.AdvancementRule
		var fromStageID sql.NullString
		var fromStageName sql.NullString
		var toStageID sql.NullString
		var toStageName sql.NullString
		var rank sql.NullInt64
		var qualifiers sql.NullInt64
		var sourceRank sql.NullInt64
		var sourceMatchID sql.NullString
		var sourceMatchNumber sql.NullInt64
		var targetMatchID sql.NullString
		var targetMatchNumber sql.NullInt64
		var targetSlot sql.NullString
		var priority sql.NullInt64

		if err := resultRows.Scan(
			&rule.ID,
			&rule.TournamentID,
			&fromStageID,
			&fromStageName,
			&toStageID,
			&toStageName,
			&rule.RuleType,
			&rank,
			&qualifiers,
			&sourceRank,
			&sourceMatchID,
			&sourceMatchNumber,
			&targetMatchID,
			&targetMatchNumber,
			&targetSlot,
			&priority,
			&rule.Label,
		); err != nil {
			return nil, err
		}

		rule.FromStageID = stringValue(fromStageID)
		rule.FromStageName = stringValue(fromStageName)
		rule.ToStageID = stringValue(toStageID)
		rule.ToStageName = stringValue(toStageName)
		rule.Rank = intValue(rank)
		rule.Qualifiers = intValue(qualifiers)
		rule.SourceRank = intValue(sourceRank)
		rule.SourceMatchID = stringValue(sourceMatchID)
		rule.SourceMatchNumber = intValue(sourceMatchNumber)
		rule.TargetMatchID = stringValue(targetMatchID)
		rule.TargetMatchNumber = intValue(targetMatchNumber)
		rule.TargetSlot = stringValue(targetSlot)
		rule.Priority = intValue(priority)
		rules = append(rules, rule)
	}

	return rules, nil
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

func intValue(value sql.NullInt64) int {
	if value.Valid {
		return int(value.Int64)
	}

	return 0
}

func tiebreakerValues(values []string) []domain.AdvancementTiebreaker {
	tiebreakers := make([]domain.AdvancementTiebreaker, 0, len(values))
	for _, value := range values {
		tiebreakers = append(tiebreakers, domain.AdvancementTiebreaker(value))
	}
	normalized, valid := domain.NormalizeAdvancementTiebreakers(tiebreakers)
	if !valid {
		return nil
	}
	return normalized
}

func nullableInt(value int) any {
	if value <= 0 {
		return nil
	}

	return value
}

func nullableTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}

	return value.UTC()
}

func teamValue(id, name, shortName, countryCode sql.NullString, aliases []string, logoURL, primaryColor, secondaryColor, kind sql.NullString) domain.Team {
	if !id.Valid {
		return domain.Team{}
	}

	return domain.Team{
		ID:             id.String,
		Name:           stringValue(name),
		ShortName:      stringValue(shortName),
		CountryCode:    stringValue(countryCode),
		Aliases:        aliases,
		LogoURL:        stringValue(logoURL),
		PrimaryColor:   stringValue(primaryColor),
		SecondaryColor: stringValue(secondaryColor),
		Kind:           stringValue(kind),
	}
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
    COALESCE(t.theme_logo_url, ''),
    COALESCE(t.theme_banner_url, ''),
    COALESCE(t.theme_mascot_url, ''),
    COALESCE(t.theme_primary_color, '#0F766E'),
    COALESCE(t.theme_secondary_color, '#111827'),
    COALESCE(t.theme_accent_color, '#F59E0B'),
    COALESCE(t.advancement_tiebreakers, ARRAY['points', 'goal_difference', 'goals_for']::TEXT[]),
    g.id::text,
    g.name,
    g.sort_order,
    tm.id::text,
    tm.name,
    tm.short_name,
    tm.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = tm.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(tm.logo_url, ''),
    COALESCE(tm.primary_color, ''),
    COALESCE(tm.secondary_color, ''),
    COALESCE(tm.kind, ''),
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

const tournamentByIDQuery = tournamentRowsQuery + `
WHERE t.id = $1
ORDER BY g.sort_order NULLS LAST, gt.position_label NULLS LAST
`

const updateTournamentTiebreakersQuery = `
UPDATE tournaments
SET advancement_tiebreakers = $2::TEXT[]
WHERE id = $1
RETURNING id::text
`

const matchSlotOverrideTargetQuery = `
SELECT
    stage_id::text,
    home_team_id::text,
    away_team_id::text
FROM matches
WHERE tournament_id = $1
    AND id = $2
`

const matchSlotOverrideTeamExistsQuery = `
SELECT 1
FROM teams tm
JOIN group_teams gt ON gt.team_id = tm.id
JOIN tournament_groups g ON g.id = gt.group_id
WHERE g.tournament_id = $1
    AND tm.id = $2
LIMIT 1
`

const lockMatchSlotsByStageQuery = `
SELECT id
FROM matches
WHERE tournament_id = $1
    AND stage_id = $2
ORDER BY id
FOR UPDATE
`

const clearDuplicateMatchSlotsQuery = `
UPDATE matches
SET
    home_team_id = CASE WHEN home_team_id = ANY($4::uuid[]) THEN NULL ELSE home_team_id END,
    away_team_id = CASE WHEN away_team_id = ANY($4::uuid[]) THEN NULL ELSE away_team_id END
WHERE tournament_id = $1
    AND id <> $2
    AND stage_id = $3
`

const updateMatchSlotOverrideQuery = `
UPDATE matches
SET home_team_id = $1, away_team_id = $2
WHERE tournament_id = $3
    AND id = $4
`

const insertMatchSlotOverrideAuditQuery = `
INSERT INTO audit_logs (
    actor_user_id,
    entity_type,
    entity_id,
    action,
    metadata
) VALUES (
    $1,
    'match_slot_override',
    $2,
    'updated',
    $3::jsonb
)
`

const insertGeneratedMatchQuery = `
INSERT INTO matches (
    tournament_id,
    stage_id,
    group_id,
    match_number,
    home_team_id,
    away_team_id,
    home_slot,
    away_slot,
    home_slot_type,
    home_slot_source_id,
    home_slot_rank,
    away_slot_type,
    away_slot_source_id,
    away_slot_rank,
    starts_at,
    venue,
    status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
)
RETURNING id::text
`

const insertGeneratedAdvancementRuleQuery = `
INSERT INTO advancement_rules (
    tournament_id,
    from_stage_id,
    to_stage_id,
    rule_type,
    rank,
    qualifiers,
    source_rank,
    source_match_id,
    target_match_id,
    target_slot,
    priority,
    label
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING id::text
`

const matchesByTournamentQuery = `
SELECT
    m.id::text,
    m.tournament_id::text,
    m.stage_id::text,
    s.name,
    s.stage_type,
    s.round_size,
    m.group_id::text,
    g.name,
    m.match_number,
    ht.id::text,
    ht.name,
    ht.short_name,
    ht.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = ht.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(ht.logo_url, ''),
    COALESCE(ht.primary_color, ''),
    COALESCE(ht.secondary_color, ''),
    COALESCE(ht.kind, ''),
    at.id::text,
    at.name,
    at.short_name,
    at.country_code,
    COALESCE(
        ARRAY(
            SELECT ta.alias
            FROM team_aliases ta
            WHERE ta.team_id = at.id
            ORDER BY ta.alias
        ),
        ARRAY[]::TEXT[]
    ),
    COALESCE(at.logo_url, ''),
    COALESCE(at.primary_color, ''),
    COALESCE(at.secondary_color, ''),
    COALESCE(at.kind, ''),
    m.home_slot,
    m.away_slot,
    m.home_slot_type,
    m.home_slot_source_id,
    m.home_slot_rank,
    m.away_slot_type,
    m.away_slot_source_id,
    m.away_slot_rank,
    m.starts_at,
    m.venue,
    m.status
FROM matches m
JOIN stages s ON s.id = m.stage_id
LEFT JOIN tournament_groups g ON g.id = m.group_id
LEFT JOIN teams ht ON ht.id = m.home_team_id
LEFT JOIN teams at ON at.id = m.away_team_id
WHERE m.tournament_id = $1
ORDER BY m.match_number NULLS LAST, m.starts_at NULLS LAST, m.id
`

const advancementRulesByTournamentQuery = `
SELECT
    ar.id::text,
    ar.tournament_id::text,
    ar.from_stage_id::text,
    from_stage.name,
    ar.to_stage_id::text,
    to_stage.name,
    ar.rule_type,
    ar.rank,
    ar.qualifiers,
    ar.source_rank,
    ar.source_match_id::text,
    source_match.match_number,
    ar.target_match_id::text,
    target_match.match_number,
    ar.target_slot,
    ar.priority,
    ar.label
FROM advancement_rules ar
LEFT JOIN stages from_stage ON from_stage.id = ar.from_stage_id
LEFT JOIN stages to_stage ON to_stage.id = ar.to_stage_id
LEFT JOIN matches source_match ON source_match.id = ar.source_match_id
LEFT JOIN matches target_match ON target_match.id = ar.target_match_id
WHERE ar.tournament_id = $1
ORDER BY ar.priority, ar.rule_type, ar.rank NULLS LAST, ar.id
`
