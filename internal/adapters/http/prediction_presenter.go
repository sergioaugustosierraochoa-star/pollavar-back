package httpadapter

import (
	"time"

	"pollavar-back/internal/core/domain"
)

type predictionResponse struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	UserID    string    `json:"user_id"`
	MatchID   string    `json:"match_id"`
	HasScore  bool      `json:"has_score"`
	HomeScore int       `json:"home_score"`
	AwayScore int       `json:"away_score"`
	Outcome   string    `json:"outcome"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type standingPredictionResponse struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	UserID    string    `json:"user_id"`
	GroupID   string    `json:"group_id"`
	TeamIDs   []string  `json:"team_ids"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type predictionSummaryResponse struct {
	TotalMatches     int `json:"total_matches"`
	PredictedMatches int `json:"predicted_matches"`
	MissingMatches   int `json:"missing_matches"`
	OpenMatches      int `json:"open_matches"`
	ClosedMatches    int `json:"closed_matches"`
	ScoredMatches    int `json:"scored_matches"`
}

type matchResultResponse struct {
	PoolID       string    `json:"pool_id"`
	MatchID      string    `json:"match_id"`
	HomeScore    int       `json:"home_score"`
	AwayScore    int       `json:"away_score"`
	ResultStatus string    `json:"result_status"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type matchResultSnapshotResponse struct {
	HomeScore    int    `json:"home_score"`
	AwayScore    int    `json:"away_score"`
	ResultStatus string `json:"result_status"`
}

type matchResultAuditLogResponse struct {
	ID          string                       `json:"id"`
	PoolID      string                       `json:"pool_id"`
	MatchID     string                       `json:"match_id"`
	ActorUserID string                       `json:"actor_user_id"`
	Action      string                       `json:"action"`
	Previous    *matchResultSnapshotResponse `json:"previous"`
	Current     matchResultSnapshotResponse  `json:"current"`
	CreatedAt   time.Time                    `json:"created_at"`
}

type auditLogResponse struct {
	ID          string    `json:"id"`
	ActorUserID string    `json:"actor_user_id"`
	ActorName   string    `json:"actor_name"`
	EntityType  string    `json:"entity_type"`
	EntityID    string    `json:"entity_id"`
	Action      string    `json:"action"`
	Metadata    string    `json:"metadata"`
	CreatedAt   time.Time `json:"created_at"`
}

type officialStandingResponse struct {
	PoolID       string       `json:"pool_id"`
	TournamentID string       `json:"tournament_id"`
	StageID      string       `json:"stage_id"`
	GroupID      string       `json:"group_id"`
	Team         teamResponse `json:"team"`
	Position     int          `json:"position"`
	Reason       string       `json:"reason"`
	UpdatedBy    string       `json:"updated_by"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

type officialStandingAuditLogResponse struct {
	ID           string                     `json:"id"`
	PoolID       string                     `json:"pool_id"`
	TournamentID string                     `json:"tournament_id"`
	StageID      string                     `json:"stage_id"`
	GroupID      string                     `json:"group_id"`
	ActorUserID  string                     `json:"actor_user_id"`
	Action       string                     `json:"action"`
	Previous     []officialStandingResponse `json:"previous"`
	Current      []officialStandingResponse `json:"current"`
	Reason       string                     `json:"reason"`
	CreatedAt    time.Time                  `json:"created_at"`
}

type predictionSnapshotResponse struct {
	ID          string                            `json:"id"`
	PoolID      string                            `json:"pool_id"`
	MatchID     string                            `json:"match_id"`
	GeneratedAt time.Time                         `json:"generated_at"`
	RowCount    int                               `json:"row_count"`
	Checksum    string                            `json:"checksum"`
	Entries     []predictionSnapshotEntryResponse `json:"entries"`
}

type predictionSnapshotEntryResponse struct {
	ID              string     `json:"id"`
	SnapshotID      string     `json:"snapshot_id"`
	PredictionID    string     `json:"prediction_id"`
	UserID          string     `json:"user_id"`
	ParticipantName string     `json:"participant_name"`
	HasPrediction   bool       `json:"has_prediction"`
	HomeScore       *int       `json:"home_score"`
	AwayScore       *int       `json:"away_score"`
	Outcome         string     `json:"outcome"`
	PredictedAt     *time.Time `json:"predicted_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type matchUnderdogBonusResponse struct {
	ID              string     `json:"id"`
	PoolID          string     `json:"pool_id"`
	MatchID         string     `json:"match_id"`
	Enabled         bool       `json:"enabled"`
	Outcome         string     `json:"outcome"`
	Source          string     `json:"source"`
	HomeProbability *float64   `json:"home_probability"`
	DrawProbability *float64   `json:"draw_probability"`
	AwayProbability *float64   `json:"away_probability"`
	LockedAt        *time.Time `json:"locked_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type predictionSettingsOverrideResponse struct {
	ID                     string    `json:"id"`
	PoolID                 string    `json:"pool_id"`
	ScopeType              string    `json:"scope_type"`
	StageID                string    `json:"stage_id"`
	MatchID                string    `json:"match_id"`
	PredictionMode         *string   `json:"prediction_mode"`
	MatchResultScoringMode *string   `json:"match_result_scoring_mode"`
	UnderdogBonusEnabled   *bool     `json:"underdog_bonus_enabled"`
	UnderdogBonusPoints    *int      `json:"underdog_bonus_points"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type effectiveMatchPredictionSettingsResponse struct {
	PoolID                       string `json:"pool_id"`
	MatchID                      string `json:"match_id"`
	StageID                      string `json:"stage_id"`
	PredictionMode               string `json:"prediction_mode"`
	MatchResultScoringMode       string `json:"match_result_scoring_mode"`
	UnderdogBonusEnabled         bool   `json:"underdog_bonus_enabled"`
	UnderdogBonusPoints          int    `json:"underdog_bonus_points"`
	PredictionModeSource         string `json:"prediction_mode_source"`
	MatchResultScoringModeSource string `json:"match_result_scoring_mode_source"`
	UnderdogBonusEnabledSource   string `json:"underdog_bonus_enabled_source"`
	UnderdogBonusPointsSource    string `json:"underdog_bonus_points_source"`
}

type globalPredictionDefinitionResponse struct {
	ID                    string     `json:"id"`
	PoolID                string     `json:"pool_id"`
	Code                  string     `json:"code"`
	Label                 string     `json:"label"`
	ValueType             string     `json:"value_type"`
	Enabled               bool       `json:"enabled"`
	PointsEnabled         bool       `json:"points_enabled"`
	PrizeEnabled          bool       `json:"prize_enabled"`
	PrizeType             string     `json:"prize_type"`
	PrizeFixedAmountCents int64      `json:"prize_fixed_amount_cents"`
	PrizePercentage       float64    `json:"prize_percentage"`
	PrizeSharePolicy      string     `json:"prize_share_policy"`
	Points                int        `json:"points"`
	SortOrder             int        `json:"sort_order"`
	ClosesAt              *time.Time `json:"closes_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

type globalPredictionTemplateResponse struct {
	ID             string     `json:"id"`
	Code           string     `json:"code"`
	Label          string     `json:"label"`
	ValueType      string     `json:"value_type"`
	Sport          string     `json:"sport"`
	Category       string     `json:"category"`
	ResolutionMode string     `json:"resolution_mode"`
	Enabled        bool       `json:"enabled"`
	PointsEnabled  bool       `json:"points_enabled"`
	PrizeEnabled   bool       `json:"prize_enabled"`
	Points         int        `json:"points"`
	SortOrder      int        `json:"sort_order"`
	DefaultEnabled bool       `json:"default_enabled"`
	CreatedAt      *time.Time `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

type globalPredictionResponse struct {
	ID           string    `json:"id"`
	PoolID       string    `json:"pool_id"`
	UserID       string    `json:"user_id"`
	DefinitionID string    `json:"definition_id"`
	Code         string    `json:"code"`
	ValueType    string    `json:"value_type"`
	ValueText    string    `json:"value_text"`
	ValueNumber  *int      `json:"value_number"`
	RangeMin     *int      `json:"range_min"`
	RangeMax     *int      `json:"range_max"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type globalPredictionResultResponse struct {
	ID           string    `json:"id"`
	PoolID       string    `json:"pool_id"`
	DefinitionID string    `json:"definition_id"`
	Code         string    `json:"code"`
	ValueType    string    `json:"value_type"`
	ValueText    string    `json:"value_text"`
	ValueNumber  *int      `json:"value_number"`
	RangeMin     *int      `json:"range_min"`
	RangeMax     *int      `json:"range_max"`
	RecordedBy   string    `json:"recorded_by"`
	RecordedAt   time.Time `json:"recorded_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type globalPredictionAnswerSummaryResponse struct {
	PoolID                string                                `json:"pool_id"`
	DefinitionID          string                                `json:"definition_id"`
	Code                  string                                `json:"code"`
	Label                 string                                `json:"label"`
	ValueType             string                                `json:"value_type"`
	ResultRecorded        bool                                  `json:"result_recorded"`
	ResultValueText       string                                `json:"result_value_text"`
	ResultNormalizedValue string                                `json:"result_normalized_value"`
	Answers               []globalPredictionAnswerGroupResponse `json:"answers"`
}

type globalPredictionAnswerGroupResponse struct {
	ValueText             string    `json:"value_text"`
	NormalizedValue       string    `json:"normalized_value"`
	PredictionCount       int       `json:"prediction_count"`
	Approved              bool      `json:"approved"`
	AliasID               string    `json:"alias_id"`
	TargetValueText       string    `json:"target_value_text"`
	TargetNormalizedValue string    `json:"target_normalized_value"`
	UpdatedBy             string    `json:"updated_by"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type globalPredictionPrizePreviewResponse struct {
	PoolID              string                          `json:"pool_id"`
	Currency            string                          `json:"currency"`
	ConfirmedTotalCents int64                           `json:"confirmed_total_cents"`
	PrizePoolPercentage float64                         `json:"prize_pool_percentage"`
	PrizePoolTotalCents int64                           `json:"prize_pool_total_cents"`
	AdminFeeCents       int64                           `json:"admin_fee_cents"`
	Prizes              []globalPredictionPrizeResponse `json:"prizes"`
}

type globalPredictionPrizeResponse struct {
	DefinitionID          string                                `json:"definition_id"`
	Code                  string                                `json:"code"`
	Label                 string                                `json:"label"`
	PrizeType             string                                `json:"prize_type"`
	PrizeFixedAmountCents int64                                 `json:"prize_fixed_amount_cents"`
	PrizePercentage       float64                               `json:"prize_percentage"`
	PrizeSharePolicy      string                                `json:"prize_share_policy"`
	EstimatedTotalCents   int64                                 `json:"estimated_total_cents"`
	ResultRecorded        bool                                  `json:"result_recorded"`
	WinnerCount           int                                   `json:"winner_count"`
	Winners               []globalPredictionPrizeWinnerResponse `json:"winners"`
}

type globalPredictionPrizeWinnerResponse struct {
	UserID               string `json:"user_id"`
	UserName             string `json:"user_name"`
	Username             string `json:"username"`
	PredictionID         string `json:"prediction_id"`
	EstimatedAmountCents int64  `json:"estimated_amount_cents"`
}

type predictionMatchStatusResponse struct {
	MatchID           string               `json:"match_id"`
	PredictionID      string               `json:"prediction_id"`
	Status            string               `json:"status"`
	HasPrediction     bool                 `json:"has_prediction"`
	Closed            bool                 `json:"closed"`
	HasOfficialResult bool                 `json:"has_official_result"`
	Scored            bool                 `json:"scored"`
	Points            int                  `json:"points"`
	OfficialResult    *matchResultResponse `json:"official_result,omitempty"`
	ResolvedHomeTeam  *teamResponse        `json:"resolved_home_team,omitempty"`
	ResolvedAwayTeam  *teamResponse        `json:"resolved_away_team,omitempty"`
}

type rankingEntryResponse struct {
	Position      int                     `json:"position"`
	UserID        string                  `json:"user_id"`
	UserName      string                  `json:"user_name"`
	Username      string                  `json:"username"`
	Points        int                     `json:"points"`
	EventCount    int                     `json:"event_count"`
	RuleCounts    map[string]int          `json:"rule_counts"`
	PaymentStatus string                  `json:"payment_status"`
	PrizeEligible bool                    `json:"prize_eligible"`
	Participant   poolParticipantResponse `json:"participant"`
}

type pointEventDetailResponse struct {
	PoolID               string    `json:"pool_id"`
	UserID               string    `json:"user_id"`
	PredictionID         string    `json:"prediction_id"`
	StandingPredictionID string    `json:"standing_prediction_id"`
	GlobalPredictionID   string    `json:"global_prediction_id"`
	MatchID              string    `json:"match_id"`
	MatchNumber          int       `json:"match_number"`
	RuleCode             string    `json:"rule_code"`
	Points               int       `json:"points"`
	Explanation          string    `json:"explanation"`
	CreatedAt            time.Time `json:"created_at"`
}

type closedPredictionResponse struct {
	ID            string    `json:"id"`
	PoolID        string    `json:"pool_id"`
	UserID        string    `json:"user_id"`
	MatchID       string    `json:"match_id"`
	MatchNumber   int       `json:"match_number"`
	StageName     string    `json:"stage_name"`
	GroupName     string    `json:"group_name"`
	HomeTeamName  string    `json:"home_team_name"`
	AwayTeamName  string    `json:"away_team_name"`
	StartsAt      time.Time `json:"starts_at"`
	ClosesAt      time.Time `json:"closes_at"`
	HasScore      bool      `json:"has_score"`
	HomeScore     int       `json:"home_score"`
	AwayScore     int       `json:"away_score"`
	Outcome       string    `json:"outcome"`
	PredictedAt   time.Time `json:"predicted_at"`
	LastUpdatedAt time.Time `json:"last_updated_at"`
}

func mapPredictions(predictions []domain.Prediction) []predictionResponse {
	responses := make([]predictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapPrediction(prediction))
	}

	return responses
}

func mapStandingPredictions(predictions []domain.StandingPrediction) []standingPredictionResponse {
	responses := make([]standingPredictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapStandingPrediction(prediction))
	}

	return responses
}

func mapPredictionMatchStatuses(statuses []domain.PredictionMatchStatus) []predictionMatchStatusResponse {
	responses := make([]predictionMatchStatusResponse, 0, len(statuses))
	for _, status := range statuses {
		responses = append(responses, mapPredictionMatchStatus(status))
	}

	return responses
}

func mapMatchUnderdogBonuses(bonuses []domain.MatchUnderdogBonus) []matchUnderdogBonusResponse {
	responses := make([]matchUnderdogBonusResponse, 0, len(bonuses))
	for _, bonus := range bonuses {
		responses = append(responses, mapMatchUnderdogBonus(bonus))
	}

	return responses
}

func mapPredictionSettingsOverrides(overrides []domain.PredictionSettingsOverride) []predictionSettingsOverrideResponse {
	responses := make([]predictionSettingsOverrideResponse, 0, len(overrides))
	for _, override := range overrides {
		responses = append(responses, mapPredictionSettingsOverride(override))
	}

	return responses
}

func mapEffectiveMatchPredictionSettingsList(settings []domain.EffectiveMatchPredictionSettings) []effectiveMatchPredictionSettingsResponse {
	responses := make([]effectiveMatchPredictionSettingsResponse, 0, len(settings))
	for _, setting := range settings {
		responses = append(responses, mapEffectiveMatchPredictionSettings(setting))
	}

	return responses
}

func mapGlobalPredictionDefinitions(definitions []domain.GlobalPredictionDefinition) []globalPredictionDefinitionResponse {
	responses := make([]globalPredictionDefinitionResponse, 0, len(definitions))
	for _, definition := range definitions {
		responses = append(responses, mapGlobalPredictionDefinition(definition))
	}

	return responses
}

func mapGlobalPredictionTemplates(templates []domain.GlobalPredictionTemplate) []globalPredictionTemplateResponse {
	responses := make([]globalPredictionTemplateResponse, 0, len(templates))
	for _, template := range templates {
		responses = append(responses, mapGlobalPredictionTemplate(template))
	}

	return responses
}

func mapGlobalPredictions(predictions []domain.GlobalPrediction) []globalPredictionResponse {
	responses := make([]globalPredictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapGlobalPrediction(prediction))
	}

	return responses
}

func mapGlobalPredictionResults(results []domain.GlobalPredictionResult) []globalPredictionResultResponse {
	responses := make([]globalPredictionResultResponse, 0, len(results))
	for _, result := range results {
		responses = append(responses, mapGlobalPredictionResult(result))
	}

	return responses
}

func mapGlobalPredictionAnswerSummary(summary domain.GlobalPredictionAnswerSummary) globalPredictionAnswerSummaryResponse {
	answers := make([]globalPredictionAnswerGroupResponse, 0, len(summary.Answers))
	for _, answer := range summary.Answers {
		answers = append(answers, globalPredictionAnswerGroupResponse{
			ValueText:             answer.ValueText,
			NormalizedValue:       answer.NormalizedValue,
			PredictionCount:       answer.PredictionCount,
			Approved:              answer.Approved,
			AliasID:               answer.AliasID,
			TargetValueText:       answer.TargetValueText,
			TargetNormalizedValue: answer.TargetNormalizedValue,
			UpdatedBy:             answer.UpdatedBy,
			UpdatedAt:             answer.UpdatedAt,
		})
	}

	return globalPredictionAnswerSummaryResponse{
		PoolID:                summary.PoolID,
		DefinitionID:          summary.DefinitionID,
		Code:                  summary.Code,
		Label:                 summary.Label,
		ValueType:             string(summary.ValueType),
		ResultRecorded:        summary.ResultRecorded,
		ResultValueText:       summary.ResultValueText,
		ResultNormalizedValue: summary.ResultNormalizedValue,
		Answers:               answers,
	}
}

func mapRankingEntries(entries []domain.RankingEntry) []rankingEntryResponse {
	responses := make([]rankingEntryResponse, 0, len(entries))
	for _, entry := range entries {
		responses = append(responses, mapRankingEntry(entry))
	}

	return responses
}

func mapPointEventDetails(details []domain.PointEventDetail) []pointEventDetailResponse {
	responses := make([]pointEventDetailResponse, 0, len(details))
	for _, detail := range details {
		responses = append(responses, mapPointEventDetail(detail))
	}

	return responses
}

func mapClosedPredictions(predictions []domain.ClosedPrediction) []closedPredictionResponse {
	responses := make([]closedPredictionResponse, 0, len(predictions))
	for _, prediction := range predictions {
		responses = append(responses, mapClosedPrediction(prediction))
	}
	return responses
}

func mapMatchResultAuditLogs(logs []domain.MatchResultAuditLog) []matchResultAuditLogResponse {
	responses := make([]matchResultAuditLogResponse, 0, len(logs))
	for _, log := range logs {
		responses = append(responses, mapMatchResultAuditLog(log))
	}

	return responses
}

func mapAuditLogs(logs []domain.AuditLog) []auditLogResponse {
	responses := make([]auditLogResponse, 0, len(logs))
	for _, log := range logs {
		responses = append(responses, mapAuditLog(log))
	}
	return responses
}

func mapAuditLog(log domain.AuditLog) auditLogResponse {
	return auditLogResponse{
		ID:          log.ID,
		ActorUserID: log.ActorUserID,
		ActorName:   log.ActorName,
		EntityType:  log.EntityType,
		EntityID:    log.EntityID,
		Action:      log.Action,
		Metadata:    log.Metadata,
		CreatedAt:   log.CreatedAt,
	}
}

func mapPredictionSnapshot(snapshot domain.PredictionSnapshot) predictionSnapshotResponse {
	entries := make([]predictionSnapshotEntryResponse, 0, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		entries = append(entries, mapPredictionSnapshotEntry(entry))
	}

	return predictionSnapshotResponse{
		ID:          snapshot.ID,
		PoolID:      snapshot.PoolID,
		MatchID:     snapshot.MatchID,
		GeneratedAt: snapshot.GeneratedAt,
		RowCount:    snapshot.RowCount,
		Checksum:    snapshot.Checksum,
		Entries:     entries,
	}
}

func mapPredictionSnapshotEntry(entry domain.PredictionSnapshotEntry) predictionSnapshotEntryResponse {
	return predictionSnapshotEntryResponse{
		ID:              entry.ID,
		SnapshotID:      entry.SnapshotID,
		PredictionID:    entry.PredictionID,
		UserID:          entry.UserID,
		ParticipantName: entry.ParticipantName,
		HasPrediction:   entry.HasPrediction,
		HomeScore:       entry.HomeScore,
		AwayScore:       entry.AwayScore,
		Outcome:         string(entry.Outcome),
		PredictedAt:     entry.PredictedAt,
		UpdatedAt:       entry.UpdatedAt,
	}
}

func mapMatchUnderdogBonus(bonus domain.MatchUnderdogBonus) matchUnderdogBonusResponse {
	return matchUnderdogBonusResponse{
		ID:              bonus.ID,
		PoolID:          bonus.PoolID,
		MatchID:         bonus.MatchID,
		Enabled:         bonus.Enabled,
		Outcome:         string(bonus.Outcome),
		Source:          bonus.Source,
		HomeProbability: bonus.HomeProbability,
		DrawProbability: bonus.DrawProbability,
		AwayProbability: bonus.AwayProbability,
		LockedAt:        bonus.LockedAt,
		CreatedAt:       bonus.CreatedAt,
		UpdatedAt:       bonus.UpdatedAt,
	}
}

func mapPredictionSettingsOverride(override domain.PredictionSettingsOverride) predictionSettingsOverrideResponse {
	return predictionSettingsOverrideResponse{
		ID:                     override.ID,
		PoolID:                 override.PoolID,
		ScopeType:              string(override.ScopeType),
		StageID:                override.StageID,
		MatchID:                override.MatchID,
		PredictionMode:         predictionModeResponsePointer(override.PredictionMode),
		MatchResultScoringMode: matchResultScoringModeResponsePointer(override.MatchResultScoringMode),
		UnderdogBonusEnabled:   override.UnderdogBonusEnabled,
		UnderdogBonusPoints:    override.UnderdogBonusPoints,
		CreatedAt:              override.CreatedAt,
		UpdatedAt:              override.UpdatedAt,
	}
}

func mapEffectiveMatchPredictionSettings(settings domain.EffectiveMatchPredictionSettings) effectiveMatchPredictionSettingsResponse {
	return effectiveMatchPredictionSettingsResponse{
		PoolID:                       settings.PoolID,
		MatchID:                      settings.MatchID,
		StageID:                      settings.StageID,
		PredictionMode:               string(settings.PredictionMode),
		MatchResultScoringMode:       string(settings.MatchResultScoringMode),
		UnderdogBonusEnabled:         settings.UnderdogBonusEnabled,
		UnderdogBonusPoints:          settings.UnderdogBonusPoints,
		PredictionModeSource:         settings.PredictionModeSource,
		MatchResultScoringModeSource: settings.MatchResultScoringModeSource,
		UnderdogBonusEnabledSource:   settings.UnderdogBonusEnabledSource,
		UnderdogBonusPointsSource:    settings.UnderdogBonusPointsSource,
	}
}

func predictionModeResponsePointer(value *domain.PredictionMode) *string {
	if value == nil {
		return nil
	}
	responseValue := string(*value)
	return &responseValue
}

func matchResultScoringModeResponsePointer(value *domain.MatchResultScoringMode) *string {
	if value == nil {
		return nil
	}
	responseValue := string(*value)
	return &responseValue
}

func mapPrediction(prediction domain.Prediction) predictionResponse {
	return predictionResponse{
		ID:        prediction.ID,
		PoolID:    prediction.PoolID,
		UserID:    prediction.UserID,
		MatchID:   prediction.MatchID,
		HasScore:  prediction.HasScore,
		HomeScore: prediction.HomeScore,
		AwayScore: prediction.AwayScore,
		Outcome:   string(prediction.Outcome),
		CreatedAt: prediction.CreatedAt,
		UpdatedAt: prediction.UpdatedAt,
	}
}

func mapRankingEntry(entry domain.RankingEntry) rankingEntryResponse {
	participant := mapPoolParticipant(entry.Participant)
	return rankingEntryResponse{
		Position:      entry.Position,
		UserID:        participant.UserID,
		UserName:      participant.UserName,
		Username:      participant.Username,
		Points:        entry.Points,
		EventCount:    entry.EventCount,
		RuleCounts:    entry.RuleCounts,
		PaymentStatus: participant.PaymentStatus,
		PrizeEligible: participant.PrizeEligible,
		Participant:   participant,
	}
}

func mapPointEventDetail(detail domain.PointEventDetail) pointEventDetailResponse {
	return pointEventDetailResponse{
		PoolID:               detail.PoolID,
		UserID:               detail.UserID,
		PredictionID:         detail.PredictionID,
		StandingPredictionID: detail.StandingPredictionID,
		GlobalPredictionID:   detail.GlobalPredictionID,
		MatchID:              detail.MatchID,
		MatchNumber:          detail.MatchNumber,
		RuleCode:             detail.RuleCode,
		Points:               detail.Points,
		Explanation:          detail.Explanation,
		CreatedAt:            detail.CreatedAt,
	}
}

func mapGlobalPredictionTemplate(template domain.GlobalPredictionTemplate) globalPredictionTemplateResponse {
	return globalPredictionTemplateResponse{
		ID:             template.ID,
		Code:           template.Code,
		Label:          template.Label,
		ValueType:      string(template.ValueType),
		Sport:          template.Sport,
		Category:       template.Category,
		ResolutionMode: template.ResolutionMode,
		Enabled:        template.Enabled,
		PointsEnabled:  template.PointsEnabled,
		PrizeEnabled:   template.PrizeEnabled,
		Points:         template.Points,
		SortOrder:      template.SortOrder,
		DefaultEnabled: template.DefaultEnabled,
		CreatedAt:      nullableTime(template.CreatedAt),
		UpdatedAt:      nullableTime(template.UpdatedAt),
	}
}

func nullableTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}

