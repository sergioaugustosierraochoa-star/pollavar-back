package usecases

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

const maxInviteCodeAttempts = 3

var inviteRandomReader io.Reader = rand.Reader

type PoolService struct {
	pools       ports.PoolRepository
	tournaments ports.TournamentRepository
	now         func() time.Time
	inviteCode  func() (string, error)
}

func NewPoolService(pools ports.PoolRepository, tournaments ports.TournamentRepository) PoolService {
	return PoolService{
		pools:       pools,
		tournaments: tournaments,
		now:         time.Now,
		inviteCode:  newInviteCode,
	}
}

func (s PoolService) CreatePool(ctx context.Context, input ports.CreatePoolInput) (domain.Pool, error) {
	createdBy := strings.TrimSpace(input.CreatedByUserID)
	name := strings.TrimSpace(input.Name)
	tournamentSlug := strings.ToLower(strings.TrimSpace(input.TournamentSlug))
	currency := normalizePoolCurrency(input.Currency)

	if createdBy == "" || name == "" || tournamentSlug == "" || input.EntryFeeCents < 0 || input.PredictionCloseHoursBefore < 0 || input.PredictionCloseHoursBefore > domain.MaxPredictionCloseHoursBefore {
		return domain.Pool{}, domain.ErrInvalidInput
	}

	tournament, err := s.tournaments.GetBySlug(ctx, tournamentSlug)
	if err != nil {
		return domain.Pool{}, err
	}

	now := s.now().UTC()
	collectionResponsible := strings.TrimSpace(input.CollectionResponsibleUserID)
	if collectionResponsible == "" {
		collectionResponsible = createdBy
	}

	for attempt := 0; attempt < maxInviteCodeAttempts; attempt++ {
		inviteCode, err := s.inviteCode()
		if err != nil {
			return domain.Pool{}, err
		}

		pool := domain.Pool{
			TournamentID:                tournament.ID,
			Name:                        name,
			Description:                 strings.TrimSpace(input.Description),
			InviteCode:                  normalizeInviteCode(inviteCode),
			EntryFeeCents:               input.EntryFeeCents,
			Currency:                    currency,
			CollectionResponsibleUserID: collectionResponsible,
			PredictionCloseHoursBefore:  input.PredictionCloseHoursBefore,
			CreatedBy:                   createdBy,
			CreatedAt:                   now,
			UpdatedAt:                   now,
			ScoringRules:                domain.DefaultScoringRules(),
		}
		theme, err := buildPoolTheme(input.Theme, name, now)
		if err != nil {
			return domain.Pool{}, err
		}
		pool.Theme = theme

		owner := domain.PoolParticipant{
			UserID:        createdBy,
			Role:          domain.PoolParticipantRoleAdmin,
			PaymentStatus: domain.PaymentStatusPending,
			PrizeEligible: true,
			JoinedAt:      now,
		}

		createdPool, err := s.pools.Create(ctx, pool, owner)
		if err == nil {
			return createdPool, nil
		}
		if !errors.Is(err, domain.ErrPoolInviteCodeAlreadyExists) {
			return domain.Pool{}, err
		}
	}

	return domain.Pool{}, domain.ErrPoolInviteCodeAlreadyExists
}

func (s PoolService) ListUserPools(ctx context.Context, userID string) ([]domain.Pool, error) {
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	return s.pools.ListByUser(ctx, normalizedUserID)
}

func (s PoolService) GetUserPool(ctx context.Context, id string, userID string) (domain.Pool, error) {
	normalizedID := strings.TrimSpace(id)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedID == "" || normalizedUserID == "" {
		return domain.Pool{}, domain.ErrUnauthorized
	}

	return s.pools.GetByIDForUser(ctx, normalizedID, normalizedUserID)
}

func (s PoolService) JoinPool(ctx context.Context, input ports.JoinPoolInput) (domain.Pool, error) {
	userID := strings.TrimSpace(input.UserID)
	inviteCode := normalizeInviteCode(input.InviteCode)
	if userID == "" || inviteCode == "" {
		return domain.Pool{}, domain.ErrInvalidInput
	}

	return s.pools.JoinByInviteCode(ctx, inviteCode, userID, s.now().UTC())
}

func (s PoolService) ListPoolScoringRules(ctx context.Context, poolID string, userID string) ([]domain.ScoringRule, error) {
	normalizedPoolID := strings.TrimSpace(poolID)
	normalizedUserID := strings.TrimSpace(userID)
	if normalizedPoolID == "" || normalizedUserID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, normalizedPoolID, normalizedUserID)
	if err != nil {
		return nil, err
	}

	rules, err := s.pools.ListScoringRules(ctx, pool.ID)
	if err != nil {
		return nil, err
	}

	return scoringRulesWithDefaults(rules), nil
}

func (s PoolService) UpdatePoolScoringRules(ctx context.Context, input ports.UpdateScoringRulesInput) ([]domain.ScoringRule, error) {
	poolID := strings.TrimSpace(input.PoolID)
	userID := strings.TrimSpace(input.UserID)
	if poolID == "" || userID == "" {
		return nil, domain.ErrUnauthorized
	}

	pool, err := s.pools.GetByIDForUser(ctx, poolID, userID)
	if err != nil {
		return nil, err
	}
	if pool.CurrentUserRole != domain.PoolParticipantRoleAdmin {
		return nil, domain.ErrUnauthorized
	}

	rules, err := normalizeScoringRuleInputs(input.Rules)
	if err != nil {
		return nil, err
	}

	return s.pools.ReplaceScoringRules(ctx, pool.ID, rules)
}

