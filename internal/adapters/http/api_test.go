package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
	"pollavar-back/internal/platform/config"
)

type authUseCaseStub struct {
	register       func(context.Context, ports.RegisterUserInput) (ports.AuthResult, error)
	login          func(context.Context, ports.LoginInput) (ports.AuthResult, error)
	profile        func(context.Context, string) (domain.User, error)
	updateProfile  func(context.Context, ports.UpdateProfileInput) (domain.User, error)
	changePassword func(context.Context, ports.ChangePasswordInput) error
	requestReset   func(context.Context, ports.RequestPasswordResetInput) error
	resetPassword  func(context.Context, ports.ResetPasswordInput) error
}

func (s authUseCaseStub) Register(ctx context.Context, input ports.RegisterUserInput) (ports.AuthResult, error) {
	if s.register == nil {
		return ports.AuthResult{}, errors.New("unexpected register")
	}
	return s.register(ctx, input)
}

func (s authUseCaseStub) Login(ctx context.Context, input ports.LoginInput) (ports.AuthResult, error) {
	if s.login == nil {
		return ports.AuthResult{}, errors.New("unexpected login")
	}
	return s.login(ctx, input)
}

func (s authUseCaseStub) Profile(ctx context.Context, token string) (domain.User, error) {
	if s.profile == nil {
		return domain.User{}, errors.New("unexpected profile")
	}
	return s.profile(ctx, token)
}

func (s authUseCaseStub) UpdateProfile(ctx context.Context, input ports.UpdateProfileInput) (domain.User, error) {
	if s.updateProfile == nil {
		return domain.User{}, errors.New("unexpected update profile")
	}
	return s.updateProfile(ctx, input)
}

func (s authUseCaseStub) ChangePassword(ctx context.Context, input ports.ChangePasswordInput) error {
	if s.changePassword == nil {
		return errors.New("unexpected change password")
	}
	return s.changePassword(ctx, input)
}

func (s authUseCaseStub) RequestPasswordReset(ctx context.Context, input ports.RequestPasswordResetInput) error {
	if s.requestReset == nil {
		return errors.New("unexpected request password reset")
	}
	return s.requestReset(ctx, input)
}

func (s authUseCaseStub) ResetPassword(ctx context.Context, input ports.ResetPasswordInput) error {
	if s.resetPassword == nil {
		return errors.New("unexpected reset password")
	}
	return s.resetPassword(ctx, input)
}

type tournamentUseCaseStub struct {
	list            func(context.Context) ([]domain.Tournament, error)
	get             func(context.Context, string) (domain.Tournament, error)
	generateBracket func(context.Context, ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error)
	updateTie       func(context.Context, ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error)
	updateSlots     func(context.Context, ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error)
}

func (s tournamentUseCaseStub) ListTournaments(ctx context.Context) ([]domain.Tournament, error) {
	if s.list == nil {
		return nil, errors.New("unexpected list")
	}
	return s.list(ctx)
}

func (s tournamentUseCaseStub) GetTournament(ctx context.Context, slug string) (domain.Tournament, error) {
	if s.get == nil {
		return domain.Tournament{}, errors.New("unexpected get")
	}
	return s.get(ctx, slug)
}

func (s tournamentUseCaseStub) GenerateKnockoutBracket(ctx context.Context, input ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
	if s.generateBracket == nil {
		return ports.GeneratedBracket{}, errors.New("unexpected generate bracket")
	}
	return s.generateBracket(ctx, input)
}

func (s tournamentUseCaseStub) UpdateTournamentTiebreakers(ctx context.Context, input ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
	if s.updateTie == nil {
		return domain.Tournament{}, errors.New("unexpected update tiebreakers")
	}
	return s.updateTie(ctx, input)
}

func (s tournamentUseCaseStub) UpdateMatchSlotOverride(ctx context.Context, input ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error) {
	if s.updateSlots == nil {
		return domain.Tournament{}, errors.New("unexpected update match slot override")
	}
	return s.updateSlots(ctx, input)
}

type poolUseCaseStub struct {
	create            func(context.Context, ports.CreatePoolInput) (domain.Pool, error)
	list              func(context.Context, string) ([]domain.Pool, error)
	get               func(context.Context, string, string) (domain.Pool, error)
	join              func(context.Context, ports.JoinPoolInput) (ports.JoinPoolResult, error)
	listJoinRequests  func(context.Context, string, string) ([]domain.PoolJoinRequest, error)
	approveJoin       func(context.Context, ports.ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error)
	rejectJoin        func(context.Context, ports.ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error)
	listScoring       func(context.Context, string, string) ([]domain.ScoringRule, error)
	updateScoring     func(context.Context, ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error)
	updateSettings    func(context.Context, ports.UpdatePredictionSettingsInput) (domain.Pool, error)
	updateTiePolicy   func(context.Context, ports.UpdateRankingTiePolicyInput) (domain.Pool, error)
	listTiebreakers   func(context.Context, string, string) ([]domain.RankingTiebreaker, error)
	updateTiebreakers func(context.Context, ports.UpdateRankingTiebreakersInput) ([]domain.RankingTiebreaker, error)
	listManualTies    func(context.Context, string, string) ([]domain.RankingManualTiebreaker, error)
	updateManualTies  func(context.Context, ports.UpdateRankingManualTiebreakersInput) ([]domain.RankingManualTiebreaker, error)
	listManualAudits  func(context.Context, string, string) ([]domain.RankingManualTiebreakerAuditLog, error)
	updateTheme       func(context.Context, ports.UpdatePoolThemeInput) (domain.Pool, error)
	listPrizes        func(context.Context, string, string) ([]domain.PrizeRule, error)
	updatePrizes      func(context.Context, ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error)
	prizePreview      func(context.Context, string, string) (domain.PrizePreview, error)
	listPayments      func(context.Context, string, string) (domain.PaymentCollection, error)
	upsertPayment     func(context.Context, ports.UpsertPoolPaymentInput) (domain.Payment, error)
}

func (s poolUseCaseStub) CreatePool(ctx context.Context, input ports.CreatePoolInput) (domain.Pool, error) {
	if s.create == nil {
		return domain.Pool{}, errors.New("unexpected create pool")
	}
	return s.create(ctx, input)
}

func (s poolUseCaseStub) ListUserPools(ctx context.Context, userID string) ([]domain.Pool, error) {
	if s.list == nil {
		return nil, errors.New("unexpected list pools")
	}
	return s.list(ctx, userID)
}

func (s poolUseCaseStub) GetUserPool(ctx context.Context, id string, userID string) (domain.Pool, error) {
	if s.get == nil {
		return domain.Pool{}, errors.New("unexpected get pool")
	}
	return s.get(ctx, id, userID)
}

func (s poolUseCaseStub) JoinPool(ctx context.Context, input ports.JoinPoolInput) (ports.JoinPoolResult, error) {
	if s.join == nil {
		return ports.JoinPoolResult{}, errors.New("unexpected join pool")
	}
	return s.join(ctx, input)
}

func (s poolUseCaseStub) ListPoolJoinRequests(ctx context.Context, poolID string, userID string) ([]domain.PoolJoinRequest, error) {
	if s.listJoinRequests == nil {
		return nil, errors.New("unexpected list join requests")
	}
	return s.listJoinRequests(ctx, poolID, userID)
}

func (s poolUseCaseStub) ApprovePoolJoinRequest(ctx context.Context, input ports.ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error) {
	if s.approveJoin == nil {
		return domain.PoolJoinRequest{}, errors.New("unexpected approve join request")
	}
	return s.approveJoin(ctx, input)
}

func (s poolUseCaseStub) RejectPoolJoinRequest(ctx context.Context, input ports.ReviewPoolJoinRequestInput) (domain.PoolJoinRequest, error) {
	if s.rejectJoin == nil {
		return domain.PoolJoinRequest{}, errors.New("unexpected reject join request")
	}
	return s.rejectJoin(ctx, input)
}

func (s poolUseCaseStub) ListPoolScoringRules(ctx context.Context, poolID string, userID string) ([]domain.ScoringRule, error) {
	if s.listScoring == nil {
		return nil, errors.New("unexpected list scoring rules")
	}
	return s.listScoring(ctx, poolID, userID)
}

func (s poolUseCaseStub) UpdatePoolScoringRules(ctx context.Context, input ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
	if s.updateScoring == nil {
		return nil, errors.New("unexpected update scoring rules")
	}
	return s.updateScoring(ctx, input)
}

func (s poolUseCaseStub) UpdatePoolPredictionSettings(ctx context.Context, input ports.UpdatePredictionSettingsInput) (domain.Pool, error) {
	if s.updateSettings == nil {
		return domain.Pool{}, errors.New("unexpected update prediction settings")
	}
	return s.updateSettings(ctx, input)
}

func (s poolUseCaseStub) UpdatePoolRankingTiePolicy(ctx context.Context, input ports.UpdateRankingTiePolicyInput) (domain.Pool, error) {
	if s.updateTiePolicy == nil {
		return domain.Pool{}, errors.New("unexpected update ranking tie policy")
	}
	return s.updateTiePolicy(ctx, input)
}

func (s poolUseCaseStub) ListPoolRankingTiebreakers(ctx context.Context, poolID string, userID string) ([]domain.RankingTiebreaker, error) {
	if s.listTiebreakers == nil {
		return nil, errors.New("unexpected list ranking tiebreakers")
	}
	return s.listTiebreakers(ctx, poolID, userID)
}

func (s poolUseCaseStub) UpdatePoolRankingTiebreakers(ctx context.Context, input ports.UpdateRankingTiebreakersInput) ([]domain.RankingTiebreaker, error) {
	if s.updateTiebreakers == nil {
		return nil, errors.New("unexpected update ranking tiebreakers")
	}
	return s.updateTiebreakers(ctx, input)
}

func (s poolUseCaseStub) ListPoolRankingManualTiebreakers(ctx context.Context, poolID string, userID string) ([]domain.RankingManualTiebreaker, error) {
	if s.listManualTies == nil {
		return nil, errors.New("unexpected list ranking manual tiebreakers")
	}
	return s.listManualTies(ctx, poolID, userID)
}

func (s poolUseCaseStub) UpdatePoolRankingManualTiebreakers(ctx context.Context, input ports.UpdateRankingManualTiebreakersInput) ([]domain.RankingManualTiebreaker, error) {
	if s.updateManualTies == nil {
		return nil, errors.New("unexpected update ranking manual tiebreakers")
	}
	return s.updateManualTies(ctx, input)
}

func (s poolUseCaseStub) ListPoolRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string, userID string) ([]domain.RankingManualTiebreakerAuditLog, error) {
	if s.listManualAudits == nil {
		return nil, errors.New("unexpected list ranking manual tiebreaker audit logs")
	}
	return s.listManualAudits(ctx, poolID, userID)
}

func (s poolUseCaseStub) UpdatePoolTheme(ctx context.Context, input ports.UpdatePoolThemeInput) (domain.Pool, error) {
	if s.updateTheme == nil {
		return domain.Pool{}, errors.New("unexpected update pool theme")
	}
	return s.updateTheme(ctx, input)
}

func (s poolUseCaseStub) ListPoolPrizeRules(ctx context.Context, poolID string, userID string) ([]domain.PrizeRule, error) {
	if s.listPrizes == nil {
		return nil, errors.New("unexpected list prize rules")
	}
	return s.listPrizes(ctx, poolID, userID)
}

func (s poolUseCaseStub) UpdatePoolPrizeRules(ctx context.Context, input ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error) {
	if s.updatePrizes == nil {
		return nil, errors.New("unexpected update prize rules")
	}
	return s.updatePrizes(ctx, input)
}

func (s poolUseCaseStub) GetPoolPrizePreview(ctx context.Context, poolID string, userID string) (domain.PrizePreview, error) {
	if s.prizePreview == nil {
		return domain.PrizePreview{}, errors.New("unexpected prize preview")
	}
	return s.prizePreview(ctx, poolID, userID)
}

func (s poolUseCaseStub) ListPoolPayments(ctx context.Context, poolID string, userID string) (domain.PaymentCollection, error) {
	if s.listPayments == nil {
		return domain.PaymentCollection{}, errors.New("unexpected list payments")
	}
	return s.listPayments(ctx, poolID, userID)
}

func (s poolUseCaseStub) UpsertPoolPayment(ctx context.Context, input ports.UpsertPoolPaymentInput) (domain.Payment, error) {
	if s.upsertPayment == nil {
		return domain.Payment{}, errors.New("unexpected upsert payment")
	}
	return s.upsertPayment(ctx, input)
}

type predictionUseCaseStub struct {
	save                  func(context.Context, ports.SaveMatchPredictionInput) (domain.Prediction, error)
	saveResult            func(context.Context, ports.SaveMatchResultInput) (domain.MatchResult, error)
	listBonuses           func(context.Context, string, string) ([]domain.MatchUnderdogBonus, error)
	saveBonus             func(context.Context, ports.SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error)
	listOverrides         func(context.Context, string, string) ([]domain.PredictionSettingsOverride, error)
	updateOverrides       func(context.Context, ports.UpdatePredictionSettingsOverridesInput) ([]domain.PredictionSettingsOverride, error)
	effectiveSettings     func(context.Context, string, string) ([]domain.EffectiveMatchPredictionSettings, error)
	listGlobalTemplates   func(context.Context, string, string) ([]domain.GlobalPredictionTemplate, error)
	saveGlobalTemplate    func(context.Context, ports.GlobalPredictionTemplateInput) (domain.GlobalPredictionTemplate, error)
	listGlobalDefs        func(context.Context, string, string) ([]domain.GlobalPredictionDefinition, error)
	updateGlobalDefs      func(context.Context, ports.UpdateGlobalPredictionDefinitionsInput) ([]domain.GlobalPredictionDefinition, error)
	listGlobalPredictions func(context.Context, string, string) ([]domain.GlobalPrediction, error)
	saveGlobalPrediction  func(context.Context, ports.SaveGlobalPredictionInput) (domain.GlobalPrediction, error)
	listGlobalResults     func(context.Context, string, string) ([]domain.GlobalPredictionResult, error)
	saveGlobalResult      func(context.Context, ports.SaveGlobalPredictionResultInput) (domain.GlobalPredictionResult, error)
	answerSummary         func(context.Context, string, string, string) (domain.GlobalPredictionAnswerSummary, error)
	updateGlobalAliases   func(context.Context, ports.UpdateGlobalPredictionAliasesInput) (domain.GlobalPredictionAnswerSummary, error)
	globalPrizePreview    func(context.Context, string, string) (domain.GlobalPredictionPrizePreview, error)
	snapshot              func(context.Context, string, string, string) (domain.PredictionSnapshot, error)
	getSnapshot           func(context.Context, string, string, string) (domain.PredictionSnapshot, error)
	auditLogs             func(context.Context, string, string, string) ([]domain.MatchResultAuditLog, error)
	poolAuditLogs         func(context.Context, ports.ListAuditLogsInput) ([]domain.AuditLog, error)
	recalculate           func(context.Context, ports.RecalculatePoolInput) (domain.AuditLog, error)
	predictionReportRows  func(context.Context, string, string) ([]domain.PredictionReportRow, error)
	officialStandings     func(context.Context, string, string, string, string) ([]domain.OfficialStanding, error)
	replaceOfficial       func(context.Context, ports.ReplaceOfficialStandingsInput) ([]domain.OfficialStanding, error)
	officialAuditLogs     func(context.Context, string, string, string, string) ([]domain.OfficialStandingAuditLog, error)
	list                  func(context.Context, string, string) ([]domain.Prediction, error)
	summary               func(context.Context, string, string) (domain.PredictionSummary, error)
	statuses              func(context.Context, string, string) ([]domain.PredictionMatchStatus, error)
	ranking               func(context.Context, string, string) ([]domain.RankingEntry, error)
	pointDetails          func(context.Context, string, string, string) ([]domain.PointEventDetail, error)
	closedPredictions     func(context.Context, string, string, string) ([]domain.ClosedPrediction, error)
	saveStanding          func(context.Context, ports.SaveStandingPredictionInput) (domain.StandingPrediction, error)
	listStandings         func(context.Context, string, string) ([]domain.StandingPrediction, error)
}