func mapGlobalPredictionDefinition(definition domain.GlobalPredictionDefinition) globalPredictionDefinitionResponse {
	return globalPredictionDefinitionResponse{
		ID:                    definition.ID,
		PoolID:                definition.PoolID,
		Code:                  definition.Code,
		Label:                 definition.Label,
		ValueType:             string(definition.ValueType),
		Enabled:               definition.Enabled,
		PointsEnabled:         definition.PointsEnabled,
		PrizeEnabled:          definition.PrizeEnabled,
		PrizeType:             definition.PrizeType,
		PrizeFixedAmountCents: definition.PrizeFixedAmountCents,
		PrizePercentage:       definition.PrizePercentage,
		PrizeSharePolicy:      definition.PrizeSharePolicy,
		Points:                definition.Points,
		SortOrder:             definition.SortOrder,
		ClosesAt:              definition.ClosesAt,
		CreatedAt:             definition.CreatedAt,
		UpdatedAt:             definition.UpdatedAt,
	}
}

func mapGlobalPrediction(prediction domain.GlobalPrediction) globalPredictionResponse {
	return globalPredictionResponse{
		ID:           prediction.ID,
		PoolID:       prediction.PoolID,
		UserID:       prediction.UserID,
		DefinitionID: prediction.DefinitionID,
		Code:         prediction.Code,
		ValueType:    string(prediction.ValueType),
		ValueText:    prediction.ValueText,
		ValueNumber:  prediction.ValueNumber,
		RangeMin:     prediction.RangeMin,
		RangeMax:     prediction.RangeMax,
		CreatedAt:    prediction.CreatedAt,
		UpdatedAt:    prediction.UpdatedAt,
	}
}