func normalizePoolCurrency(value string) string {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return "COP"
	}

	return normalized
}

func normalizeScoringRuleInputs(inputs []ports.ScoringRuleInput) ([]domain.ScoringRule, error) {
	if len(inputs) == 0 {
		return nil, domain.ErrInvalidInput
	}

	rulesByCode := make(map[string]domain.ScoringRule, len(domain.DefaultScoringRules()))
	for _, rule := range domain.DefaultScoringRules() {
		rulesByCode[rule.Code] = rule
	}

	seen := make(map[string]struct{}, len(inputs))
	for _, input := range inputs {
		code := strings.TrimSpace(input.Code)
		if !isKnownScoringRule(code) {
			return nil, domain.ErrInvalidInput
		}
		if _, exists := seen[code]; exists {
			return nil, domain.ErrInvalidInput
		}
		if input.Points < 0 || input.Points > domain.MaxScoringRulePoints {
			return nil, domain.ErrInvalidInput
		}

		seen[code] = struct{}{}
		rulesByCode[code] = domain.ScoringRule{
			Code:    code,
			Points:  input.Points,
			Enabled: input.Enabled,
		}
	}

	return scoringRulesInDefaultOrder(rulesByCode), nil
}

func scoringRulesWithDefaults(rules []domain.ScoringRule) []domain.ScoringRule {
	rulesByCode := make(map[string]domain.ScoringRule, len(domain.DefaultScoringRules()))
	for _, rule := range domain.DefaultScoringRules() {
		rulesByCode[rule.Code] = rule
	}
	for _, rule := range rules {
		code := strings.TrimSpace(rule.Code)
		if !isKnownScoringRule(code) || rule.Points < 0 || rule.Points > domain.MaxScoringRulePoints {
			continue
		}
		rulesByCode[code] = domain.ScoringRule{
			Code:    code,
			Points:  rule.Points,
			Enabled: rule.Enabled,
		}
	}

	return scoringRulesInDefaultOrder(rulesByCode)
}

func scoringRulesInDefaultOrder(rulesByCode map[string]domain.ScoringRule) []domain.ScoringRule {
	defaults := domain.DefaultScoringRules()
	rules := make([]domain.ScoringRule, 0, len(defaults))
	for _, defaultRule := range defaults {
		rules = append(rules, rulesByCode[defaultRule.Code])
	}

	return rules
}

func isKnownScoringRule(code string) bool {
	switch code {
	case domain.ScoringRuleExactScore, domain.ScoringRuleMatchResult:
		return true
	default:
		return false
	}
}

func normalizeInviteCode(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func buildPoolTheme(input ports.PoolThemeInput, poolName string, now time.Time) (domain.PoolTheme, error) {
	theme := domain.PoolTheme{
		DisplayName:    strings.TrimSpace(input.DisplayName),
		LogoURL:        strings.TrimSpace(input.LogoURL),
		BannerURL:      strings.TrimSpace(input.BannerURL),
		MascotURL:      strings.TrimSpace(input.MascotURL),
		PrimaryColor:   normalizeThemeColor(input.PrimaryColor, "#0F766E"),
		SecondaryColor: normalizeThemeColor(input.SecondaryColor, "#111827"),
		AccentColor:    normalizeThemeColor(input.AccentColor, "#F59E0B"),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if theme.DisplayName == "" {
		theme.DisplayName = poolName
	}
	if strings.ContainsAny(theme.DisplayName, "<>") {
		return domain.PoolTheme{}, domain.ErrInvalidInput
	}
	if !isValidThemeColor(theme.PrimaryColor) || !isValidThemeColor(theme.SecondaryColor) || !isValidThemeColor(theme.AccentColor) {
		return domain.PoolTheme{}, domain.ErrInvalidInput
	}
	if !isValidThemeAssetURL(theme.LogoURL) || !isValidThemeAssetURL(theme.BannerURL) || !isValidThemeAssetURL(theme.MascotURL) {
		return domain.PoolTheme{}, domain.ErrInvalidInput
	}

	return theme, nil
}

func normalizeThemeColor(value string, fallback string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback
	}

	return strings.ToUpper(trimmed)
}

func isValidThemeColor(value string) bool {
	if len(value) != 4 && len(value) != 7 {
		return false
	}
	if value[0] != '#' {
		return false
	}
	for _, char := range value[1:] {
		if (char < '0' || char > '9') && (char < 'A' || char > 'F') {
			return false
		}
	}

	return true
}

func isValidThemeAssetURL(value string) bool {
	if value == "" {
		return true
	}
	if strings.HasPrefix(value, "/") {
		return !strings.HasPrefix(value, "//")
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func newInviteCode() (string, error) {
	var b [8]byte
	if _, err := io.ReadFull(inviteRandomReader, b[:]); err != nil {
		return "", err
	}

	return strings.TrimRight(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b[:]), "="), nil
}