func (s predictionUseCaseStub) SaveMatchPrediction(ctx context.Context, input ports.SaveMatchPredictionInput) (domain.Prediction, error) {
	if s.save == nil {
		return domain.Prediction{}, errors.New("unexpected save prediction")
	}
	return s.save(ctx, input)
}

func (s predictionUseCaseStub) SaveMatchResult(ctx context.Context, input ports.SaveMatchResultInput) (domain.MatchResult, error) {
	if s.saveResult == nil {
		return domain.MatchResult{}, errors.New("unexpected save match result")
	}
	return s.saveResult(ctx, input)
}

func (s predictionUseCaseStub) ListMatchUnderdogBonuses(ctx context.Context, poolID string, userID string) ([]domain.MatchUnderdogBonus, error) {
	if s.listBonuses == nil {
		return nil, errors.New("unexpected list match underdog bonuses")
	}
	return s.listBonuses(ctx, poolID, userID)
}

func (s predictionUseCaseStub) SaveMatchUnderdogBonus(ctx context.Context, input ports.SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error) {
	if s.saveBonus == nil {
		return domain.MatchUnderdogBonus{}, errors.New("unexpected save match underdog bonus")
	}
	return s.saveBonus(ctx, input)
}

func (s predictionUseCaseStub) ListPredictionSettingsOverrides(ctx context.Context, poolID string, userID string) ([]domain.PredictionSettingsOverride, error) {
	if s.listOverrides == nil {
		return nil, errors.New("unexpected list prediction settings overrides")
	}
	return s.listOverrides(ctx, poolID, userID)
}

func (s predictionUseCaseStub) UpdatePredictionSettingsOverrides(ctx context.Context, input ports.UpdatePredictionSettingsOverridesInput) ([]domain.PredictionSettingsOverride, error) {
	if s.updateOverrides == nil {
		return nil, errors.New("unexpected update prediction settings overrides")
	}
	return s.updateOverrides(ctx, input)
}

func (s predictionUseCaseStub) ListEffectiveMatchPredictionSettings(ctx context.Context, poolID string, userID string) ([]domain.EffectiveMatchPredictionSettings, error) {
	if s.effectiveSettings == nil {
		return nil, errors.New("unexpected effective match prediction settings")
	}
	return s.effectiveSettings(ctx, poolID, userID)
}

func (s predictionUseCaseStub) ListGlobalPredictionTemplates(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionTemplate, error) {
	if s.listGlobalTemplates == nil {
		return nil, errors.New("unexpected list global prediction templates")
	}
	return s.listGlobalTemplates(ctx, poolID, userID)
}

func (s predictionUseCaseStub) SaveGlobalPredictionTemplate(ctx context.Context, input ports.GlobalPredictionTemplateInput) (domain.GlobalPredictionTemplate, error) {
	if s.saveGlobalTemplate == nil {
		return domain.GlobalPredictionTemplate{}, errors.New("unexpected save global prediction template")
	}
	return s.saveGlobalTemplate(ctx, input)
}

func (s predictionUseCaseStub) ListGlobalPredictionDefinitions(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionDefinition, error) {
	if s.listGlobalDefs == nil {
		return nil, errors.New("unexpected list global prediction definitions")
	}
	return s.listGlobalDefs(ctx, poolID, userID)
}

func (s predictionUseCaseStub) UpdateGlobalPredictionDefinitions(ctx context.Context, input ports.UpdateGlobalPredictionDefinitionsInput) ([]domain.GlobalPredictionDefinition, error) {
	if s.updateGlobalDefs == nil {
		return nil, errors.New("unexpected update global prediction definitions")
	}
	return s.updateGlobalDefs(ctx, input)
}

func (s predictionUseCaseStub) ListUserGlobalPredictions(ctx context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error) {
	if s.listGlobalPredictions == nil {
		return nil, errors.New("unexpected list global predictions")
	}
	return s.listGlobalPredictions(ctx, poolID, userID)
}

func (s predictionUseCaseStub) SaveGlobalPrediction(ctx context.Context, input ports.SaveGlobalPredictionInput) (domain.GlobalPrediction, error) {
	if s.saveGlobalPrediction == nil {
		return domain.GlobalPrediction{}, errors.New("unexpected save global prediction")
	}
	return s.saveGlobalPrediction(ctx, input)
}

func (s predictionUseCaseStub) ListGlobalPredictionResults(ctx context.Context, poolID string, userID string) ([]domain.GlobalPredictionResult, error) {
	if s.listGlobalResults == nil {
		return nil, errors.New("unexpected list global prediction results")
	}
	return s.listGlobalResults(ctx, poolID, userID)
}

func (s predictionUseCaseStub) SaveGlobalPredictionResult(ctx context.Context, input ports.SaveGlobalPredictionResultInput) (domain.GlobalPredictionResult, error) {
	if s.saveGlobalResult == nil {
		return domain.GlobalPredictionResult{}, errors.New("unexpected save global prediction result")
	}
	return s.saveGlobalResult(ctx, input)
}

func (s predictionUseCaseStub) GetGlobalPredictionAnswerSummary(ctx context.Context, poolID string, userID string, definitionCode string) (domain.GlobalPredictionAnswerSummary, error) {
	if s.answerSummary == nil {
		return domain.GlobalPredictionAnswerSummary{}, errors.New("unexpected global prediction answer summary")
	}
	return s.answerSummary(ctx, poolID, userID, definitionCode)
}

func (s predictionUseCaseStub) UpdateGlobalPredictionAliases(ctx context.Context, input ports.UpdateGlobalPredictionAliasesInput) (domain.GlobalPredictionAnswerSummary, error) {
	if s.updateGlobalAliases == nil {
		return domain.GlobalPredictionAnswerSummary{}, errors.New("unexpected update global prediction aliases")
	}
	return s.updateGlobalAliases(ctx, input)
}

func (s predictionUseCaseStub) GetGlobalPredictionPrizePreview(ctx context.Context, poolID string, userID string) (domain.GlobalPredictionPrizePreview, error) {
	if s.globalPrizePreview == nil {
		return domain.GlobalPredictionPrizePreview{}, errors.New("unexpected global prize preview")
	}
	return s.globalPrizePreview(ctx, poolID, userID)
}

func (s predictionUseCaseStub) GeneratePredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error) {
	if s.snapshot == nil {
		return domain.PredictionSnapshot{}, errors.New("unexpected prediction snapshot")
	}
	return s.snapshot(ctx, poolID, userID, matchID)
}

func (s predictionUseCaseStub) GetPredictionSnapshot(ctx context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error) {
	if s.getSnapshot == nil {
		return domain.PredictionSnapshot{}, errors.New("unexpected get prediction snapshot")
	}
	return s.getSnapshot(ctx, poolID, userID, matchID)
}

func (s predictionUseCaseStub) ListMatchResultAuditLogs(ctx context.Context, poolID string, userID string, matchID string) ([]domain.MatchResultAuditLog, error) {
	if s.auditLogs == nil {
		return nil, errors.New("unexpected match result audit logs")
	}
	return s.auditLogs(ctx, poolID, userID, matchID)
}

func (s predictionUseCaseStub) ListAuditLogs(ctx context.Context, input ports.ListAuditLogsInput) ([]domain.AuditLog, error) {
	if s.poolAuditLogs == nil {
		return []domain.AuditLog{}, nil
	}
	return s.poolAuditLogs(ctx, input)
}

func (s predictionUseCaseStub) RecalculatePool(ctx context.Context, input ports.RecalculatePoolInput) (domain.AuditLog, error) {
	if s.recalculate == nil {
		return domain.AuditLog{}, errors.New("unexpected recalculation")
	}
	return s.recalculate(ctx, input)
}

func (s predictionUseCaseStub) ListPredictionReportRows(ctx context.Context, poolID string, userID string) ([]domain.PredictionReportRow, error) {
	if s.predictionReportRows == nil {
		return []domain.PredictionReportRow{}, nil
	}
	return s.predictionReportRows(ctx, poolID, userID)
}

func (s predictionUseCaseStub) ListOfficialStandings(ctx context.Context, poolID string, userID string, stageID string, groupID string) ([]domain.OfficialStanding, error) {
	if s.officialStandings == nil {
		return nil, errors.New("unexpected official standings")
	}
	return s.officialStandings(ctx, poolID, userID, stageID, groupID)
}

func (s predictionUseCaseStub) ReplaceOfficialStandings(ctx context.Context, input ports.ReplaceOfficialStandingsInput) ([]domain.OfficialStanding, error) {
	if s.replaceOfficial == nil {
		return nil, errors.New("unexpected replace official standings")
	}
	return s.replaceOfficial(ctx, input)
}

func (s predictionUseCaseStub) ListOfficialStandingAuditLogs(ctx context.Context, poolID string, userID string, stageID string, groupID string) ([]domain.OfficialStandingAuditLog, error) {
	if s.officialAuditLogs == nil {
		return nil, errors.New("unexpected official standing audit logs")
	}
	return s.officialAuditLogs(ctx, poolID, userID, stageID, groupID)
}

func (s predictionUseCaseStub) ListUserPredictions(ctx context.Context, poolID string, userID string) ([]domain.Prediction, error) {
	if s.list == nil {
		return nil, errors.New("unexpected list predictions")
	}
	return s.list(ctx, poolID, userID)
}

func (s predictionUseCaseStub) ListUserClosedPredictions(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.ClosedPrediction, error) {
	if s.closedPredictions == nil {
		return nil, errors.New("unexpected list closed predictions")
	}
	return s.closedPredictions(ctx, poolID, userID, targetUserID)
}

func (s predictionUseCaseStub) GetPredictionSummary(ctx context.Context, poolID string, userID string) (domain.PredictionSummary, error) {
	if s.summary == nil {
		return domain.PredictionSummary{}, errors.New("unexpected prediction summary")
	}
	return s.summary(ctx, poolID, userID)
}

func (s predictionUseCaseStub) ListUserPredictionStatuses(ctx context.Context, poolID string, userID string) ([]domain.PredictionMatchStatus, error) {
	if s.statuses == nil {
		return nil, errors.New("unexpected prediction statuses")
	}
	return s.statuses(ctx, poolID, userID)
}

func (s predictionUseCaseStub) ListPoolRanking(ctx context.Context, poolID string, userID string) ([]domain.RankingEntry, error) {
	if s.ranking == nil {
		return nil, errors.New("unexpected ranking")
	}
	return s.ranking(ctx, poolID, userID)
}

func (s predictionUseCaseStub) ListUserPointDetails(ctx context.Context, poolID string, userID string, targetUserID string) ([]domain.PointEventDetail, error) {
	if s.pointDetails == nil {
		return nil, errors.New("unexpected point details")
	}
	return s.pointDetails(ctx, poolID, userID, targetUserID)
}

func (s predictionUseCaseStub) SaveStandingPrediction(ctx context.Context, input ports.SaveStandingPredictionInput) (domain.StandingPrediction, error) {
	if s.saveStanding == nil {
		return domain.StandingPrediction{}, errors.New("unexpected save standing prediction")
	}
	return s.saveStanding(ctx, input)
}

func (s predictionUseCaseStub) ListUserStandingPredictions(ctx context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
	if s.listStandings == nil {
		return nil, errors.New("unexpected list standing predictions")
	}
	return s.listStandings(ctx, poolID, userID)
}