func mapGlobalPredictionResult(result domain.GlobalPredictionResult) globalPredictionResultResponse {
	return globalPredictionResultResponse{
		ID:           result.ID,
		PoolID:       result.PoolID,
		DefinitionID: result.DefinitionID,
		Code:         result.Code,
		ValueType:    string(result.ValueType),
		ValueText:    result.ValueText,
		ValueNumber:  result.ValueNumber,
		RangeMin:     result.RangeMin,
		RangeMax:     result.RangeMax,
		RecordedBy:   result.RecordedBy,
		RecordedAt:   result.RecordedAt,
		CreatedAt:    result.CreatedAt,
		UpdatedAt:    result.UpdatedAt,
	}
}

func mapGlobalPredictionPrizePreview(preview domain.GlobalPredictionPrizePreview) globalPredictionPrizePreviewResponse {
	prizes := make([]globalPredictionPrizeResponse, 0, len(preview.Prizes))
	for _, prize := range preview.Prizes {
		winners := make([]globalPredictionPrizeWinnerResponse, 0, len(prize.Winners))
		for _, winner := range prize.Winners {
			winners = append(winners, globalPredictionPrizeWinnerResponse{
				UserID:               winner.UserID,
				UserName:             winner.UserName,
				Username:             winner.Username,
				PredictionID:         winner.PredictionID,
				EstimatedAmountCents: winner.EstimatedAmountCents,
			})
		}
		prizes = append(prizes, globalPredictionPrizeResponse{
			DefinitionID:          prize.DefinitionID,
			Code:                  prize.Code,
			Label:                 prize.Label,
			PrizeType:             prize.PrizeType,
			PrizeFixedAmountCents: prize.PrizeFixedAmountCents,
			PrizePercentage:       prize.PrizePercentage,
			PrizeSharePolicy:      prize.PrizeSharePolicy,
			EstimatedTotalCents:   prize.EstimatedTotalCents,
			ResultRecorded:        prize.ResultRecorded,
			WinnerCount:           len(prize.Winners),
			Winners:               winners,
		})
	}

	return globalPredictionPrizePreviewResponse{
		PoolID:              preview.PoolID,
		Currency:            preview.Currency,
		ConfirmedTotalCents: preview.ConfirmedTotalCents,
		PrizePoolPercentage: preview.PrizePoolPercentage,
		PrizePoolTotalCents: preview.PrizePoolTotalCents,
		AdminFeeCents:       preview.AdminFeeCents,
		Prizes:              prizes,
	}
}