func TestAPISuccessRoutes(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var registerInput ports.RegisterUserInput
	var loginInput ports.LoginInput
	var profileToken string
	var createPoolInput ports.CreatePoolInput
	var listPoolsUserID string
	var getPoolID string
	var getPoolUserID string
	var joinPoolInput ports.JoinPoolInput
	var listScoringPoolID string
	var listScoringUserID string
	var updateScoringInput ports.UpdateScoringRulesInput
	var updatePredictionSettingsInput ports.UpdatePredictionSettingsInput
	var updateThemeInput ports.UpdatePoolThemeInput
	var listPrizesPoolID string
	var listPrizesUserID string
	var updatePrizesInput ports.UpdatePrizeRulesInput
	var prizePreviewPoolID string
	var prizePreviewUserID string
	var listPaymentsPoolID string
	var listPaymentsUserID string
	var upsertPaymentInput ports.UpsertPoolPaymentInput
	var savePredictionInput ports.SaveMatchPredictionInput
	var saveMatchResultInput ports.SaveMatchResultInput
	var snapshotPoolID string
	var snapshotUserID string
	var snapshotMatchID string
	var getSnapshotPoolID string
	var getSnapshotUserID string
	var getSnapshotMatchID string
	var auditPoolID string
	var auditUserID string
	var auditMatchID string
	var listBonusesPoolID string
	var listBonusesUserID string
	var saveBonusInput ports.SaveMatchUnderdogBonusInput
	var listOverridesPoolID string
	var listOverridesUserID string
	var updateOverridesInput ports.UpdatePredictionSettingsOverridesInput
	var effectiveSettingsPoolID string
	var effectiveSettingsUserID string
	var listGlobalTemplatesPoolID string
	var listGlobalTemplatesUserID string
	var saveGlobalTemplateInput ports.GlobalPredictionTemplateInput
	var listGlobalDefinitionsPoolID string
	var listGlobalDefinitionsUserID string
	var updateGlobalDefinitionsInput ports.UpdateGlobalPredictionDefinitionsInput
	var listGlobalPredictionsPoolID string
	var listGlobalPredictionsUserID string
	var saveGlobalPredictionInput ports.SaveGlobalPredictionInput
	var listGlobalResultsPoolID string
	var listGlobalResultsUserID string
	var saveGlobalResultInput ports.SaveGlobalPredictionResultInput
	var answerSummaryPoolID string
	var answerSummaryUserID string
	var answerSummaryDefinitionCode string
	var updateGlobalAliasesInput ports.UpdateGlobalPredictionAliasesInput
	var globalPrizePreviewPoolID string
	var globalPrizePreviewUserID string
	var listPredictionsPoolID string
	var listPredictionsUserID string
	var summaryPoolID string
	var summaryUserID string
	var updateProfileInput ports.UpdateProfileInput
	var changePasswordInput ports.ChangePasswordInput
	var requestPasswordResetInput ports.RequestPasswordResetInput
	var resetPasswordInput ports.ResetPasswordInput
	var statusesPoolID string
	var statusesUserID string
	var rankingPoolID string
	var rankingUserID string
	var pointDetailsPoolID string
	var pointDetailsUserID string
	var pointDetailsTargetUserID string
	var saveStandingPredictionInput ports.SaveStandingPredictionInput
	var listStandingPredictionsPoolID string
	var listStandingPredictionsUserID string
	var generateBracketInput ports.GenerateKnockoutBracketInput

	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		register: func(_ context.Context, input ports.RegisterUserInput) (ports.AuthResult, error) {
			registerInput = input
			return authResult(now), nil
		},
		login: func(_ context.Context, input ports.LoginInput) (ports.AuthResult, error) {
			loginInput = input
			return authResult(now), nil
		},
		profile: func(_ context.Context, token string) (domain.User, error) {
			profileToken = token
			return testAdminUser(now), nil
		},
		updateProfile: func(_ context.Context, input ports.UpdateProfileInput) (domain.User, error) {
			updateProfileInput = input
			return testAdminUser(now), nil
		},
		changePassword: func(_ context.Context, input ports.ChangePasswordInput) error {
			changePasswordInput = input
			return nil
		},
		requestReset: func(_ context.Context, input ports.RequestPasswordResetInput) error {
			requestPasswordResetInput = input
			return nil
		},
		resetPassword: func(_ context.Context, input ports.ResetPasswordInput) error {
			resetPasswordInput = input
			return nil
		},
	}, tournamentUseCaseStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return []domain.Tournament{testTournament(now)}, nil
		},
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug != "fifa-world-cup-2026" {
				t.Fatalf("unexpected slug: %s", slug)
			}
			return testTournament(now), nil
		},
		generateBracket: func(_ context.Context, input ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
			generateBracketInput = input
			return testGeneratedBracket(), nil
		},
		updateTie: func(_ context.Context, input ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
			if input.TournamentID != "tournament-id" || len(input.Tiebreakers) != 2 {
				t.Fatalf("unexpected tiebreaker input: %#v", input)
			}
			tournament := testTournament(now)
			tournament.Tiebreakers = input.Tiebreakers
			return tournament, nil
		},
	}, poolUseCaseStub{
		create: func(_ context.Context, input ports.CreatePoolInput) (domain.Pool, error) {
			createPoolInput = input
			return testPool(now), nil
		},
		list: func(_ context.Context, userID string) ([]domain.Pool, error) {
			listPoolsUserID = userID
			return []domain.Pool{testPool(now)}, nil
		},
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			getPoolID = id
			getPoolUserID = userID
			return testPool(now), nil
		},
		join: func(_ context.Context, input ports.JoinPoolInput) (ports.JoinPoolResult, error) {
			joinPoolInput = input
			return ports.JoinPoolResult{
				Status: string(domain.PoolJoinRequestStatusPending),
				Request: domain.PoolJoinRequest{
					ID:          "join-request-id",
					PoolID:      "pool-id",
					UserID:      "user-id",
					UserName:    "User",
					Username:    "user",
					Status:      domain.PoolJoinRequestStatusPending,
					RequestedAt: now,
				},
			}, nil
		},
		listScoring: func(_ context.Context, poolID string, userID string) ([]domain.ScoringRule, error) {
			listScoringPoolID = poolID
			listScoringUserID = userID
			return testScoringRules(), nil
		},
		updateScoring: func(_ context.Context, input ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
			updateScoringInput = input
			return testScoringRules(), nil
		},
		updateSettings: func(_ context.Context, input ports.UpdatePredictionSettingsInput) (domain.Pool, error) {
			updatePredictionSettingsInput = input
			pool := testPool(now)
			pool.PredictionMode = domain.PredictionModeOutcome
			pool.MatchResultScoringMode = domain.MatchResultScoringModeCumulative
			return pool, nil
		},
		updateTheme: func(_ context.Context, input ports.UpdatePoolThemeInput) (domain.Pool, error) {
			updateThemeInput = input
			pool := testPool(now)
			pool.Theme.DisplayName = input.Theme.DisplayName
			pool.Theme.LogoURL = input.Theme.LogoURL
			pool.Theme.BannerURL = input.Theme.BannerURL
			pool.Theme.MascotURL = input.Theme.MascotURL
			pool.Theme.PrimaryColor = input.Theme.PrimaryColor
			pool.Theme.SecondaryColor = input.Theme.SecondaryColor
			pool.Theme.AccentColor = input.Theme.AccentColor
			return pool, nil
		},
		listPrizes: func(_ context.Context, poolID string, userID string) ([]domain.PrizeRule, error) {
			listPrizesPoolID = poolID
			listPrizesUserID = userID
			return testPrizeRules(now), nil
		},
		updatePrizes: func(_ context.Context, input ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error) {
			updatePrizesInput = input
			return testPrizeRules(now), nil
		},
		prizePreview: func(_ context.Context, poolID string, userID string) (domain.PrizePreview, error) {
			prizePreviewPoolID = poolID
			prizePreviewUserID = userID
			return testPrizePreview(now), nil
		},
		listPayments: func(_ context.Context, poolID string, userID string) (domain.PaymentCollection, error) {
			listPaymentsPoolID = poolID
			listPaymentsUserID = userID
			return testPaymentCollection(now), nil
		},
		upsertPayment: func(_ context.Context, input ports.UpsertPoolPaymentInput) (domain.Payment, error) {
			upsertPaymentInput = input
			return testPayment(now), nil
		},
	}, predictionUseCaseStub{
		save: func(_ context.Context, input ports.SaveMatchPredictionInput) (domain.Prediction, error) {
			savePredictionInput = input
			return testPrediction(now), nil
		},
		saveResult: func(_ context.Context, input ports.SaveMatchResultInput) (domain.MatchResult, error) {
			saveMatchResultInput = input
			return testMatchResult(now), nil
		},
		snapshot: func(_ context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error) {
			snapshotPoolID = poolID
			snapshotUserID = userID
			snapshotMatchID = matchID
			return testPredictionSnapshot(now), nil
		},
		getSnapshot: func(_ context.Context, poolID string, userID string, matchID string) (domain.PredictionSnapshot, error) {
			getSnapshotPoolID = poolID
			getSnapshotUserID = userID
			getSnapshotMatchID = matchID
			return testPredictionSnapshot(now), nil
		},
		auditLogs: func(_ context.Context, poolID string, userID string, matchID string) ([]domain.MatchResultAuditLog, error) {
			auditPoolID = poolID
			auditUserID = userID
			auditMatchID = matchID
			return []domain.MatchResultAuditLog{testMatchResultAuditLog(now)}, nil
		},
		listBonuses: func(_ context.Context, poolID string, userID string) ([]domain.MatchUnderdogBonus, error) {
			listBonusesPoolID = poolID
			listBonusesUserID = userID
			return []domain.MatchUnderdogBonus{testMatchUnderdogBonus(now)}, nil
		},
		saveBonus: func(_ context.Context, input ports.SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error) {
			saveBonusInput = input
			return testMatchUnderdogBonus(now), nil
		},
		listOverrides: func(_ context.Context, poolID string, userID string) ([]domain.PredictionSettingsOverride, error) {
			listOverridesPoolID = poolID
			listOverridesUserID = userID
			return []domain.PredictionSettingsOverride{testPredictionSettingsOverride(now)}, nil
		},
		updateOverrides: func(_ context.Context, input ports.UpdatePredictionSettingsOverridesInput) ([]domain.PredictionSettingsOverride, error) {
			updateOverridesInput = input
			return []domain.PredictionSettingsOverride{testPredictionSettingsOverride(now)}, nil
		},
		effectiveSettings: func(_ context.Context, poolID string, userID string) ([]domain.EffectiveMatchPredictionSettings, error) {
			effectiveSettingsPoolID = poolID
			effectiveSettingsUserID = userID
			return []domain.EffectiveMatchPredictionSettings{testEffectiveMatchPredictionSettings()}, nil
		},
		listGlobalTemplates: func(_ context.Context, poolID string, userID string) ([]domain.GlobalPredictionTemplate, error) {
			listGlobalTemplatesPoolID = poolID
			listGlobalTemplatesUserID = userID
			return []domain.GlobalPredictionTemplate{testGlobalPredictionTemplate()}, nil
		},
		saveGlobalTemplate: func(_ context.Context, input ports.GlobalPredictionTemplateInput) (domain.GlobalPredictionTemplate, error) {
			saveGlobalTemplateInput = input
			return testGlobalPredictionTemplate(), nil
		},
		listGlobalDefs: func(_ context.Context, poolID string, userID string) ([]domain.GlobalPredictionDefinition, error) {
			listGlobalDefinitionsPoolID = poolID
			listGlobalDefinitionsUserID = userID
			return []domain.GlobalPredictionDefinition{testGlobalPredictionDefinition(now)}, nil
		},
		updateGlobalDefs: func(_ context.Context, input ports.UpdateGlobalPredictionDefinitionsInput) ([]domain.GlobalPredictionDefinition, error) {
			updateGlobalDefinitionsInput = input
			return []domain.GlobalPredictionDefinition{testGlobalPredictionDefinition(now)}, nil
		},
		listGlobalPredictions: func(_ context.Context, poolID string, userID string) ([]domain.GlobalPrediction, error) {
			listGlobalPredictionsPoolID = poolID
			listGlobalPredictionsUserID = userID
			return []domain.GlobalPrediction{testGlobalPrediction(now)}, nil
		},
		saveGlobalPrediction: func(_ context.Context, input ports.SaveGlobalPredictionInput) (domain.GlobalPrediction, error) {
			saveGlobalPredictionInput = input
			return testGlobalPrediction(now), nil
		},
		listGlobalResults: func(_ context.Context, poolID string, userID string) ([]domain.GlobalPredictionResult, error) {
			listGlobalResultsPoolID = poolID
			listGlobalResultsUserID = userID
			return []domain.GlobalPredictionResult{testGlobalPredictionResult(now)}, nil
		},
		saveGlobalResult: func(_ context.Context, input ports.SaveGlobalPredictionResultInput) (domain.GlobalPredictionResult, error) {
			saveGlobalResultInput = input
			return testGlobalPredictionResult(now), nil
		},
		answerSummary: func(_ context.Context, poolID string, userID string, definitionCode string) (domain.GlobalPredictionAnswerSummary, error) {
			answerSummaryPoolID = poolID
			answerSummaryUserID = userID
			answerSummaryDefinitionCode = definitionCode
			return domain.GlobalPredictionAnswerSummary{
				PoolID:                poolID,
				DefinitionID:          "definition-id",
				Code:                  definitionCode,
				Label:                 "Goleador",
				ValueType:             domain.GlobalPredictionValueTypePlayer,
				ResultRecorded:        true,
				ResultValueText:       "Kylian Mbappe",
				ResultNormalizedValue: "kylianmbappe",
				Answers: []domain.GlobalPredictionAnswerGroup{
					{
						ValueText:             "Mbappe",
						NormalizedValue:       "mbappe",
						PredictionCount:       2,
						Approved:              true,
						TargetValueText:       "Kylian Mbappe",
						TargetNormalizedValue: "kylianmbappe",
					},
				},
			}, nil
		},
		updateGlobalAliases: func(_ context.Context, input ports.UpdateGlobalPredictionAliasesInput) (domain.GlobalPredictionAnswerSummary, error) {
			updateGlobalAliasesInput = input
			return domain.GlobalPredictionAnswerSummary{
				PoolID:                input.PoolID,
				DefinitionID:          "definition-id",
				Code:                  input.DefinitionCode,
				Label:                 "Goleador",
				ValueType:             domain.GlobalPredictionValueTypePlayer,
				ResultRecorded:        true,
				ResultValueText:       "Kylian Mbappe",
				ResultNormalizedValue: "kylianmbappe",
			}, nil
		},
		globalPrizePreview: func(_ context.Context, poolID string, userID string) (domain.GlobalPredictionPrizePreview, error) {
			globalPrizePreviewPoolID = poolID
			globalPrizePreviewUserID = userID
			return testGlobalPredictionPrizePreview(), nil
		},
		list: func(_ context.Context, poolID string, userID string) ([]domain.Prediction, error) {
			listPredictionsPoolID = poolID
			listPredictionsUserID = userID
			return []domain.Prediction{testPrediction(now)}, nil
		},
		summary: func(_ context.Context, poolID string, userID string) (domain.PredictionSummary, error) {
			summaryPoolID = poolID
			summaryUserID = userID
			return testPredictionSummary(), nil
		},
		statuses: func(_ context.Context, poolID string, userID string) ([]domain.PredictionMatchStatus, error) {
			statusesPoolID = poolID
			statusesUserID = userID
			return []domain.PredictionMatchStatus{testPredictionMatchStatus(now)}, nil
		},
		ranking: func(_ context.Context, poolID string, userID string) ([]domain.RankingEntry, error) {
			rankingPoolID = poolID
			rankingUserID = userID
			return []domain.RankingEntry{testRankingEntry(now)}, nil
		},
		pointDetails: func(_ context.Context, poolID string, userID string, targetUserID string) ([]domain.PointEventDetail, error) {
			pointDetailsPoolID = poolID
			pointDetailsUserID = userID
			pointDetailsTargetUserID = targetUserID
			return []domain.PointEventDetail{testPointEventDetail(now)}, nil
		},
		saveStanding: func(_ context.Context, input ports.SaveStandingPredictionInput) (domain.StandingPrediction, error) {
			saveStandingPredictionInput = input
			return testStandingPrediction(now), nil
		},
		listStandings: func(_ context.Context, poolID string, userID string) ([]domain.StandingPrediction, error) {
			listStandingPredictionsPoolID = poolID
			listStandingPredictionsUserID = userID
			return []domain.StandingPrediction{testStandingPrediction(now)}, nil
		},
	})

	assertPing(t, handler)
	assertStatus(t, handler, http.MethodGet, "/api/v1/status", "", nil, http.StatusOK)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/register", `{"name":"Admin","username":"admin","email":"admin@example.com","password":"supersecret"}`, nil, http.StatusCreated)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/login", `{"identifier":"admin@example.com","password":"supersecret"}`, nil, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/auth/me", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/me", `{"name":"Admin PollaVAR","username":"admin_pollavar","email":"admin.pollavar@example.com"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password", `{"current_password":"supersecret","new_password":"newsecret"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusNoContent)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/password-reset", `{"identifier":"admin@example.com"}`, nil, http.StatusNoContent)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password-reset", `{"token":"reset-token","new_password":"newsecret"}`, nil, http.StatusNoContent)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments", "", nil, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments/fifa-world-cup-2026", "", nil, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", `{"tiebreakers":["points","goals_for"]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", `{"stage_id":"round-2","stage_name":"Round 2","match_id_prefix":"round-2-match","match_number_start":3,"slots":[{"type":"match_winner","source_id":"source-1","rank":1,"label":"Winner 1"},{"type":"match_winner","source_id":"source-2","rank":1,"label":"Winner 2"}],"from_stage_id":"round-1","from_stage_name":"Round 1","rule_id_prefix":"round-1-winner","rule_priority_start":7,"source_matches":[{"id":"source-1","match_number":1},{"id":"source-2","match_number":2}]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusCreated)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools", `{"tournament_slug":"fifa-world-cup-2026","name":"Mundial","description":"Oficina","entry_fee_cents":5000000,"currency":"COP","collection_responsible_user_id":"collector-id","prediction_close_hours_before":6,"theme":{"display_name":"Oficina FC","logo_url":"https://cdn.example.com/logo.png","banner_url":"/assets/banner.png","mascot_url":"","primary_color":"#0F766E","secondary_color":"#111827","accent_color":"#F59E0B"}}`, map[string]string{"Authorization": "Bearer token"}, http.StatusCreated)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/join", `{"invite_code":"ABC123"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/payments", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertPaymentsCSVStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/payments.csv", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/payments/participant-id", `{"amount_cents":5000000,"currency":"COP","payment_method":"bank_transfer","reference":"TRX-123","status":"confirmed"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prize-rules", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prize-rules", `{"rules":[{"position":1,"percentage":70,"description":"Primero"},{"position":2,"percentage":30,"description":"Segundo"}]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prizes/preview", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/scoring-rules", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/scoring-rules", `{"rules":[{"code":"exact_score","points":7,"enabled":true},{"code":"match_result","points":2,"enabled":false}]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prediction-settings", `{"prediction_mode":"outcome","match_result_scoring_mode":"cumulative"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/theme", `{"display_name":"Mundialistas","logo_url":"https://cdn.example.com/logo.png","banner_url":"/assets/banner.png","mascot_url":"","primary_color":"#007A3D","secondary_color":"#101828","accent_color":"#C8A45D"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertCSVStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot.csv", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/underdog-bonuses", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/underdog-bonuses/match-id", `{"enabled":true,"outcome":"away","home_probability":70.5,"draw_probability":20,"away_probability":9.5}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prediction-settings-overrides", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prediction-settings-overrides", `{"overrides":[{"scope_type":"stage","stage_id":"stage-id","prediction_mode":"outcome","match_result_scoring_mode":"cumulative","underdog_bonus_enabled":true,"underdog_bonus_points":5}]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/match-prediction-settings", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/global-prediction-templates", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/global-prediction-templates/global_best_defense", `{"label":"Valla menos vencida","value_type":"team","sport":"football","category":"teams","resolution_mode":"manual","enabled":true,"points_enabled":true,"prize_enabled":false,"points":4,"sort_order":65,"default_enabled":false}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/global-prediction-templates/global_best_defense", `{"label":"Valla menos vencida","value_type":"team","sport":"football","category":"teams","resolution_mode":"manual","points":4,"sort_order":65,"default_enabled":false}`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/global-prediction-definitions", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/global-prediction-definitions", `{"definitions":[{"code":"global_champion","label":"Campeon","value_type":"team","enabled":true,"points_enabled":true,"prize_enabled":false,"points":10,"sort_order":1}]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/global-predictions", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/global-predictions/global_champion", `{"value_text":"team-colombia"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/global-results", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/global-results/global_champion", `{"value_text":"team-colombia"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/global-results/global_top_scorer/answers", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/global-results/global_top_scorer/aliases", `{"alias_values":["Mbappe"]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/global-prizes/preview", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/match-results/match-id", `{"home_score":2,"away_score":1,"result_status":"final"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/match-results/match-id/audit-logs", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/predictions/match-id", `{"home_score":2,"away_score":1}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions/summary", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions/statuses", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/ranking", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/ranking/user-id/points", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/standing-predictions/group-a", `{"team_ids":["team-mexico","team-canada"]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusOK)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/standing-predictions", "", map[string]string{"Authorization": "Bearer token"}, http.StatusOK)

	if registerInput.Username != "admin" || registerInput.Email != "admin@example.com" {
		t.Fatalf("register input not forwarded: %#v", registerInput)
	}
	if loginInput.Identifier != "admin@example.com" || loginInput.Password != "supersecret" {
		t.Fatalf("login input not forwarded: %#v", loginInput)
	}
	if profileToken != "token" {
		t.Fatalf("profile token = %q, want token", profileToken)
	}
	if updateProfileInput.Token != "token" || updateProfileInput.Name != "Admin PollaVAR" || updateProfileInput.Username != "admin_pollavar" || updateProfileInput.Email != "admin.pollavar@example.com" {
		t.Fatalf("update profile input = %#v", updateProfileInput)
	}
	if changePasswordInput.Token != "token" || changePasswordInput.CurrentPassword != "supersecret" || changePasswordInput.NewPassword != "newsecret" {
		t.Fatalf("change password input = %#v", changePasswordInput)
	}
	if requestPasswordResetInput.Identifier != "admin@example.com" {
		t.Fatalf("request password reset input = %#v", requestPasswordResetInput)
	}
	if resetPasswordInput.Token != "reset-token" || resetPasswordInput.NewPassword != "newsecret" {
		t.Fatalf("reset password input = %#v", resetPasswordInput)
	}
	if generateBracketInput.TournamentID != "tournament-id" || generateBracketInput.StageID != "round-2" || len(generateBracketInput.Slots) != 2 || len(generateBracketInput.SourceMatches) != 2 {
		t.Fatalf("generate bracket input not forwarded: %#v", generateBracketInput)
	}
	if createPoolInput.Name != "Mundial" || createPoolInput.CreatedByUserID != "user-id" || createPoolInput.PredictionCloseHoursBefore != 6 {
		t.Fatalf("create pool input not forwarded: %#v", createPoolInput)
	}
	if createPoolInput.Theme.DisplayName != "Oficina FC" || createPoolInput.Theme.LogoURL != "https://cdn.example.com/logo.png" {
		t.Fatalf("create pool theme input not forwarded: %#v", createPoolInput.Theme)
	}
	if listPoolsUserID != "user-id" {
		t.Fatalf("list pools user id = %q, want user-id", listPoolsUserID)
	}
	if getPoolID != "pool-id" || getPoolUserID != "user-id" {
		t.Fatalf("get pool input = %q/%q, want pool-id/user-id", getPoolID, getPoolUserID)
	}
	if joinPoolInput.InviteCode != "ABC123" || joinPoolInput.UserID != "user-id" {
		t.Fatalf("join pool input not forwarded: %#v", joinPoolInput)
	}
	if listScoringPoolID != "pool-id" || listScoringUserID != "user-id" {
		t.Fatalf("list scoring rules input = %q/%q, want pool-id/user-id", listScoringPoolID, listScoringUserID)
	}
	if updateScoringInput.PoolID != "pool-id" || updateScoringInput.UserID != "user-id" || len(updateScoringInput.Rules) != 2 {
		t.Fatalf("update scoring rules input not forwarded: %#v", updateScoringInput)
	}
	if updateScoringInput.Rules[0].Code != "exact_score" || updateScoringInput.Rules[0].Points != 7 || !updateScoringInput.Rules[0].Enabled {
		t.Fatalf("update scoring first rule not forwarded: %#v", updateScoringInput.Rules)
	}
	if updateScoringInput.Rules[1].Code != "match_result" || updateScoringInput.Rules[1].Points != 2 || updateScoringInput.Rules[1].Enabled {
		t.Fatalf("update scoring second rule not forwarded: %#v", updateScoringInput.Rules)
	}
	if updatePredictionSettingsInput.PoolID != "pool-id" ||
		updatePredictionSettingsInput.UserID != "user-id" ||
		updatePredictionSettingsInput.PredictionMode != "outcome" ||
		updatePredictionSettingsInput.MatchResultScoringMode != "cumulative" {
		t.Fatalf("update prediction settings input not forwarded: %#v", updatePredictionSettingsInput)
	}
	if updateThemeInput.PoolID != "pool-id" ||
		updateThemeInput.UserID != "user-id" ||
		updateThemeInput.Theme.DisplayName != "Mundialistas" ||
		updateThemeInput.Theme.LogoURL != "https://cdn.example.com/logo.png" ||
		updateThemeInput.Theme.BannerURL != "/assets/banner.png" ||
		updateThemeInput.Theme.PrimaryColor != "#007A3D" ||
		updateThemeInput.Theme.SecondaryColor != "#101828" ||
		updateThemeInput.Theme.AccentColor != "#C8A45D" {
		t.Fatalf("update theme input not forwarded: %#v", updateThemeInput)
	}
	if listPrizesPoolID != "pool-id" || listPrizesUserID != "user-id" {
		t.Fatalf("list prize rules input = %q/%q, want pool-id/user-id", listPrizesPoolID, listPrizesUserID)
	}
	if updatePrizesInput.PoolID != "pool-id" || updatePrizesInput.UserID != "user-id" || len(updatePrizesInput.Rules) != 2 {
		t.Fatalf("update prize rules input not forwarded: %#v", updatePrizesInput)
	}
	if updatePrizesInput.Rules[0].Position != 1 || updatePrizesInput.Rules[0].Percentage != 70 || updatePrizesInput.Rules[0].Description != "Primero" {
		t.Fatalf("update prize first rule not forwarded: %#v", updatePrizesInput.Rules)
	}
	if updatePrizesInput.Rules[1].Position != 2 || updatePrizesInput.Rules[1].Percentage != 30 || updatePrizesInput.Rules[1].Description != "Segundo" {
		t.Fatalf("update prize second rule not forwarded: %#v", updatePrizesInput.Rules)
	}
	if prizePreviewPoolID != "pool-id" || prizePreviewUserID != "user-id" {
		t.Fatalf("prize preview input = %q/%q, want pool-id/user-id", prizePreviewPoolID, prizePreviewUserID)
	}
	if listPaymentsPoolID != "pool-id" || listPaymentsUserID != "user-id" {
		t.Fatalf("list payments input = %q/%q, want pool-id/user-id", listPaymentsPoolID, listPaymentsUserID)
	}
	if upsertPaymentInput.PoolID != "pool-id" ||
		upsertPaymentInput.ActorUserID != "user-id" ||
		upsertPaymentInput.TargetUserID != "participant-id" ||
		upsertPaymentInput.AmountCents != 5000000 ||
		upsertPaymentInput.Currency != "COP" ||
		upsertPaymentInput.Method != "bank_transfer" ||
		upsertPaymentInput.Reference != "TRX-123" ||
		upsertPaymentInput.Status != "confirmed" {
		t.Fatalf("upsert payment input not forwarded: %#v", upsertPaymentInput)
	}
	if savePredictionInput.PoolID != "pool-id" || savePredictionInput.UserID != "user-id" || savePredictionInput.MatchID != "match-id" || savePredictionInput.HomeScore != 2 || savePredictionInput.AwayScore != 1 {
		t.Fatalf("save prediction input not forwarded: %#v", savePredictionInput)
	}
	if saveMatchResultInput.PoolID != "pool-id" || saveMatchResultInput.UserID != "user-id" || saveMatchResultInput.MatchID != "match-id" || saveMatchResultInput.HomeScore != 2 || saveMatchResultInput.AwayScore != 1 || saveMatchResultInput.ResultStatus != "final" {
		t.Fatalf("save match result input not forwarded: %#v", saveMatchResultInput)
	}
	if snapshotPoolID != "pool-id" || snapshotUserID != "user-id" || snapshotMatchID != "match-id" {
		t.Fatalf("snapshot input = %q/%q/%q, want pool-id/user-id/match-id", snapshotPoolID, snapshotUserID, snapshotMatchID)
	}
	if getSnapshotPoolID != "pool-id" || getSnapshotUserID != "user-id" || getSnapshotMatchID != "match-id" {
		t.Fatalf("get snapshot input = %q/%q/%q, want pool-id/user-id/match-id", getSnapshotPoolID, getSnapshotUserID, getSnapshotMatchID)
	}
	if auditPoolID != "pool-id" || auditUserID != "user-id" || auditMatchID != "match-id" {
		t.Fatalf("audit logs input = %q/%q/%q, want pool-id/user-id/match-id", auditPoolID, auditUserID, auditMatchID)
	}
	if listBonusesPoolID != "pool-id" || listBonusesUserID != "user-id" {
		t.Fatalf("list bonuses input = %q/%q, want pool-id/user-id", listBonusesPoolID, listBonusesUserID)
	}
	if saveBonusInput.PoolID != "pool-id" ||
		saveBonusInput.UserID != "user-id" ||
		saveBonusInput.MatchID != "match-id" ||
		!saveBonusInput.Enabled ||
		saveBonusInput.Outcome != "away" ||
		saveBonusInput.HomeProbability == nil ||
		*saveBonusInput.HomeProbability != 70.5 ||
		saveBonusInput.DrawProbability == nil ||
		*saveBonusInput.DrawProbability != 20 ||
		saveBonusInput.AwayProbability == nil ||
		*saveBonusInput.AwayProbability != 9.5 {
		t.Fatalf("save bonus input not forwarded: %#v", saveBonusInput)
	}
	if listOverridesPoolID != "pool-id" || listOverridesUserID != "user-id" {
		t.Fatalf("list overrides input = %q/%q, want pool-id/user-id", listOverridesPoolID, listOverridesUserID)
	}
	if updateOverridesInput.PoolID != "pool-id" ||
		updateOverridesInput.UserID != "user-id" ||
		len(updateOverridesInput.Overrides) != 1 ||
		updateOverridesInput.Overrides[0].ScopeType != "stage" ||
		updateOverridesInput.Overrides[0].StageID != "stage-id" ||
		updateOverridesInput.Overrides[0].PredictionMode == nil ||
		*updateOverridesInput.Overrides[0].PredictionMode != "outcome" ||
		updateOverridesInput.Overrides[0].MatchResultScoringMode == nil ||
		*updateOverridesInput.Overrides[0].MatchResultScoringMode != "cumulative" ||
		updateOverridesInput.Overrides[0].UnderdogBonusEnabled == nil ||
		!*updateOverridesInput.Overrides[0].UnderdogBonusEnabled ||
		updateOverridesInput.Overrides[0].UnderdogBonusPoints == nil ||
		*updateOverridesInput.Overrides[0].UnderdogBonusPoints != 5 {
		t.Fatalf("update overrides input not forwarded: %#v", updateOverridesInput)
	}
	if effectiveSettingsPoolID != "pool-id" || effectiveSettingsUserID != "user-id" {
		t.Fatalf("effective settings input = %q/%q, want pool-id/user-id", effectiveSettingsPoolID, effectiveSettingsUserID)
	}
	if listGlobalTemplatesPoolID != "pool-id" || listGlobalTemplatesUserID != "user-id" {
		t.Fatalf("list global templates input = %q/%q, want pool-id/user-id", listGlobalTemplatesPoolID, listGlobalTemplatesUserID)
	}
	if saveGlobalTemplateInput.PoolID != "pool-id" ||
		saveGlobalTemplateInput.UserID != "user-id" ||
		saveGlobalTemplateInput.Code != "global_best_defense" ||
		saveGlobalTemplateInput.Label != "Valla menos vencida" ||
		saveGlobalTemplateInput.ValueType != "team" ||
		saveGlobalTemplateInput.Sport != "football" ||
		saveGlobalTemplateInput.Category != "teams" ||
		saveGlobalTemplateInput.ResolutionMode != "manual" ||
		!saveGlobalTemplateInput.Enabled ||
		!saveGlobalTemplateInput.PointsEnabled ||
		saveGlobalTemplateInput.PrizeEnabled ||
		saveGlobalTemplateInput.Points != 4 ||
		saveGlobalTemplateInput.SortOrder != 65 ||
		saveGlobalTemplateInput.DefaultEnabled {
		t.Fatalf("save global template input not forwarded: %#v", saveGlobalTemplateInput)
	}
	if listGlobalDefinitionsPoolID != "pool-id" || listGlobalDefinitionsUserID != "user-id" {
		t.Fatalf("list global definitions input = %q/%q, want pool-id/user-id", listGlobalDefinitionsPoolID, listGlobalDefinitionsUserID)
	}
	if updateGlobalDefinitionsInput.PoolID != "pool-id" || updateGlobalDefinitionsInput.UserID != "user-id" || len(updateGlobalDefinitionsInput.Definitions) != 1 {
		t.Fatalf("update global definitions input not forwarded: %#v", updateGlobalDefinitionsInput)
	}
	if updateGlobalDefinitionsInput.Definitions[0].Code != "global_champion" ||
		updateGlobalDefinitionsInput.Definitions[0].Label != "Campeon" ||
		updateGlobalDefinitionsInput.Definitions[0].ValueType != "team" ||
		!updateGlobalDefinitionsInput.Definitions[0].Enabled ||
		!updateGlobalDefinitionsInput.Definitions[0].PointsEnabled ||
		updateGlobalDefinitionsInput.Definitions[0].PrizeEnabled ||
		updateGlobalDefinitionsInput.Definitions[0].Points != 10 {
		t.Fatalf("update global definition not forwarded: %#v", updateGlobalDefinitionsInput.Definitions)
	}
	if listGlobalPredictionsPoolID != "pool-id" || listGlobalPredictionsUserID != "user-id" {
		t.Fatalf("list global predictions input = %q/%q, want pool-id/user-id", listGlobalPredictionsPoolID, listGlobalPredictionsUserID)
	}
	if saveGlobalPredictionInput.PoolID != "pool-id" ||
		saveGlobalPredictionInput.UserID != "user-id" ||
		saveGlobalPredictionInput.DefinitionCode != "global_champion" ||
		saveGlobalPredictionInput.ValueText != "team-colombia" {
		t.Fatalf("save global prediction input not forwarded: %#v", saveGlobalPredictionInput)
	}
	if listGlobalResultsPoolID != "pool-id" || listGlobalResultsUserID != "user-id" {
		t.Fatalf("list global results input = %q/%q, want pool-id/user-id", listGlobalResultsPoolID, listGlobalResultsUserID)
	}
	if saveGlobalResultInput.PoolID != "pool-id" ||
		saveGlobalResultInput.UserID != "user-id" ||
		saveGlobalResultInput.DefinitionCode != "global_champion" ||
		saveGlobalResultInput.ValueText != "team-colombia" {
		t.Fatalf("save global result input not forwarded: %#v", saveGlobalResultInput)
	}
	if answerSummaryPoolID != "pool-id" ||
		answerSummaryUserID != "user-id" ||
		answerSummaryDefinitionCode != "global_top_scorer" {
		t.Fatalf("answer summary input = %q/%q/%q, want pool-id/user-id/global_top_scorer", answerSummaryPoolID, answerSummaryUserID, answerSummaryDefinitionCode)
	}
	if updateGlobalAliasesInput.PoolID != "pool-id" ||
		updateGlobalAliasesInput.UserID != "user-id" ||
		updateGlobalAliasesInput.DefinitionCode != "global_top_scorer" ||
		len(updateGlobalAliasesInput.AliasValues) != 1 ||
		updateGlobalAliasesInput.AliasValues[0] != "Mbappe" {
		t.Fatalf("update global aliases input not forwarded: %#v", updateGlobalAliasesInput)
	}
	if globalPrizePreviewPoolID != "pool-id" || globalPrizePreviewUserID != "user-id" {
		t.Fatalf("global prize preview input = %q/%q, want pool-id/user-id", globalPrizePreviewPoolID, globalPrizePreviewUserID)
	}
	if listPredictionsPoolID != "pool-id" || listPredictionsUserID != "user-id" {
		t.Fatalf("list predictions input = %q/%q, want pool-id/user-id", listPredictionsPoolID, listPredictionsUserID)
	}
	if summaryPoolID != "pool-id" || summaryUserID != "user-id" {
		t.Fatalf("prediction summary input = %q/%q, want pool-id/user-id", summaryPoolID, summaryUserID)
	}
	if statusesPoolID != "pool-id" || statusesUserID != "user-id" {
		t.Fatalf("prediction statuses input = %q/%q, want pool-id/user-id", statusesPoolID, statusesUserID)
	}
	if rankingPoolID != "pool-id" || rankingUserID != "user-id" {
		t.Fatalf("ranking input = %q/%q, want pool-id/user-id", rankingPoolID, rankingUserID)
	}
	if pointDetailsPoolID != "pool-id" || pointDetailsUserID != "user-id" || pointDetailsTargetUserID != "user-id" {
		t.Fatalf("point details input = %q/%q/%q, want pool-id/user-id/user-id", pointDetailsPoolID, pointDetailsUserID, pointDetailsTargetUserID)
	}
	if saveStandingPredictionInput.PoolID != "pool-id" || saveStandingPredictionInput.UserID != "user-id" || saveStandingPredictionInput.GroupID != "group-a" {
		t.Fatalf("save standing prediction input not forwarded: %#v", saveStandingPredictionInput)
	}
	if len(saveStandingPredictionInput.TeamIDs) != 2 || saveStandingPredictionInput.TeamIDs[0] != "team-mexico" || saveStandingPredictionInput.TeamIDs[1] != "team-canada" {
		t.Fatalf("save standing prediction teams not forwarded: %#v", saveStandingPredictionInput.TeamIDs)
	}
	if listStandingPredictionsPoolID != "pool-id" || listStandingPredictionsUserID != "user-id" {
		t.Fatalf("list standing predictions input = %q/%q, want pool-id/user-id", listStandingPredictionsPoolID, listStandingPredictionsUserID)
	}
}

func TestAPIListPredictionStatusesMapsResponse(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		profile: func(_ context.Context, token string) (domain.User, error) {
			if token != "token" {
				t.Fatalf("profile token = %q, want token", token)
			}
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{}, predictionUseCaseStub{
		statuses: func(_ context.Context, poolID string, userID string) ([]domain.PredictionMatchStatus, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("statuses input = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return []domain.PredictionMatchStatus{testPredictionMatchStatus(now)}, nil
		},
	})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/pools/pool-id/predictions/statuses", nil)
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var payload struct {
		Data []predictionMatchStatusResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid statuses response json: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("statuses length = %d, want 1", len(payload.Data))
	}
	status := payload.Data[0]
	if status.MatchID != "match-id" ||
		status.PredictionID != "prediction-id" ||
		status.Status != "scored" ||
		!status.HasPrediction ||
		!status.Closed ||
		!status.HasOfficialResult ||
		!status.Scored ||
		status.Points != 5 {
		t.Fatalf("unexpected status payload: %#v", status)
	}
	if status.OfficialResult == nil ||
		status.OfficialResult.PoolID != "pool-id" ||
		status.OfficialResult.MatchID != "match-id" ||
		status.OfficialResult.HomeScore != 2 ||
		status.OfficialResult.AwayScore != 1 ||
		status.OfficialResult.ResultStatus != "final" ||
		!status.OfficialResult.RecordedAt.Equal(now) {
		t.Fatalf("unexpected official result payload: %#v", status.OfficialResult)
	}
}

func TestAPIListScoringRulesMapsResponse(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		profile: func(_ context.Context, token string) (domain.User, error) {
			if token != "token" {
				t.Fatalf("profile token = %q, want token", token)
			}
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{
		listScoring: func(_ context.Context, poolID string, userID string) ([]domain.ScoringRule, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("scoring rules input = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return testScoringRules(), nil
		},
	}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/pools/pool-id/scoring-rules", nil)
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var payload struct {
		Data []scoringRuleResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid scoring rules response json: %v", err)
	}
	if len(payload.Data) != 2 ||
		payload.Data[0].Code != domain.ScoringRuleExactScore ||
		payload.Data[0].Points != 5 ||
		!payload.Data[0].Enabled ||
		payload.Data[1].Code != domain.ScoringRuleMatchResult ||
		payload.Data[1].Points != 3 ||
		!payload.Data[1].Enabled {
		t.Fatalf("unexpected scoring rules payload: %#v", payload.Data)
	}
}

func TestAPIListPaymentsMapsResponse(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		profile: func(_ context.Context, token string) (domain.User, error) {
			if token != "token" {
				t.Fatalf("profile token = %q, want token", token)
			}
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{
		listPayments: func(_ context.Context, poolID string, userID string) (domain.PaymentCollection, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("payments input = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return testPaymentCollection(now), nil
		},
	}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/pools/pool-id/payments", nil)
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var payload struct {
		Data paymentCollectionResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid payments response json: %v", err)
	}
	if payload.Data.PoolID != "pool-id" || payload.Data.Currency != "COP" || payload.Data.ConfirmedTotalCents != 5000000 || len(payload.Data.Payments) != 1 {
		t.Fatalf("unexpected payment collection payload: %#v", payload.Data)
	}
	payment := payload.Data.Payments[0]
	if payment.ID != "payment-id" ||
		payment.UserID != "participant-id" ||
		payment.AmountCents != 5000000 ||
		payment.PaymentMethod != "bank_transfer" ||
		payment.Status != "confirmed" ||
		payment.ConfirmedBy != "user-id" ||
		payment.ConfirmedAt == nil ||
		!payment.ConfirmedAt.Equal(now) {
		t.Fatalf("unexpected payment payload: %#v", payment)
	}
}

func TestAPIPrizePreviewMapsResponse(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		profile: func(_ context.Context, token string) (domain.User, error) {
			if token != "token" {
				t.Fatalf("profile token = %q, want token", token)
			}
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{
		prizePreview: func(_ context.Context, poolID string, userID string) (domain.PrizePreview, error) {
			if poolID != "pool-id" || userID != "user-id" {
				t.Fatalf("prize preview input = %q/%q, want pool-id/user-id", poolID, userID)
			}
			return testPrizePreview(now), nil
		},
	}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/pools/pool-id/prizes/preview", nil)
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var payload struct {
		Data prizePreviewResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid prize preview response json: %v", err)
	}
	if payload.Data.PoolID != "pool-id" || payload.Data.Currency != "COP" || payload.Data.ConfirmedTotalCents != 10000000 {
		t.Fatalf("unexpected prize preview payload: %#v", payload.Data)
	}
	if payload.Data.RankingTiePolicy != domain.RankingTiePolicySplitEqual {
		t.Fatalf("ranking tie policy = %q, want %q", payload.Data.RankingTiePolicy, domain.RankingTiePolicySplitEqual)
	}
	if len(payload.Data.Rules) != 2 || payload.Data.Rules[0].Position != 1 || payload.Data.Rules[0].Percentage != 70 || !payload.Data.Rules[0].CreatedAt.Equal(now) {
		t.Fatalf("unexpected prize rules payload: %#v", payload.Data.Rules)
	}
	if len(payload.Data.Payouts) != 2 || payload.Data.Payouts[0].EstimatedAmountCents != 7000000 || payload.Data.Payouts[1].EstimatedAmountCents != 3000000 {
		t.Fatalf("unexpected prize payouts payload: %#v", payload.Data.Payouts)
	}
}

func TestAPIUpdateRankingTiePolicy(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	var received ports.UpdateRankingTiePolicyInput
	handler := NewAPI(config.Config{AppEnv: "test"}, authUseCaseStub{
		profile: func(_ context.Context, token string) (domain.User, error) {
			if token != "token" {
				t.Fatalf("profile token = %q, want token", token)
			}
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{
		updateTiePolicy: func(_ context.Context, input ports.UpdateRankingTiePolicyInput) (domain.Pool, error) {
			received = input
			return domain.Pool{
				ID:                     input.PoolID,
				RankingTiePolicy:       input.Policy,
				CurrentUserRole:        domain.PoolParticipantRoleAdmin,
				MatchResultScoringMode: domain.DefaultMatchResultScoringMode(),
				PredictionMode:         domain.DefaultPredictionMode(),
				CreatedAt:              now,
				UpdatedAt:              now,
			}, nil
		},
	}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodPut, "/api/v1/pools/pool-id/ranking-tie-policy", strings.NewReader(`{"policy":"manual"}`))
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if received.PoolID != "pool-id" || received.UserID != "user-id" || received.Policy != domain.RankingTiePolicyManual {
		t.Fatalf("unexpected update ranking tie policy input: %#v", received)
	}
	var payload struct {
		Data poolResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid pool response json: %v", err)
	}
	if payload.Data.RankingTiePolicy != domain.RankingTiePolicyManual {
		t.Fatalf("ranking tie policy = %q, want %q", payload.Data.RankingTiePolicy, domain.RankingTiePolicyManual)
	}
}

func TestAPIGenerateKnockoutBracket(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testAdminUser(now), nil
		},
	}, tournamentUseCaseStub{
		generateBracket: func(_ context.Context, input ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
			if input.TournamentID != "tournament-id" || input.StageName != "Round 2" || input.RulePriorityStart != 7 {
				t.Fatalf("unexpected generate bracket input: %#v", input)
			}
			if len(input.Slots) != 2 || input.Slots[0].Type != domain.MatchSlotRankingTopN || input.Slots[0].Label != "Seed #1" {
				t.Fatalf("unexpected slot input: %#v", input.Slots)
			}
			if len(input.SourceMatches) != 2 || input.SourceMatches[0].AwaySlotConfig.Type != domain.MatchSlotBye {
				t.Fatalf("unexpected source match slot input: %#v", input.SourceMatches)
			}
			return testGeneratedBracket(), nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", strings.NewReader(`{"stage_id":"round-2","stage_name":"Round 2","match_id_prefix":"round-2-match","match_number_start":3,"slots":[{"type":"ranking_top_n","source_id":"league-top","rank":1,"label":"Seed #1"},{"type":"ranking_top_n","source_id":"league-top","rank":2,"label":"Seed #2"}],"from_stage_id":"round-1","from_stage_name":"Round 1","rule_id_prefix":"round-1-winner","rule_priority_start":7,"source_matches":[{"id":"source-1","match_number":1,"home_slot_config":{"type":"ranking_top_n","source_id":"league-top","rank":1,"label":"Seed #1"},"away_slot_config":{"type":"bye","source_id":"bye-1","rank":1,"label":"BYE"}},{"id":"source-2","match_number":2}]}`))
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	var payload struct {
		Data generatedBracketResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid generated bracket response json: %v", err)
	}
	if len(payload.Data.Matches) != 1 || payload.Data.Matches[0].ID != "generated-match-id" {
		t.Fatalf("unexpected generated matches payload: %#v", payload.Data.Matches)
	}
	if len(payload.Data.AdvancementRules) != 1 || payload.Data.AdvancementRules[0].TargetMatchID != "generated-match-id" {
		t.Fatalf("unexpected generated rules payload: %#v", payload.Data.AdvancementRules)
	}
}

func TestAPIUpdateTournamentTiebreakers(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testAdminUser(now), nil
		},
	}, tournamentUseCaseStub{
		updateTie: func(_ context.Context, input ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
			if input.TournamentID != "tournament-id" {
				t.Fatalf("unexpected tournament id: %s", input.TournamentID)
			}
			if len(input.Tiebreakers) != 3 || input.Tiebreakers[1] != domain.AdvancementTiebreakerGoalsFor {
				t.Fatalf("unexpected tiebreakers: %#v", input.Tiebreakers)
			}
			tournament := testTournament(now)
			tournament.Tiebreakers = input.Tiebreakers
			return tournament, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", strings.NewReader(`{"tiebreakers":["points","goals_for","goal_difference"]}`))
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var payload struct {
		Data tournamentResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid tournament response json: %v", err)
	}
	if len(payload.Data.Tiebreakers) != 3 || payload.Data.Tiebreakers[1] != "goals_for" {
		t.Fatalf("unexpected tiebreakers response: %#v", payload.Data.Tiebreakers)
	}
}

func TestAPIUpdateMatchSlotOverride(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testAdminUser(now), nil
		},
	}, tournamentUseCaseStub{
		updateSlots: func(_ context.Context, input ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error) {
			if input.TournamentID != "tournament-id" || input.MatchID != "semi-2" {
				t.Fatalf("unexpected slot override target: %#v", input)
			}
			if input.HomeTeamID != "team-a" || input.AwayTeamID != "team-z" || input.ActorUserID == "" || input.Reason != "manual bracket correction" {
				t.Fatalf("unexpected slot override payload: %#v", input)
			}
			tournament := testTournament(now)
			tournament.Matches = []domain.Match{
				{
					ID:        "semi-1",
					StageID:   "semifinals",
					StageName: "Semifinals",
					StageType: domain.StageTypeKnockout,
					HomeTeam:  domain.Team{},
					AwayTeam:  domain.Team{ID: "team-y", Name: "Team Y"},
				},
				{
					ID:        "semi-2",
					StageID:   "semifinals",
					StageName: "Semifinals",
					StageType: domain.StageTypeKnockout,
					HomeTeam:  domain.Team{ID: input.HomeTeamID, Name: "Team A"},
					AwayTeam:  domain.Team{ID: input.AwayTeamID, Name: "Team Z"},
				},
			}
			return tournament, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodPut, "/api/v1/tournaments/tournament-id/matches/semi-2/slots", strings.NewReader(`{"home_team_id":"team-a","away_team_id":"team-z","reason":"manual bracket correction"}`))
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var payload struct {
		Data tournamentResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid tournament response json: %v", err)
	}
	if len(payload.Data.Matches) != 2 || payload.Data.Matches[1].HomeTeam.ID != "team-a" || payload.Data.Matches[0].HomeTeam != nil {
		t.Fatalf("unexpected slot override response: %#v", payload.Data.Matches)
	}
}

func TestAPIGenerateKnockoutBracketErrors(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	unauthorizedHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return domain.User{}, domain.ErrUnauthorized
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, unauthorizedHandler, http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", `{"stage_id":"round-2"}`, nil, http.StatusUnauthorized)

	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testAdminUser(now), nil
		},
	}, tournamentUseCaseStub{
		generateBracket: func(context.Context, ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
			return ports.GeneratedBracket{}, domain.ErrInvalidInput
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})

	assertStatus(t, handler, http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", `{`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", `{"stage_id":"round-2"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)

	forbiddenHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{
		generateBracket: func(context.Context, ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
			t.Fatal("GenerateKnockoutBracket should not be called for non admin users")
			return ports.GeneratedBracket{}, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, forbiddenHandler, http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", `{"stage_id":"round-2"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusForbidden)

	globalPoolAdminHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			user := testUser(now)
			user.Role = domain.UserRole("pool_admin")
			return user, nil
		},
	}, tournamentUseCaseStub{
		generateBracket: func(context.Context, ports.GenerateKnockoutBracketInput) (ports.GeneratedBracket, error) {
			t.Fatal("GenerateKnockoutBracket should not be called for global pool_admin users")
			return ports.GeneratedBracket{}, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, globalPoolAdminHandler, http.MethodPost, "/api/v1/tournaments/tournament-id/brackets/generate", `{"stage_id":"round-2"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusForbidden)
}

func TestAPIUpdateTournamentTiebreakersErrors(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	unauthorizedHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return domain.User{}, domain.ErrUnauthorized
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, unauthorizedHandler, http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", `{"tiebreakers":["points"]}`, nil, http.StatusUnauthorized)

	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testAdminUser(now), nil
		},
	}, tournamentUseCaseStub{
		updateTie: func(context.Context, ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
			return domain.Tournament{}, domain.ErrInvalidInput
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})

	assertStatus(t, handler, http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", `{`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", `{"tiebreakers":[]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)

	forbiddenHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{
		updateTie: func(context.Context, ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
			t.Fatal("UpdateTournamentTiebreakers should not be called for non admin users")
			return domain.Tournament{}, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, forbiddenHandler, http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", `{"tiebreakers":["points"]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusForbidden)

	globalPoolAdminHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			user := testUser(now)
			user.Role = domain.UserRole("pool_admin")
			return user, nil
		},
	}, tournamentUseCaseStub{
		updateTie: func(context.Context, ports.UpdateTournamentTiebreakersInput) (domain.Tournament, error) {
			t.Fatal("UpdateTournamentTiebreakers should not be called for global pool_admin users")
			return domain.Tournament{}, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, globalPoolAdminHandler, http.MethodPut, "/api/v1/tournaments/tournament-id/tiebreakers", `{"tiebreakers":["points"]}`, map[string]string{"Authorization": "Bearer token"}, http.StatusForbidden)
}

func TestAPIUpdateMatchSlotOverrideErrors(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	unauthorizedHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return domain.User{}, domain.ErrUnauthorized
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, unauthorizedHandler, http.MethodPut, "/api/v1/tournaments/tournament-id/matches/semi-2/slots", `{"reason":"manual"}`, nil, http.StatusUnauthorized)

	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testAdminUser(now), nil
		},
	}, tournamentUseCaseStub{
		updateSlots: func(context.Context, ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error) {
			return domain.Tournament{}, domain.ErrInvalidInput
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})

	assertStatus(t, handler, http.MethodPut, "/api/v1/tournaments/tournament-id/matches/semi-2/slots", `{`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/tournaments/tournament-id/matches/semi-2/slots", `{"reason":""}`, map[string]string{"Authorization": "Bearer token"}, http.StatusBadRequest)

	forbiddenHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{
		updateSlots: func(context.Context, ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error) {
			t.Fatal("UpdateMatchSlotOverride should not be called for non admin users")
			return domain.Tournament{}, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, forbiddenHandler, http.MethodPut, "/api/v1/tournaments/tournament-id/matches/semi-2/slots", `{"reason":"manual"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusForbidden)

	globalPoolAdminHandler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(context.Context, string) (domain.User, error) {
			user := testUser(now)
			user.Role = domain.UserRole("pool_admin")
			return user, nil
		},
	}, tournamentUseCaseStub{
		updateSlots: func(context.Context, ports.UpdateMatchSlotOverrideInput) (domain.Tournament, error) {
			t.Fatal("UpdateMatchSlotOverride should not be called for global pool_admin users")
			return domain.Tournament{}, nil
		},
	}, poolUseCaseStub{}, predictionUseCaseStub{})
	assertStatus(t, globalPoolAdminHandler, http.MethodPut, "/api/v1/tournaments/tournament-id/matches/semi-2/slots", `{"reason":"manual"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusForbidden)
}

func TestAPIAdministrativePoolEndpointsMapForbidden(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	headers := map[string]string{"Authorization": "Bearer token"}

	cases := []struct {
		name        string
		method      string
		path        string
		body        string
		pools       poolUseCaseStub
		predictions predictionUseCaseStub
	}{
		{
			name:   "update payment",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/payments/participant-id",
			body:   `{"amount_cents":5000000,"currency":"COP","payment_method":"bank_transfer","reference":"TRX-1","status":"confirmed"}`,
			pools: poolUseCaseStub{
				upsertPayment: func(context.Context, ports.UpsertPoolPaymentInput) (domain.Payment, error) {
					return domain.Payment{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update prize rules",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/prize-rules",
			body:   `{"rules":[{"position":1,"percentage":100,"description":"Ganador"}]}`,
			pools: poolUseCaseStub{
				updatePrizes: func(context.Context, ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update scoring rules",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/scoring-rules",
			body:   `{"rules":[{"code":"exact_score","points":7,"enabled":true}]}`,
			pools: poolUseCaseStub{
				updateScoring: func(context.Context, ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update prediction settings",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/prediction-settings",
			body:   `{"prediction_mode":"outcome","match_result_scoring_mode":"cumulative"}`,
			pools: poolUseCaseStub{
				updateSettings: func(context.Context, ports.UpdatePredictionSettingsInput) (domain.Pool, error) {
					return domain.Pool{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update theme",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/theme",
			body:   `{"display_name":"Mundialistas","logo_url":"https://cdn.example.com/logo.png","banner_url":"/assets/banner.png","primary_color":"#007A3D","secondary_color":"#101828","accent_color":"#C8A45D"}`,
			pools: poolUseCaseStub{
				updateTheme: func(context.Context, ports.UpdatePoolThemeInput) (domain.Pool, error) {
					return domain.Pool{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update ranking tie policy",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/ranking-tie-policy",
			body:   `{"policy":"manual"}`,
			pools: poolUseCaseStub{
				updateTiePolicy: func(context.Context, ports.UpdateRankingTiePolicyInput) (domain.Pool, error) {
					return domain.Pool{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update ranking tiebreakers",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/ranking-tiebreakers",
			body:   `{"tiebreakers":[{"code":"exact_score","enabled":true}]}`,
			pools: poolUseCaseStub{
				updateTiebreakers: func(context.Context, ports.UpdateRankingTiebreakersInput) ([]domain.RankingTiebreaker, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update manual tiebreakers",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/ranking-manual-tiebreakers",
			body:   `{"reason":"Decision auditada","decisions":[{"user_id":"participant-id"}]}`,
			pools: poolUseCaseStub{
				updateManualTies: func(context.Context, ports.UpdateRankingManualTiebreakersInput) ([]domain.RankingManualTiebreaker, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
		{
			name:   "generate prediction snapshot",
			method: http.MethodPost,
			path:   "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot",
			predictions: predictionUseCaseStub{
				snapshot: func(context.Context, string, string, string) (domain.PredictionSnapshot, error) {
					return domain.PredictionSnapshot{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "save underdog bonus",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/underdog-bonuses/match-id",
			body:   `{"enabled":true,"outcome":"away","home_probability":70.5,"draw_probability":20,"away_probability":9.5}`,
			predictions: predictionUseCaseStub{
				saveBonus: func(context.Context, ports.SaveMatchUnderdogBonusInput) (domain.MatchUnderdogBonus, error) {
					return domain.MatchUnderdogBonus{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update prediction settings overrides",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/prediction-settings-overrides",
			body:   `{"overrides":[{"scope_type":"stage","stage_id":"stage-id","prediction_mode":"outcome","match_result_scoring_mode":"cumulative","underdog_bonus_enabled":true,"underdog_bonus_points":5}]}`,
			predictions: predictionUseCaseStub{
				updateOverrides: func(context.Context, ports.UpdatePredictionSettingsOverridesInput) ([]domain.PredictionSettingsOverride, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
		{
			name:   "save global prediction template",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/global-prediction-templates/global_best_defense",
			body:   `{"label":"Valla menos vencida","value_type":"team","sport":"football","category":"teams","resolution_mode":"manual","enabled":true,"points_enabled":true,"prize_enabled":false,"points":4,"sort_order":65,"default_enabled":false}`,
			predictions: predictionUseCaseStub{
				saveGlobalTemplate: func(context.Context, ports.GlobalPredictionTemplateInput) (domain.GlobalPredictionTemplate, error) {
					return domain.GlobalPredictionTemplate{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update global prediction definitions",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/global-prediction-definitions",
			body:   `{"definitions":[{"code":"global_champion","label":"Campeon","value_type":"team","enabled":true,"points_enabled":true,"prize_enabled":false,"points":10,"sort_order":1}]}`,
			predictions: predictionUseCaseStub{
				updateGlobalDefs: func(context.Context, ports.UpdateGlobalPredictionDefinitionsInput) ([]domain.GlobalPredictionDefinition, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
		{
			name:   "save global result",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/global-results/global_champion",
			body:   `{"value_text":"Colombia"}`,
			predictions: predictionUseCaseStub{
				saveGlobalResult: func(context.Context, ports.SaveGlobalPredictionResultInput) (domain.GlobalPredictionResult, error) {
					return domain.GlobalPredictionResult{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "update global aliases",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/global-results/global_top_scorer/aliases",
			body:   `{"alias_values":["Mbappe"]}`,
			predictions: predictionUseCaseStub{
				updateGlobalAliases: func(context.Context, ports.UpdateGlobalPredictionAliasesInput) (domain.GlobalPredictionAnswerSummary, error) {
					return domain.GlobalPredictionAnswerSummary{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "save match result",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/match-results/match-id",
			body:   `{"home_score":2,"away_score":1,"result_status":"final"}`,
			predictions: predictionUseCaseStub{
				saveResult: func(context.Context, ports.SaveMatchResultInput) (domain.MatchResult, error) {
					return domain.MatchResult{}, domain.ErrForbidden
				},
			},
		},
		{
			name:   "replace official standings",
			method: http.MethodPut,
			path:   "/api/v1/pools/pool-id/official-standings",
			body:   `{"stage_id":"group-stage","group_id":"group-a","reason":"Ajuste oficial","standings":[{"team_id":"team-a","position":1},{"team_id":"team-b","position":2}]}`,
			predictions: predictionUseCaseStub{
				replaceOfficial: func(context.Context, ports.ReplaceOfficialStandingsInput) ([]domain.OfficialStanding, error) {
					return nil, domain.ErrForbidden
				},
			},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewAPI(config.Config{}, authUseCaseStub{
				profile: func(context.Context, string) (domain.User, error) {
					return testUser(now), nil
				},
			}, tournamentUseCaseStub{}, tt.pools, tt.predictions)

			assertStatus(t, handler, tt.method, tt.path, tt.body, headers, http.StatusForbidden)
		})
	}
}

func TestAPIPendingPasswordChangeBlocksProtectedRoutes(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	changePasswordCalled := false
	user := testAdminUser(now)
	user.MustChangePassword = true

	handler := NewAPI(config.Config{}, authUseCaseStub{
		profile: func(_ context.Context, token string) (domain.User, error) {
			if token != "token" {
				t.Fatalf("profile token = %q, want token", token)
			}
			return user, nil
		},
		changePassword: func(context.Context, ports.ChangePasswordInput) error {
			changePasswordCalled = true
			return nil
		},
	}, tournamentUseCaseStub{}, poolUseCaseStub{
		list: func(context.Context, string) ([]domain.Pool, error) {
			t.Fatal("ListPools should not be called while password change is pending")
			return nil, nil
		},
	}, predictionUseCaseStub{})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/pools", nil)
	request.Header.Set("Authorization", "Bearer token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("GET /api/v1/pools status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
	assertErrorCode(t, recorder.Body.String(), "password_change_required")

	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password", `{"current_password":"Superadmin123!","new_password":"Another123!"}`, map[string]string{"Authorization": "Bearer token"}, http.StatusNoContent)
	if !changePasswordCalled {
		t.Fatal("ChangePassword should be allowed while password change is pending")
	}
}

func TestAPIErrorRoutes(t *testing.T) {
	handler := NewAPI(config.Config{}, authUseCaseStub{
		register: func(context.Context, ports.RegisterUserInput) (ports.AuthResult, error) {
			return ports.AuthResult{}, domain.ErrInvalidInput
		},
		login: func(context.Context, ports.LoginInput) (ports.AuthResult, error) {
			return ports.AuthResult{}, domain.ErrInvalidCredentials
		},
		profile: func(context.Context, string) (domain.User, error) {
			return domain.User{}, domain.ErrUnauthorized
		},
		updateProfile: func(context.Context, ports.UpdateProfileInput) (domain.User, error) {
			return domain.User{}, domain.ErrUnauthorized
		},
		changePassword: func(context.Context, ports.ChangePasswordInput) error {
			return domain.ErrUnauthorized
		},
		requestReset: func(context.Context, ports.RequestPasswordResetInput) error {
			return domain.ErrInvalidInput
		},
		resetPassword: func(context.Context, ports.ResetPasswordInput) error {
			return domain.ErrInvalidCredentials
		},
	}, tournamentUseCaseStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return nil, errors.New("list failed")
		},
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug == "missing" {
				return domain.Tournament{}, domain.ErrTournamentNotFound
			}
			return domain.Tournament{}, errors.New("get failed")
		},
	}, poolUseCaseStub{
		create: func(context.Context, ports.CreatePoolInput) (domain.Pool, error) {
			return domain.Pool{}, domain.ErrInvalidInput
		},
		list: func(context.Context, string) ([]domain.Pool, error) {
			return nil, errors.New("list pools failed")
		},
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{}, domain.ErrPoolNotFound
		},
		join: func(context.Context, ports.JoinPoolInput) (ports.JoinPoolResult, error) {
			return ports.JoinPoolResult{}, domain.ErrPoolNotFound
		},
		listScoring: func(context.Context, string, string) ([]domain.ScoringRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		updateScoring: func(context.Context, ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		updateSettings: func(context.Context, ports.UpdatePredictionSettingsInput) (domain.Pool, error) {
			return domain.Pool{}, domain.ErrPoolNotFound
		},
		listPrizes: func(context.Context, string, string) ([]domain.PrizeRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		updatePrizes: func(context.Context, ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		prizePreview: func(context.Context, string, string) (domain.PrizePreview, error) {
			return domain.PrizePreview{}, domain.ErrPoolNotFound
		},
		listPayments: func(context.Context, string, string) (domain.PaymentCollection, error) {
			return domain.PaymentCollection{}, domain.ErrPoolNotFound
		},
		upsertPayment: func(context.Context, ports.UpsertPoolPaymentInput) (domain.Payment, error) {
			return domain.Payment{}, domain.ErrUserNotFound
		},
	}, predictionUseCaseStub{
		save: func(context.Context, ports.SaveMatchPredictionInput) (domain.Prediction, error) {
			return domain.Prediction{}, domain.ErrUnauthorized
		},
		snapshot: func(context.Context, string, string, string) (domain.PredictionSnapshot, error) {
			return domain.PredictionSnapshot{}, domain.ErrUnauthorized
		},
		getSnapshot: func(context.Context, string, string, string) (domain.PredictionSnapshot, error) {
			return domain.PredictionSnapshot{}, domain.ErrUnauthorized
		},
		auditLogs: func(context.Context, string, string, string) ([]domain.MatchResultAuditLog, error) {
			return nil, domain.ErrUnauthorized
		},
		list: func(context.Context, string, string) ([]domain.Prediction, error) {
			return nil, domain.ErrUnauthorized
		},
		summary: func(context.Context, string, string) (domain.PredictionSummary, error) {
			return domain.PredictionSummary{}, domain.ErrUnauthorized
		},
		statuses: func(context.Context, string, string) ([]domain.PredictionMatchStatus, error) {
			return nil, domain.ErrUnauthorized
		},
		saveStanding: func(context.Context, ports.SaveStandingPredictionInput) (domain.StandingPrediction, error) {
			return domain.StandingPrediction{}, domain.ErrUnauthorized
		},
		listStandings: func(context.Context, string, string) ([]domain.StandingPrediction, error) {
			return nil, domain.ErrUnauthorized
		},
	})

	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/register", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/register", `{"name":"Admin"}`, nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/login", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/login", `{"identifier":"admin"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/auth/me", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/me", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/me", `{"name":"Admin","username":"admin","email":"admin@example.com"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password", `{"current_password":"wrong","new_password":"newsecret"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/password-reset", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/auth/password-reset", `{"identifier":" "}`, nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password-reset", "{", nil, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/auth/password-reset", `{"token":"missing","new_password":"newsecret"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments", "", nil, http.StatusInternalServerError)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments/missing", "", nil, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/tournaments/broken", "", nil, http.StatusInternalServerError)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools", `{"name":"Pool"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/join", `{"invite_code":"ABC123"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/payments", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/payments.csv", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/payments/user-id", `{"amount_cents":5000000}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prize-rules", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prize-rules", `{"rules":[{"position":1,"percentage":100}]}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prizes/preview", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/scoring-rules", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/scoring-rules", `{"rules":[{"code":"exact_score","points":7}]}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prediction-settings", `{"prediction_mode":"outcome","match_result_scoring_mode":"cumulative"}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot.csv", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/match-results/match-id", `{"home_score":1,"away_score":0}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/match-results/match-id/audit-logs", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/predictions/match-id", `{"home_score":1,"away_score":0}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions/summary", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions/statuses", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/ranking", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/ranking/user-id/points", "", nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/standing-predictions/group-a", `{"team_ids":["team-a","team-b"]}`, nil, http.StatusUnauthorized)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/standing-predictions", "", nil, http.StatusUnauthorized)
}

func TestAPIPoolErrorRoutes(t *testing.T) {
	now := time.Date(2026, time.May, 27, 1, 0, 0, 0, time.UTC)
	handler := NewAPI(config.Config{}, authUseCaseStub{
		register: func(context.Context, ports.RegisterUserInput) (ports.AuthResult, error) {
			return ports.AuthResult{}, domain.ErrInvalidInput
		},
		login: func(context.Context, ports.LoginInput) (ports.AuthResult, error) {
			return ports.AuthResult{}, domain.ErrInvalidCredentials
		},
		profile: func(context.Context, string) (domain.User, error) {
			return testUser(now), nil
		},
	}, tournamentUseCaseStub{
		list: func(context.Context) ([]domain.Tournament, error) {
			return nil, errors.New("list failed")
		},
		get: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{}, domain.ErrTournamentNotFound
		},
	}, poolUseCaseStub{
		create: func(context.Context, ports.CreatePoolInput) (domain.Pool, error) {
			return domain.Pool{}, domain.ErrInvalidInput
		},
		list: func(context.Context, string) ([]domain.Pool, error) {
			return nil, errors.New("list pools failed")
		},
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{}, domain.ErrPoolNotFound
		},
		join: func(context.Context, ports.JoinPoolInput) (ports.JoinPoolResult, error) {
			return ports.JoinPoolResult{}, domain.ErrPoolNotFound
		},
		listScoring: func(context.Context, string, string) ([]domain.ScoringRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		updateScoring: func(context.Context, ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		updateSettings: func(context.Context, ports.UpdatePredictionSettingsInput) (domain.Pool, error) {
			return domain.Pool{}, domain.ErrPoolNotFound
		},
		listPrizes: func(context.Context, string, string) ([]domain.PrizeRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		updatePrizes: func(context.Context, ports.UpdatePrizeRulesInput) ([]domain.PrizeRule, error) {
			return nil, domain.ErrPoolNotFound
		},
		prizePreview: func(context.Context, string, string) (domain.PrizePreview, error) {
			return domain.PrizePreview{}, domain.ErrPoolNotFound
		},
		listPayments: func(context.Context, string, string) (domain.PaymentCollection, error) {
			return domain.PaymentCollection{}, domain.ErrPoolNotFound
		},
		upsertPayment: func(context.Context, ports.UpsertPoolPaymentInput) (domain.Payment, error) {
			return domain.Payment{}, domain.ErrUserNotFound
		},
	}, predictionUseCaseStub{
		save: func(context.Context, ports.SaveMatchPredictionInput) (domain.Prediction, error) {
			return domain.Prediction{}, domain.ErrPoolNotFound
		},
		saveResult: func(context.Context, ports.SaveMatchResultInput) (domain.MatchResult, error) {
			return domain.MatchResult{}, domain.ErrMatchNotFound
		},
		snapshot: func(context.Context, string, string, string) (domain.PredictionSnapshot, error) {
			return domain.PredictionSnapshot{}, domain.ErrMatchNotFound
		},
		getSnapshot: func(context.Context, string, string, string) (domain.PredictionSnapshot, error) {
			return domain.PredictionSnapshot{}, domain.ErrMatchNotFound
		},
		auditLogs: func(context.Context, string, string, string) ([]domain.MatchResultAuditLog, error) {
			return nil, domain.ErrMatchNotFound
		},
		list: func(context.Context, string, string) ([]domain.Prediction, error) {
			return nil, domain.ErrPoolNotFound
		},
		summary: func(context.Context, string, string) (domain.PredictionSummary, error) {
			return domain.PredictionSummary{}, domain.ErrPoolNotFound
		},
		statuses: func(context.Context, string, string) ([]domain.PredictionMatchStatus, error) {
			return nil, domain.ErrPoolNotFound
		},
		ranking: func(context.Context, string, string) ([]domain.RankingEntry, error) {
			return nil, domain.ErrPoolNotFound
		},
		pointDetails: func(context.Context, string, string, string) ([]domain.PointEventDetail, error) {
			return nil, domain.ErrUserNotFound
		},
		saveStanding: func(_ context.Context, input ports.SaveStandingPredictionInput) (domain.StandingPrediction, error) {
			if len(input.TeamIDs) < 2 {
				return domain.StandingPrediction{}, domain.ErrInvalidInput
			}
			return domain.StandingPrediction{}, domain.ErrPoolNotFound
		},
		listStandings: func(context.Context, string, string) ([]domain.StandingPrediction, error) {
			return nil, domain.ErrPoolNotFound
		},
	})

	headers := map[string]string{"Authorization": "Bearer token"}
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools", `{"name":"Pool"}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools", "", headers, http.StatusInternalServerError)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/missing", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/join", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/join", `{"invite_code":"missing"}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/payments", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/payments.csv", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/payments/user-id", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/payments/user-id", `{"status":"confirmed"}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/payments/missing-user", `{"amount_cents":5000000}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prize-rules", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prize-rules", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prize-rules", `{"rules":[{"position":1}]}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prize-rules", `{"rules":[{"position":1,"percentage":100}]}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/prizes/preview", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/scoring-rules", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/scoring-rules", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/scoring-rules", `{"rules":[{"code":"exact_score"}]}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/scoring-rules", `{"rules":[{"code":"exact_score","points":7}]}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prediction-settings", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/prediction-settings", `{"prediction_mode":"outcome","match_result_scoring_mode":"cumulative"}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot.csv", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPost, "/api/v1/pools/pool-id/matches/match-id/prediction-snapshot", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/match-results/match-id", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/match-results/match-id", `{"home_score":1}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/match-results/match-id", `{"home_score":1,"away_score":0}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/match-results/match-id/audit-logs", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/predictions/match-id", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/predictions/match-id", `{"home_score":1}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/predictions/match-id", `{"outcome":"   "}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/predictions/match-id", `{"home_score":1,"away_score":0}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions/summary", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/predictions/statuses", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/ranking", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/ranking/user-id/points", "", headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/standing-predictions/group-a", "{", headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/standing-predictions/group-a", `{"team_ids":["team-a"]}`, headers, http.StatusBadRequest)
	assertStatus(t, handler, http.MethodPut, "/api/v1/pools/pool-id/standing-predictions/group-a", `{"team_ids":["team-a","team-b"]}`, headers, http.StatusNotFound)
	assertStatus(t, handler, http.MethodGet, "/api/v1/pools/pool-id/standing-predictions", "", headers, http.StatusNotFound)
}

func TestWriteAuthError(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{err: domain.ErrUserAlreadyExists, status: http.StatusConflict, code: "user_already_exists"},
		{err: errors.New("other"), status: http.StatusInternalServerError, code: "internal_error"},
	}

	for _, tt := range tests {
		recorder := httptest.NewRecorder()
		writeAuthError(recorder, tt.err)
		if recorder.Code != tt.status {
			t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
		}
		assertErrorCode(t, recorder.Body.String(), tt.code)
	}
}

func TestWritePoolError(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{err: domain.ErrInvalidInput, status: http.StatusBadRequest, code: "invalid_input"},
		{err: domain.ErrUnauthorized, status: http.StatusUnauthorized, code: "unauthorized"},
		{err: domain.ErrForbidden, status: http.StatusForbidden, code: "forbidden"},
		{err: domain.ErrTournamentNotFound, status: http.StatusNotFound, code: "tournament_not_found"},
		{err: domain.ErrPoolNotFound, status: http.StatusNotFound, code: "pool_not_found"},
		{err: domain.ErrUserNotFound, status: http.StatusNotFound, code: "user_not_found"},
		{err: domain.ErrPredictionSettingsLocked, status: http.StatusConflict, code: "prediction_settings_locked"},
		{err: errors.New("other"), status: http.StatusInternalServerError, code: "internal_error"},
	}

	for _, tt := range tests {
		recorder := httptest.NewRecorder()
		writePoolError(recorder, tt.err)
		if recorder.Code != tt.status {
			t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
		}
		assertErrorCode(t, recorder.Body.String(), tt.code)
	}
}

func TestWritePredictionError(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{err: domain.ErrInvalidInput, status: http.StatusBadRequest, code: "invalid_input"},
		{err: domain.ErrUnauthorized, status: http.StatusUnauthorized, code: "unauthorized"},
		{err: domain.ErrForbidden, status: http.StatusForbidden, code: "forbidden"},
		{err: domain.ErrPoolNotFound, status: http.StatusNotFound, code: "pool_not_found"},
		{err: domain.ErrMatchNotFound, status: http.StatusNotFound, code: "match_not_found"},
		{err: domain.ErrUserNotFound, status: http.StatusNotFound, code: "user_not_found"},
		{err: domain.ErrPredictionSettingsLocked, status: http.StatusConflict, code: "prediction_settings_locked"},
		{err: domain.ErrPredictionClosed, status: http.StatusConflict, code: "prediction_closed"},
		{err: domain.ErrPredictionStillOpen, status: http.StatusConflict, code: "prediction_open"},
		{err: errors.New("other"), status: http.StatusInternalServerError, code: "internal_error"},
	}

	for _, tt := range tests {
		recorder := httptest.NewRecorder()
		writePredictionError(recorder, tt.err)
		if recorder.Code != tt.status {
			t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
		}
		assertErrorCode(t, recorder.Body.String(), tt.code)
	}
}

func TestRecovererHandlesPanic(t *testing.T) {
	handler := recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	assertErrorCode(t, recorder.Body.String(), "internal_error")
}

func TestCORSHandlesPreflightAndOriginHeaders(t *testing.T) {
	called := false
	handler := cors(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}), []string{"http://127.0.0.1:3000", "http://127.0.0.1:3001"})

	preflight := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	preflight.Header.Set("Origin", "http://127.0.0.1:3000")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, preflight)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if called {
		t.Fatal("preflight should not call next handler")
	}
	assertCORSHeaders(t, recorder, "http://127.0.0.1:3000")

	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	request.Header.Set("Origin", "http://127.0.0.1:3001")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("request status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !called {
		t.Fatal("non-preflight request should call next handler")
	}
	assertCORSHeaders(t, recorder, "http://127.0.0.1:3001")
}

func TestCORSRejectsUnknownOrigins(t *testing.T) {
	called := false
	handler := cors(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}), []string{"http://127.0.0.1:3000"})

	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	request.Header.Set("Origin", "https://evil.example")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("request status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !called {
		t.Fatal("request should still call next handler")
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("allow-origin = %q, want empty", recorder.Header().Get("Access-Control-Allow-Origin"))
	}
	if recorder.Header().Get("Vary") != "Origin" {
		t.Fatalf("vary = %q, want Origin", recorder.Header().Get("Vary"))
	}
}

func assertPing(t *testing.T, handler http.Handler) {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /ping status = %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if recorder.Body.String() != "pong" {
		t.Fatalf("GET /ping body = %q, want %q", recorder.Body.String(), "pong")
	}
	if recorder.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Fatalf("GET /ping content-type = %q", recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("GET /ping missing nosniff header")
	}
}

func assertCORSHeaders(t *testing.T, recorder *httptest.ResponseRecorder, origin string) {
	t.Helper()

	if recorder.Header().Get("Access-Control-Allow-Origin") != origin {
		t.Fatalf("allow-origin = %q, want %q", recorder.Header().Get("Access-Control-Allow-Origin"), origin)
	}
	if recorder.Header().Get("Access-Control-Allow-Methods") != "GET, POST, PUT, OPTIONS" {
		t.Fatalf("allow-methods = %q", recorder.Header().Get("Access-Control-Allow-Methods"))
	}
	if recorder.Header().Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" {
		t.Fatalf("allow-headers = %q", recorder.Header().Get("Access-Control-Allow-Headers"))
	}
	if recorder.Header().Get("Vary") != "Origin" {
		t.Fatalf("vary = %q, want Origin", recorder.Header().Get("Vary"))
	}
}

func assertStatus(t *testing.T, handler http.Handler, method string, path string, body string, headers map[string]string, status int) {
	t.Helper()

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != status {
		t.Fatalf("%s %s status = %d, want %d, body=%s", method, path, recorder.Code, status, recorder.Body.String())
	}
	if status == http.StatusNoContent {
		if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s %s missing nosniff header", method, path)
		}
		return
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s content-type = %q", method, path, recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%s %s missing nosniff header", method, path)
	}
}

func assertCSVStatus(t *testing.T, handler http.Handler, method string, path string, headers map[string]string, status int) {
	t.Helper()

	request := httptest.NewRequest(method, path, nil)
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != status {
		t.Fatalf("%s %s status = %d, want %d, body=%s", method, path, recorder.Code, status, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("%s %s content-type = %q", method, path, recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%s %s missing nosniff header", method, path)
	}
	if !strings.Contains(recorder.Header().Get("Content-Disposition"), "prediction-snapshot-pool-id-match-id.csv") {
		t.Fatalf("%s %s disposition = %q", method, path, recorder.Header().Get("Content-Disposition"))
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "snapshot_id,pool_id,match_id") || !strings.Contains(body, "user-id,Admin,true,2,1") || !strings.Contains(body, "missing-user-id,Missing,false") {
		t.Fatalf("%s %s unexpected csv body: %s", method, path, body)
	}
}

func assertPaymentsCSVStatus(t *testing.T, handler http.Handler, method string, path string, headers map[string]string, status int) {
	t.Helper()

	request := httptest.NewRequest(method, path, nil)
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != status {
		t.Fatalf("%s %s status = %d, want %d, body=%s", method, path, recorder.Code, status, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("%s %s content-type = %q", method, path, recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%s %s missing nosniff header", method, path)
	}
	if !strings.Contains(recorder.Header().Get("Content-Disposition"), "payments-pool-id.csv") {
		t.Fatalf("%s %s disposition = %q", method, path, recorder.Header().Get("Content-Disposition"))
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "pool_id,user_id,amount_cents") || !strings.Contains(body, "pool-id,participant-id,5000000") {
		t.Fatalf("%s %s unexpected csv body: %s", method, path, body)
	}
}

func assertErrorCode(t *testing.T, body string, code string) {
	t.Helper()

	var payload errorResponse
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("invalid error json: %v", err)
	}
	if payload.Code != code {
		t.Fatalf("code = %q, want %q", payload.Code, code)
	}
}

func authResult(now time.Time) ports.AuthResult {
	return ports.AuthResult{
		User:      testUser(now),
		Token:     "token",
		ExpiresAt: now.Add(time.Hour),
	}
}

func testUser(now time.Time) domain.User {
	return domain.User{
		ID:        "user-id",
		Name:      "Admin",
		Username:  "admin",
		Email:     "admin@example.com",
		Role:      domain.UserRoleParticipant,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func testAdminUser(now time.Time) domain.User {
	user := testUser(now)
	user.Role = domain.UserRoleSuperAdmin
	return user
}

func testTournament(now time.Time) domain.Tournament {
	return domain.Tournament{
		ID:         "fifa-world-cup-2026",
		Name:       "FIFA World Cup 2026",
		Slug:       "fifa-world-cup-2026",
		Sport:      "football",
		FormatCode: "groups",
		StartsAt:   now,
		EndsAt:     now.Add(24 * time.Hour),
		Groups: []domain.Group{
			{
				ID:   "group-a",
				Name: "A",
				Teams: []domain.Team{
					{ID: "MEX", Name: "Mexico", ShortName: "MEX", CountryCode: "MEX"},
					{ID: "COL", Name: "Colombia", ShortName: "COL", CountryCode: "COL"},
				},
			},
		},
		Matches: []domain.Match{
			{
				ID:           "match-1",
				TournamentID: "fifa-world-cup-2026",
				StageID:      "stage-1",
				GroupID:      "group-a",
				GroupName:    "A",
				MatchNumber:  1,
				HomeTeam:     domain.Team{ID: "MEX", Name: "Mexico", ShortName: "MEX", CountryCode: "MEX"},
				AwayTeam:     domain.Team{ID: "COL", Name: "Colombia", ShortName: "COL", CountryCode: "COL"},
				HomeSlot:     "MEX",
				AwaySlot:     "COL",
				StartsAt:     now.Add(2 * time.Hour),
				Venue:        "Mexico City Stadium",
				Status:       "scheduled",
			},
		},
	}
}

func testGeneratedBracket() ports.GeneratedBracket {
	return ports.GeneratedBracket{
		Matches: []domain.Match{{
			ID:             "generated-match-id",
			TournamentID:   "tournament-id",
			StageID:        "round-2",
			StageName:      "Round 2",
			StageType:      domain.StageTypeKnockout,
			StageRoundSize: 2,
			MatchNumber:    3,
			HomeSlot:       "Seed #1",
			AwaySlot:       "Seed #2",
			HomeSlotConfig: domain.MatchSlot{Type: domain.MatchSlotRankingTopN, SourceID: "league-top", Rank: 1, Label: "Seed #1"},
			AwaySlotConfig: domain.MatchSlot{Type: domain.MatchSlotRankingTopN, SourceID: "league-top", Rank: 2, Label: "Seed #2"},
			Status:         domain.MatchStatusScheduled,
		}},
		AdvancementRules: []domain.AdvancementRule{{
			ID:                "generated-rule-id",
			TournamentID:      "tournament-id",
			FromStageID:       "round-1",
			FromStageName:     "Round 1",
			ToStageID:         "round-2",
			ToStageName:       "Round 2",
			RuleType:          domain.AdvancementRuleMatchWinner,
			SourceMatchID:     "source-1",
			SourceMatchNumber: 1,
			TargetMatchID:     "generated-match-id",
			TargetMatchNumber: 3,
			TargetSlot:        "home",
			Priority:          7,
			Label:             "Ganador partido 1",
		}},
	}
}

func testPool(now time.Time) domain.Pool {
	return domain.Pool{
		ID:                          "pool-id",
		TournamentID:                "tournament-id",
		Name:                        "Mundial",
		Description:                 "Oficina",
		InviteCode:                  "ABC123",
		EntryFeeCents:               5000000,
		Currency:                    "COP",
		CollectionResponsibleUserID: "collector-id",
		PredictionCloseHoursBefore:  6,
		CreatedBy:                   "user-id",
		CreatedAt:                   now,
		UpdatedAt:                   now,
		CurrentUserRole:             domain.PoolParticipantRoleAdmin,
		Theme: domain.PoolTheme{
			ID:             "theme-id",
			PoolID:         "pool-id",
			DisplayName:    "Oficina FC",
			LogoURL:        "https://cdn.example.com/logo.png",
			BannerURL:      "/assets/banner.png",
			MascotURL:      "",
			PrimaryColor:   "#0F766E",
			SecondaryColor: "#111827",
			AccentColor:    "#F59E0B",
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		Participants: []domain.PoolParticipant{
			{
				ID:            "participant-id",
				PoolID:        "pool-id",
				UserID:        "user-id",
				UserName:      "Admin",
				Username:      "admin",
				Role:          domain.PoolParticipantRoleAdmin,
				PaymentStatus: domain.PaymentStatusPending,
				PrizeEligible: true,
				JoinedAt:      now,
			},
		},
	}
}

func testPayment(now time.Time) domain.Payment {
	return domain.Payment{
		ID:          "payment-id",
		PoolID:      "pool-id",
		UserID:      "participant-id",
		AmountCents: 5000000,
		Currency:    "COP",
		Method:      domain.PaymentMethodBankTransfer,
		Status:      domain.PaymentStatusConfirmed,
		Reference:   "TRX-123",
		ConfirmedBy: "user-id",
		ConfirmedAt: &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func testPaymentCollection(now time.Time) domain.PaymentCollection {
	return domain.PaymentCollection{
		PoolID:              "pool-id",
		Currency:            "COP",
		ConfirmedTotalCents: 5000000,
		Payments:            []domain.Payment{testPayment(now)},
	}
}

func testPrizeRules(now time.Time) []domain.PrizeRule {
	return []domain.PrizeRule{
		{
			ID:          "prize-rule-1",
			PoolID:      "pool-id",
			Type:        domain.PrizeRuleRanking,
			Position:    1,
			Percentage:  70,
			Currency:    "COP",
			Description: "Primero",
			CreatedAt:   now,
		},
		{
			ID:          "prize-rule-2",
			PoolID:      "pool-id",
			Type:        domain.PrizeRuleRanking,
			Position:    2,
			Percentage:  30,
			Currency:    "COP",
			Description: "Segundo",
			CreatedAt:   now,
		},
	}
}

func testPrizePreview(now time.Time) domain.PrizePreview {
	return domain.PrizePreview{
		PoolID:              "pool-id",
		Currency:            "COP",
		ConfirmedTotalCents: 10000000,
		RankingTiePolicy:    domain.RankingTiePolicySplitEqual,
		Rules:               testPrizeRules(now),
		Payouts: []domain.PrizePayout{
			{Position: 1, Percentage: 70, EstimatedAmountCents: 7000000, Description: "Primero"},
			{Position: 2, Percentage: 30, EstimatedAmountCents: 3000000, Description: "Segundo"},
		},
	}
}

func testPrediction(now time.Time) domain.Prediction {
	return domain.Prediction{
		ID:        "prediction-id",
		PoolID:    "pool-id",
		UserID:    "user-id",
		MatchID:   "match-id",
		HomeScore: 2,
		AwayScore: 1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func testPredictionMatchStatus(now time.Time) domain.PredictionMatchStatus {
	return domain.PredictionMatchStatus{
		MatchID:           "match-id",
		PredictionID:      "prediction-id",
		Status:            domain.PredictionMatchStatusScored,
		HasPrediction:     true,
		Closed:            true,
		HasOfficialResult: true,
		Scored:            true,
		Points:            5,
		OfficialResult: &domain.MatchResult{
			PoolID:       "pool-id",
			MatchID:      "match-id",
			HomeScore:    2,
			AwayScore:    1,
			ResultStatus: "final",
			RecordedAt:   now,
		},
	}
}

func testMatchResult(now time.Time) domain.MatchResult {
	return domain.MatchResult{
		PoolID:       "pool-id",
		MatchID:      "match-id",
		HomeScore:    2,
		AwayScore:    1,
		ResultStatus: "final",
		RecordedAt:   now,
	}
}

func testPredictionSnapshot(now time.Time) domain.PredictionSnapshot {
	homeScore := 2
	awayScore := 1
	return domain.PredictionSnapshot{
		ID:          "snapshot-id",
		PoolID:      "pool-id",
		MatchID:     "match-id",
		GeneratedAt: now,
		RowCount:    2,
		Checksum:    "checksum",
		Entries: []domain.PredictionSnapshotEntry{
			{
				ID:              "entry-1",
				SnapshotID:      "snapshot-id",
				PredictionID:    "prediction-id",
				UserID:          "user-id",
				ParticipantName: "Admin",
				HasPrediction:   true,
				HomeScore:       &homeScore,
				AwayScore:       &awayScore,
				PredictedAt:     &now,
				UpdatedAt:       &now,
			},
			{
				ID:              "entry-2",
				SnapshotID:      "snapshot-id",
				UserID:          "missing-user-id",
				ParticipantName: "Missing",
				HasPrediction:   false,
			},
		},
	}
}

func testMatchResultAuditLog(now time.Time) domain.MatchResultAuditLog {
	previous := domain.MatchResultSnapshot{HomeScore: 1, AwayScore: 1, ResultStatus: "final"}
	return domain.MatchResultAuditLog{
		ID:          "audit-id",
		PoolID:      "pool-id",
		MatchID:     "match-id",
		ActorUserID: "user-id",
		Action:      domain.MatchResultAuditActionUpdated,
		Previous:    &previous,
		Current: domain.MatchResultSnapshot{
			HomeScore:    2,
			AwayScore:    1,
			ResultStatus: "final",
		},
		CreatedAt: now,
	}
}

func testMatchUnderdogBonus(now time.Time) domain.MatchUnderdogBonus {
	homeProbability := 70.5
	drawProbability := 20.0
	awayProbability := 9.5
	return domain.MatchUnderdogBonus{
		ID:              "bonus-id",
		PoolID:          "pool-id",
		MatchID:         "match-id",
		Enabled:         true,
		Outcome:         domain.MatchOutcomeAway,
		Source:          "manual",
		HomeProbability: &homeProbability,
		DrawProbability: &drawProbability,
		AwayProbability: &awayProbability,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

func testPredictionSettingsOverride(now time.Time) domain.PredictionSettingsOverride {
	predictionMode := domain.PredictionModeOutcome
	scoringMode := domain.MatchResultScoringModeCumulative
	underdogEnabled := true
	underdogPoints := 5
	return domain.PredictionSettingsOverride{
		ID:                     "override-id",
		PoolID:                 "pool-id",
		ScopeType:              domain.PredictionSettingsOverrideScopeStage,
		StageID:                "stage-id",
		PredictionMode:         &predictionMode,
		MatchResultScoringMode: &scoringMode,
		UnderdogBonusEnabled:   &underdogEnabled,
		UnderdogBonusPoints:    &underdogPoints,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
}

func testEffectiveMatchPredictionSettings() domain.EffectiveMatchPredictionSettings {
	return domain.EffectiveMatchPredictionSettings{
		PoolID:                       "pool-id",
		MatchID:                      "match-id",
		StageID:                      "stage-id",
		PredictionMode:               domain.PredictionModeOutcome,
		MatchResultScoringMode:       domain.MatchResultScoringModeCumulative,
		UnderdogBonusEnabled:         true,
		UnderdogBonusPoints:          5,
		PredictionModeSource:         domain.PredictionSettingsSourceStage,
		MatchResultScoringModeSource: domain.PredictionSettingsSourceStage,
		UnderdogBonusEnabledSource:   domain.PredictionSettingsSourceStage,
		UnderdogBonusPointsSource:    domain.PredictionSettingsSourceStage,
	}
}

func testGlobalPredictionDefinition(now time.Time) domain.GlobalPredictionDefinition {
	return domain.GlobalPredictionDefinition{
		ID:               "definition-id",
		PoolID:           "pool-id",
		Code:             domain.ScoringRuleGlobalChampion,
		Label:            "Campeon",
		ValueType:        domain.GlobalPredictionValueTypeTeam,
		Enabled:          true,
		PointsEnabled:    true,
		PrizeType:        domain.GlobalPredictionPrizeTypeNone,
		PrizeSharePolicy: domain.GlobalPredictionPrizeShareSplitEqual,
		Points:           10,
		SortOrder:        1,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

func testGlobalPredictionPrizePreview() domain.GlobalPredictionPrizePreview {
	return domain.GlobalPredictionPrizePreview{
		PoolID:              "pool-id",
		Currency:            "COP",
		ConfirmedTotalCents: 100000,
		Prizes: []domain.GlobalPredictionPrize{
			{
				DefinitionID:        "definition-id",
				Code:                domain.ScoringRuleGlobalChampion,
				Label:               "Campeon",
				PrizeType:           domain.GlobalPredictionPrizeTypePercentage,
				PrizePercentage:     10,
				PrizeSharePolicy:    domain.GlobalPredictionPrizeShareSplitEqual,
				EstimatedTotalCents: 10000,
				ResultRecorded:      true,
				Winners: []domain.GlobalPredictionPrizeWinner{
					{
						UserID:               "user-id",
						UserName:             "Admin",
						Username:             "admin",
						PredictionID:         "global-prediction-id",
						EstimatedAmountCents: 10000,
					},
				},
			},
		},
	}
}

func testGlobalPredictionTemplate() domain.GlobalPredictionTemplate {
	now := time.Date(2026, time.June, 10, 12, 0, 0, 0, time.UTC)
	return domain.GlobalPredictionTemplate{
		ID:             "template-id",
		PoolID:         "pool-id",
		Code:           domain.ScoringRuleGlobalBestDefense,
		Label:          "Valla menos vencida",
		ValueType:      domain.GlobalPredictionValueTypeTeam,
		Sport:          domain.GlobalPredictionSportFootball,
		Category:       "teams",
		ResolutionMode: domain.GlobalPredictionResolutionManual,
		Enabled:        true,
		PointsEnabled:  true,
		Points:         4,
		SortOrder:      65,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func testGlobalPrediction(now time.Time) domain.GlobalPrediction {
	return domain.GlobalPrediction{
		ID:           "global-prediction-id",
		PoolID:       "pool-id",
		UserID:       "user-id",
		DefinitionID: "definition-id",
		Code:         domain.ScoringRuleGlobalChampion,
		ValueType:    domain.GlobalPredictionValueTypeTeam,
		ValueText:    "team-colombia",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func testGlobalPredictionResult(now time.Time) domain.GlobalPredictionResult {
	return domain.GlobalPredictionResult{
		ID:           "global-result-id",
		PoolID:       "pool-id",
		DefinitionID: "definition-id",
		Code:         domain.ScoringRuleGlobalChampion,
		ValueType:    domain.GlobalPredictionValueTypeTeam,
		ValueText:    "team-colombia",
		RecordedBy:   "user-id",
		RecordedAt:   now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func testRankingEntry(now time.Time) domain.RankingEntry {
	return domain.RankingEntry{
		Position: 1,
		Participant: domain.PoolParticipant{
			ID:            "participant-id",
			PoolID:        "pool-id",
			UserID:        "user-id",
			UserName:      "Admin",
			Username:      "admin",
			Role:          domain.PoolParticipantRoleAdmin,
			PaymentStatus: domain.PaymentStatusPending,
			PrizeEligible: true,
			JoinedAt:      now,
		},
		Points:     5,
		EventCount: 1,
	}
}

func testPointEventDetail(now time.Time) domain.PointEventDetail {
	return domain.PointEventDetail{
		PoolID:       "pool-id",
		UserID:       "user-id",
		PredictionID: "prediction-id",
		MatchID:      "match-id",
		MatchNumber:  1,
		RuleCode:     domain.ScoringRuleExactScore,
		Points:       5,
		Explanation:  "Marcador exacto",
		CreatedAt:    now,
	}
}

func testScoringRules() []domain.ScoringRule {
	return []domain.ScoringRule{
		{Code: domain.ScoringRuleExactScore, Points: 5, Enabled: true},
		{Code: domain.ScoringRuleMatchResult, Points: 3, Enabled: true},
	}
}

func testStandingPrediction(now time.Time) domain.StandingPrediction {
	return domain.StandingPrediction{
		ID:        "standing-id",
		PoolID:    "pool-id",
		UserID:    "user-id",
		GroupID:   "group-a",
		TeamIDs:   []string{"team-mexico", "team-canada"},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func testPredictionSummary() domain.PredictionSummary {
	return domain.PredictionSummary{
		TotalMatches:     72,
		PredictedMatches: 18,
		MissingMatches:   54,
		OpenMatches:      60,
		ClosedMatches:    12,
		ScoredMatches:    0,
	}
}