func mapPredictionMatchStatus(status domain.PredictionMatchStatus) predictionMatchStatusResponse {
	return predictionMatchStatusResponse{
		MatchID:           status.MatchID,
		PredictionID:      status.PredictionID,
		Status:            string(status.Status),
		HasPrediction:     status.HasPrediction,
		Closed:            status.Closed,
		HasOfficialResult: status.HasOfficialResult,
		Scored:            status.Scored,
		Points:            status.Points,
		OfficialResult:    mapMatchResultPointer(status.OfficialResult),
		ResolvedHomeTeam:  mapOptionalTeam(status.ResolvedHomeTeam),
		ResolvedAwayTeam:  mapOptionalTeam(status.ResolvedAwayTeam),
	}
}

func mapMatchResultPointer(result *domain.MatchResult) *matchResultResponse {
	if result == nil {
		return nil
	}

	response := mapMatchResult(*result)
	return &response
}

func mapMatchResult(result domain.MatchResult) matchResultResponse {
	return matchResultResponse{
		PoolID:       result.PoolID,
		MatchID:      result.MatchID,
		HomeScore:    result.HomeScore,
		AwayScore:    result.AwayScore,
		ResultStatus: result.ResultStatus,
		RecordedAt:   result.RecordedAt,
	}
}

func mapClosedPrediction(closed domain.ClosedPrediction) closedPredictionResponse {
	return closedPredictionResponse{
		ID:            closed.Prediction.ID,
		PoolID:        closed.Prediction.PoolID,
		UserID:        closed.Prediction.UserID,
		MatchID:       closed.Prediction.MatchID,
		MatchNumber:   closed.Match.MatchNumber,
		StageName:     closed.Match.StageName,
		GroupName:     closed.Match.GroupName,
		HomeTeamName:  closed.Match.HomeTeam.Name,
		AwayTeamName:  closed.Match.AwayTeam.Name,
		StartsAt:      closed.Match.StartsAt,
		ClosesAt:      closed.ClosesAt,
		HasScore:      closed.Prediction.HasScore,
		HomeScore:     closed.Prediction.HomeScore,
		AwayScore:     closed.Prediction.AwayScore,
		Outcome:       string(closed.Prediction.Outcome),
		PredictedAt:   closed.Prediction.CreatedAt,
		LastUpdatedAt: closed.Prediction.UpdatedAt,
	}
}

func mapMatchResultAuditLog(log domain.MatchResultAuditLog) matchResultAuditLogResponse {
	return matchResultAuditLogResponse{
		ID:          log.ID,
		PoolID:      log.PoolID,
		MatchID:     log.MatchID,
		ActorUserID: log.ActorUserID,
		Action:      string(log.Action),
		Previous:    mapMatchResultSnapshotPointer(log.Previous),
		Current:     mapMatchResultSnapshot(log.Current),
		CreatedAt:   log.CreatedAt,
	}
}

func mapMatchResultSnapshotPointer(snapshot *domain.MatchResultSnapshot) *matchResultSnapshotResponse {
	if snapshot == nil {
		return nil
	}

	response := mapMatchResultSnapshot(*snapshot)
	return &response
}

func mapMatchResultSnapshot(snapshot domain.MatchResultSnapshot) matchResultSnapshotResponse {
	return matchResultSnapshotResponse{
		HomeScore:    snapshot.HomeScore,
		AwayScore:    snapshot.AwayScore,
		ResultStatus: snapshot.ResultStatus,
	}
}

func mapOfficialStandings(standings []domain.OfficialStanding) []officialStandingResponse {
	responses := make([]officialStandingResponse, 0, len(standings))
	for _, standing := range standings {
		responses = append(responses, mapOfficialStanding(standing))
	}
	return responses
}

func mapOfficialStanding(standing domain.OfficialStanding) officialStandingResponse {
	return officialStandingResponse{
		PoolID:       standing.PoolID,
		TournamentID: standing.TournamentID,
		StageID:      standing.StageID,
		GroupID:      standing.GroupID,
		Team:         mapTeam(standing.Team),
		Position:     standing.Position,
		Reason:       standing.Reason,
		UpdatedBy:    standing.UpdatedBy,
		UpdatedAt:    standing.UpdatedAt,
	}
}

func mapOfficialStandingAuditLogs(logs []domain.OfficialStandingAuditLog) []officialStandingAuditLogResponse {
	responses := make([]officialStandingAuditLogResponse, 0, len(logs))
	for _, log := range logs {
		responses = append(responses, officialStandingAuditLogResponse{
			ID:           log.ID,
			PoolID:       log.PoolID,
			TournamentID: log.TournamentID,
			StageID:      log.StageID,
			GroupID:      log.GroupID,
			ActorUserID:  log.ActorUserID,
			Action:       string(log.Action),
			Previous:     mapOfficialStandings(log.Previous),
			Current:      mapOfficialStandings(log.Current),
			Reason:       log.Reason,
			CreatedAt:    log.CreatedAt,
		})
	}
	return responses
}

func mapStandingPrediction(prediction domain.StandingPrediction) standingPredictionResponse {
	return standingPredictionResponse{
		ID:        prediction.ID,
		PoolID:    prediction.PoolID,
		UserID:    prediction.UserID,
		GroupID:   prediction.GroupID,
		TeamIDs:   prediction.TeamIDs,
		CreatedAt: prediction.CreatedAt,
		UpdatedAt: prediction.UpdatedAt,
	}
}

func mapPredictionSummary(summary domain.PredictionSummary) predictionSummaryResponse {
	return predictionSummaryResponse{
		TotalMatches:     summary.TotalMatches,
		PredictedMatches: summary.PredictedMatches,
		MissingMatches:   summary.MissingMatches,
		OpenMatches:      summary.OpenMatches,
		ClosedMatches:    summary.ClosedMatches,
		ScoredMatches:    summary.ScoredMatches,
	}
}
