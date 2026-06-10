package usecases

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type poolRepositoryStub struct {
	create              func(context.Context, domain.Pool, domain.PoolParticipant) (domain.Pool, error)
	list                func(context.Context, string) ([]domain.Pool, error)
	get                 func(context.Context, string, string) (domain.Pool, error)
	createJoinRequest   func(context.Context, string, string, time.Time) (domain.PoolJoinRequest, error)
	listJoinRequests    func(context.Context, string) ([]domain.PoolJoinRequest, error)
	approveJoinRequest  func(context.Context, string, string, string, time.Time) (domain.PoolJoinRequest, error)
	rejectJoinRequest   func(context.Context, string, string, string, time.Time) (domain.PoolJoinRequest, error)
	listScoring         func(context.Context, string) ([]domain.ScoringRule, error)
	replaceScoring      func(context.Context, string, []domain.ScoringRule) ([]domain.ScoringRule, error)
	updateSettings      func(context.Context, string, domain.PredictionMode, domain.MatchResultScoringMode, time.Time) error
	updateTiePolicy     func(context.Context, string, string, time.Time) error
	updatePrizePool     func(context.Context, string, float64, time.Time) error
	listTiebreakers     func(context.Context, string) ([]domain.RankingTiebreaker, error)
	replaceTiebreakers  func(context.Context, string, []domain.RankingTiebreaker) ([]domain.RankingTiebreaker, error)
	listManualTies      func(context.Context, string) ([]domain.RankingManualTiebreaker, error)
	replaceManualTies   func(context.Context, string, []domain.RankingManualTiebreaker, domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error)
	listManualTieAudits func(context.Context, string) ([]domain.RankingManualTiebreakerAuditLog, error)
	updateTheme         func(context.Context, string, domain.PoolTheme) error
	listPrizes          func(context.Context, string) ([]domain.PrizeRule, error)
	replacePrizes       func(context.Context, string, []domain.PrizeRule) ([]domain.PrizeRule, error)
	replacePrizeConfig  func(context.Context, string, float64, []domain.PrizeRule, time.Time) ([]domain.PrizeRule, error)
	listPayments        func(context.Context, string) ([]domain.Payment, error)
	upsertPayment       func(context.Context, domain.Payment) (domain.Payment, error)
}

type failingInviteReader struct{}

func (failingInviteReader) Read(_ []byte) (int, error) {
	return 0, errors.New("random failed")
}

type predictionActivityReaderStub struct {
	hasActivity func(context.Context, string) (bool, error)
}

func (s predictionActivityReaderStub) HasPoolPredictionActivity(ctx context.Context, poolID string) (bool, error) {
	return s.hasActivity(ctx, poolID)
}

func (s poolRepositoryStub) Create(ctx context.Context, pool domain.Pool, owner domain.PoolParticipant) (domain.Pool, error) {
	return s.create(ctx, pool, owner)
}

func (s poolRepositoryStub) ListByUser(ctx context.Context, userID string) ([]domain.Pool, error) {
	return s.list(ctx, userID)
}

func (s poolRepositoryStub) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error) {
	return s.get(ctx, id, userID)
}

func (s poolRepositoryStub) CreateJoinRequestByInviteCode(ctx context.Context, inviteCode string, userID string, requestedAt time.Time) (domain.PoolJoinRequest, error) {
	if s.createJoinRequest == nil {
		return domain.PoolJoinRequest{}, errors.New("unexpected create join request")
	}
	return s.createJoinRequest(ctx, inviteCode, userID, requestedAt)
}

func (s poolRepositoryStub) ListJoinRequests(ctx context.Context, poolID string) ([]domain.PoolJoinRequest, error) {
	if s.listJoinRequests == nil {
		return nil, errors.New("unexpected list join requests")
	}
	return s.listJoinRequests(ctx, poolID)
}

func (s poolRepositoryStub) ApproveJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
	if s.approveJoinRequest == nil {
		return domain.PoolJoinRequest{}, errors.New("unexpected approve join request")
	}
	return s.approveJoinRequest(ctx, poolID, requestID, actorID, reviewedAt)
}

func (s poolRepositoryStub) RejectJoinRequest(ctx context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
	if s.rejectJoinRequest == nil {
		return domain.PoolJoinRequest{}, errors.New("unexpected reject join request")
	}
	return s.rejectJoinRequest(ctx, poolID, requestID, actorID, reviewedAt)
}

func (s poolRepositoryStub) ListScoringRules(ctx context.Context, poolID string) ([]domain.ScoringRule, error) {
	return s.listScoring(ctx, poolID)
}

func (s poolRepositoryStub) ReplaceScoringRules(ctx context.Context, poolID string, rules []domain.ScoringRule) ([]domain.ScoringRule, error) {
	return s.replaceScoring(ctx, poolID, rules)
}

func (s poolRepositoryStub) UpdatePredictionSettings(ctx context.Context, poolID string, predictionMode domain.PredictionMode, matchResultScoringMode domain.MatchResultScoringMode, updatedAt time.Time) error {
	return s.updateSettings(ctx, poolID, predictionMode, matchResultScoringMode, updatedAt)
}

func (s poolRepositoryStub) UpdateRankingTiePolicy(ctx context.Context, poolID string, policy string, updatedAt time.Time) error {
	if s.updateTiePolicy == nil {
		return errors.New("unexpected update ranking tie policy")
	}
	return s.updateTiePolicy(ctx, poolID, policy, updatedAt)
}

func (s poolRepositoryStub) UpdatePrizePoolPercentage(ctx context.Context, poolID string, percentage float64, updatedAt time.Time) error {
	if s.updatePrizePool == nil {
		return nil
	}
	return s.updatePrizePool(ctx, poolID, percentage, updatedAt)
}

func (s poolRepositoryStub) ListRankingTiebreakers(ctx context.Context, poolID string) ([]domain.RankingTiebreaker, error) {
	if s.listTiebreakers == nil {
		return nil, errors.New("unexpected list ranking tiebreakers")
	}
	return s.listTiebreakers(ctx, poolID)
}

func (s poolRepositoryStub) ReplaceRankingTiebreakers(ctx context.Context, poolID string, tiebreakers []domain.RankingTiebreaker) ([]domain.RankingTiebreaker, error) {
	if s.replaceTiebreakers == nil {
		return nil, errors.New("unexpected replace ranking tiebreakers")
	}
	return s.replaceTiebreakers(ctx, poolID, tiebreakers)
}

func (s poolRepositoryStub) ListRankingManualTiebreakers(ctx context.Context, poolID string) ([]domain.RankingManualTiebreaker, error) {
	if s.listManualTies == nil {
		return nil, errors.New("unexpected list ranking manual tiebreakers")
	}
	return s.listManualTies(ctx, poolID)
}

func (s poolRepositoryStub) ReplaceRankingManualTiebreakers(ctx context.Context, poolID string, decisions []domain.RankingManualTiebreaker, audit domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error) {
	if s.replaceManualTies == nil {
		return nil, errors.New("unexpected replace ranking manual tiebreakers")
	}
	return s.replaceManualTies(ctx, poolID, decisions, audit)
}

func (s poolRepositoryStub) ListRankingManualTiebreakerAuditLogs(ctx context.Context, poolID string) ([]domain.RankingManualTiebreakerAuditLog, error) {
	if s.listManualTieAudits == nil {
		return nil, errors.New("unexpected list ranking manual tiebreaker audit logs")
	}
	return s.listManualTieAudits(ctx, poolID)
}

func (s poolRepositoryStub) ListPredictionSettingsOverrides(context.Context, string) ([]domain.PredictionSettingsOverride, error) {
	return nil, errors.New("unexpected list prediction settings overrides")
}

func (s poolRepositoryStub) ReplacePredictionSettingsOverrides(context.Context, string, []domain.PredictionSettingsOverride) ([]domain.PredictionSettingsOverride, error) {
	return nil, errors.New("unexpected replace prediction settings overrides")
}

func (s poolRepositoryStub) UpdateTheme(ctx context.Context, poolID string, theme domain.PoolTheme) error {
	return s.updateTheme(ctx, poolID, theme)
}

func (s poolRepositoryStub) ListPrizeRules(ctx context.Context, poolID string) ([]domain.PrizeRule, error) {
	return s.listPrizes(ctx, poolID)
}

func (s poolRepositoryStub) ReplacePrizeRules(ctx context.Context, poolID string, rules []domain.PrizeRule) ([]domain.PrizeRule, error) {
	return s.replacePrizes(ctx, poolID, rules)
}

func (s poolRepositoryStub) ReplacePrizeConfiguration(ctx context.Context, poolID string, percentage float64, rules []domain.PrizeRule, updatedAt time.Time) ([]domain.PrizeRule, error) {
	if s.replacePrizeConfig == nil {
		return s.replacePrizes(ctx, poolID, rules)
	}
	return s.replacePrizeConfig(ctx, poolID, percentage, rules, updatedAt)
}

func (s poolRepositoryStub) ListPayments(ctx context.Context, poolID string) ([]domain.Payment, error) {
	return s.listPayments(ctx, poolID)
}

func (s poolRepositoryStub) UpsertPayment(ctx context.Context, payment domain.Payment) (domain.Payment, error) {
	return s.upsertPayment(ctx, payment)
}

func TestPoolServiceCreatePool(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	var createdPool domain.Pool
	var owner domain.PoolParticipant
	service := NewPoolService(poolRepositoryStub{
		create: func(_ context.Context, pool domain.Pool, participant domain.PoolParticipant) (domain.Pool, error) {
			createdPool = pool
			owner = participant
			pool.ID = "pool-id"
			pool.Theme.ID = "theme-id"
			pool.Theme.PoolID = pool.ID
			participant.ID = "participant-id"
			participant.PoolID = pool.ID
			pool.Participants = []domain.PoolParticipant{participant}
			return pool, nil
		},
	}, tournamentRepositoryStub{
		get: func(_ context.Context, slug string) (domain.Tournament, error) {
			if slug != "fifa-world-cup-2026" {
				t.Fatalf("CreatePool did not normalize tournament slug: %s", slug)
			}
			return domain.Tournament{ID: "tournament-id"}, nil
		},
	})
	service.now = func() time.Time { return now }
	service.inviteCode = func() (string, error) { return "abc123", nil }

	pool, err := service.CreatePool(context.Background(), ports.CreatePoolInput{
		TournamentSlug:             " FIFA-WORLD-CUP-2026 ",
		Name:                       " Mundial de la oficina ",
		Description:                "  Amigos del trabajo  ",
		EntryFeeCents:              5000000,
		Currency:                   "",
		PredictionCloseHoursBefore: 6,
		Theme: ports.PoolThemeInput{
			DisplayName:    "  Oficina FC  ",
			LogoURL:        "https://cdn.example.com/logo.png",
			BannerURL:      "/assets/banner.png",
			MascotURL:      "",
			PrimaryColor:   "#0f766e",
			SecondaryColor: "#111827",
			AccentColor:    "#f59e0b",
		},
		CreatedByUserID: " user-id ",
	})
	if err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}

	if pool.ID != "pool-id" || pool.InviteCode != "ABC123" {
		t.Fatalf("CreatePool returned unexpected pool: %#v", pool)
	}
	if createdPool.Name != "Mundial de la oficina" || createdPool.Description != "Amigos del trabajo" {
		t.Fatalf("CreatePool did not trim text fields: %#v", createdPool)
	}
	if createdPool.TournamentID != "tournament-id" || createdPool.Currency != "COP" {
		t.Fatalf("CreatePool assigned unexpected tournament/currency: %#v", createdPool)
	}
	if createdPool.CollectionResponsibleUserID != "user-id" || createdPool.CreatedBy != "user-id" {
		t.Fatalf("CreatePool assigned unexpected owner metadata: %#v", createdPool)
	}
	if createdPool.EntryFeeCents != 5000000 || createdPool.PredictionCloseHoursBefore != 6 {
		t.Fatalf("CreatePool assigned unexpected settings: %#v", createdPool)
	}
	if !createdPool.CreatedAt.Equal(now) || !createdPool.UpdatedAt.Equal(now) {
		t.Fatalf("CreatePool assigned unexpected timestamps: %#v", createdPool)
	}
	if createdPool.Theme.DisplayName != "Oficina FC" || createdPool.Theme.PrimaryColor != "#0F766E" {
		t.Fatalf("CreatePool assigned unexpected theme: %#v", createdPool.Theme)
	}
	if createdPool.Theme.LogoURL != "https://cdn.example.com/logo.png" || createdPool.Theme.BannerURL != "/assets/banner.png" {
		t.Fatalf("CreatePool assigned unexpected theme assets: %#v", createdPool.Theme)
	}
	if len(createdPool.ScoringRules) != 5 ||
		createdPool.ScoringRules[0].Code != domain.ScoringRuleExactScore ||
		createdPool.ScoringRules[0].Points != 5 ||
		!createdPool.ScoringRules[0].Enabled ||
		createdPool.ScoringRules[1].Code != domain.ScoringRuleScoreDifference ||
		createdPool.ScoringRules[1].Points != 2 ||
		!createdPool.ScoringRules[1].Enabled ||
		createdPool.ScoringRules[2].Code != domain.ScoringRuleMatchResult ||
		createdPool.ScoringRules[2].Points != 3 ||
		!createdPool.ScoringRules[2].Enabled ||
		createdPool.ScoringRules[3].Code != domain.ScoringRuleGroupPositionExact ||
		createdPool.ScoringRules[3].Points != 2 ||
		!createdPool.ScoringRules[3].Enabled ||
		createdPool.ScoringRules[4].Code != domain.ScoringRuleUnderdogBonus ||
		createdPool.ScoringRules[4].Points != 2 ||
		createdPool.ScoringRules[4].Enabled {
		t.Fatalf("CreatePool assigned unexpected scoring rules: %#v", createdPool.ScoringRules)
	}
	if !createdPool.Theme.CreatedAt.Equal(now) || !createdPool.Theme.UpdatedAt.Equal(now) {
		t.Fatalf("CreatePool assigned unexpected theme timestamps: %#v", createdPool.Theme)
	}
	if owner.Role != domain.PoolParticipantRoleAdmin || owner.PaymentStatus != domain.PaymentStatusPending || !owner.PrizeEligible {
		t.Fatalf("CreatePool assigned unexpected owner participant: %#v", owner)
	}
	if owner.UserID != "user-id" || !owner.JoinedAt.Equal(now) {
		t.Fatalf("CreatePool assigned unexpected owner participant metadata: %#v", owner)
	}
}

func TestPoolServiceCreatePoolUsesProvidedCurrencyAndCollector(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		create: func(_ context.Context, pool domain.Pool, _ domain.PoolParticipant) (domain.Pool, error) {
			return pool, nil
		},
	}, tournamentRepositoryStub{
		get: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{ID: "tournament-id"}, nil
		},
	})
	service.inviteCode = func() (string, error) { return "invite", nil }

	pool, err := service.CreatePool(context.Background(), ports.CreatePoolInput{
		TournamentSlug:              "world-cup",
		Name:                        "Pool",
		Currency:                    " usd ",
		CollectionResponsibleUserID: "collector-id",
		CreatedByUserID:             "user-id",
	})
	if err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}
	if pool.Currency != "USD" || pool.CollectionResponsibleUserID != "collector-id" {
		t.Fatalf("CreatePool returned unexpected pool: %#v", pool)
	}
	if pool.Theme.DisplayName != "Pool" || pool.Theme.PrimaryColor != "#0F766E" || pool.Theme.AccentColor != "#F59E0B" {
		t.Fatalf("CreatePool returned unexpected default theme: %#v", pool.Theme)
	}
}

func TestPoolServiceCreatePoolInheritsTournamentThemeTemplate(t *testing.T) {
	var createdPool domain.Pool
	service := NewPoolService(poolRepositoryStub{
		create: func(_ context.Context, pool domain.Pool, participant domain.PoolParticipant) (domain.Pool, error) {
			createdPool = pool
			pool.ID = "pool-id"
			pool.Theme.ID = "theme-id"
			pool.Theme.PoolID = pool.ID
			pool.Participants = []domain.PoolParticipant{participant}
			return pool, nil
		},
	}, tournamentRepositoryStub{
		get: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{
				ID: "tournament-id",
				ThemeTemplate: domain.TournamentTheme{
					LogoURL:        "https://cdn.example.com/world-cup-logo.png",
					BannerURL:      "/assets/world-cup-banner.png",
					MascotURL:      "https://cdn.example.com/mascot.png",
					PrimaryColor:   "#007A3D",
					SecondaryColor: "#101828",
					AccentColor:    "#C8A45D",
				},
			}, nil
		},
	})
	service.inviteCode = func() (string, error) { return "abc123", nil }

	pool, err := service.CreatePool(context.Background(), ports.CreatePoolInput{
		TournamentSlug:             "fifa-world-cup-2026",
		Name:                       "Oficina",
		EntryFeeCents:              0,
		PredictionCloseHoursBefore: 6,
		CreatedByUserID:            "user-id",
	})
	if err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}

	if pool.Theme.DisplayName != "Oficina" || createdPool.Theme.DisplayName != "Oficina" {
		t.Fatalf("CreatePool should keep pool name as display name, got %#v", createdPool.Theme)
	}
	if createdPool.Theme.LogoURL != "https://cdn.example.com/world-cup-logo.png" ||
		createdPool.Theme.BannerURL != "/assets/world-cup-banner.png" ||
		createdPool.Theme.MascotURL != "https://cdn.example.com/mascot.png" ||
		createdPool.Theme.PrimaryColor != "#007A3D" ||
		createdPool.Theme.SecondaryColor != "#101828" ||
		createdPool.Theme.AccentColor != "#C8A45D" {
		t.Fatalf("CreatePool did not inherit tournament theme template: %#v", createdPool.Theme)
	}
}

func TestPoolServiceCreatePoolRetriesInviteCodeCollisions(t *testing.T) {
	attempts := 0
	service := NewPoolService(poolRepositoryStub{
		create: func(_ context.Context, pool domain.Pool, _ domain.PoolParticipant) (domain.Pool, error) {
			attempts++
			if attempts == 1 {
				return domain.Pool{}, domain.ErrPoolInviteCodeAlreadyExists
			}
			return pool, nil
		},
	}, tournamentRepositoryStub{
		get: func(context.Context, string) (domain.Tournament, error) {
			return domain.Tournament{ID: "tournament-id"}, nil
		},
	})
	codes := []string{"duplicate", "fresh"}
	service.inviteCode = func() (string, error) {
		code := codes[0]
		codes = codes[1:]
		return code, nil
	}

	pool, err := service.CreatePool(context.Background(), ports.CreatePoolInput{
		TournamentSlug:  "world-cup",
		Name:            "Pool",
		CreatedByUserID: "user-id",
	})
	if err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}
	if pool.InviteCode != "FRESH" || attempts != 2 {
		t.Fatalf("CreatePool retry result = %#v attempts=%d", pool, attempts)
	}
}

func TestPoolServiceCreatePoolErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	inviteErr := errors.New("invite failed")
	tests := []struct {
		name    string
		input   ports.CreatePoolInput
		service PoolService
		wantErr error
	}{
		{
			name:    "invalid input",
			input:   ports.CreatePoolInput{TournamentSlug: "", Name: "", EntryFeeCents: -1, PredictionCloseHoursBefore: -1, CreatedByUserID: ""},
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "prediction close hours too large",
			input:   ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", PredictionCloseHoursBefore: domain.MaxPredictionCloseHoursBefore + 1, CreatedByUserID: "user-id"},
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "tournament error",
			input: ports.CreatePoolInput{TournamentSlug: "missing", Name: "Pool", CreatedByUserID: "user-id"},
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{
				get: func(context.Context, string) (domain.Tournament, error) {
					return domain.Tournament{}, domain.ErrTournamentNotFound
				},
			}),
			wantErr: domain.ErrTournamentNotFound,
		},
		{
			name:  "invite code error",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id"},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "", inviteErr }
				return service
			}(),
			wantErr: inviteErr,
		},
		{
			name:  "repository error",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id"},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{
					create: func(context.Context, domain.Pool, domain.PoolParticipant) (domain.Pool, error) {
						return domain.Pool{}, repositoryErr
					},
				}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "invite", nil }
				return service
			}(),
			wantErr: repositoryErr,
		},
		{
			name:  "invite code collisions exhausted",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id"},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{
					create: func(context.Context, domain.Pool, domain.PoolParticipant) (domain.Pool, error) {
						return domain.Pool{}, domain.ErrPoolInviteCodeAlreadyExists
					},
				}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "invite", nil }
				return service
			}(),
			wantErr: domain.ErrPoolInviteCodeAlreadyExists,
		},
		{
			name:  "invalid theme color",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id", Theme: ports.PoolThemeInput{PrimaryColor: "red"}},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "invite", nil }
				return service
			}(),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "invalid theme asset url",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id", Theme: ports.PoolThemeInput{LogoURL: "javascript:alert(1)"}},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "invite", nil }
				return service
			}(),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "invalid protocol relative theme asset url",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id", Theme: ports.PoolThemeInput{BannerURL: "//cdn.example.com/banner.png"}},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "invite", nil }
				return service
			}(),
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:  "invalid theme display name",
			input: ports.CreatePoolInput{TournamentSlug: "world-cup", Name: "Pool", CreatedByUserID: "user-id", Theme: ports.PoolThemeInput{DisplayName: "<script>"}},
			service: func() PoolService {
				service := NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{
					get: func(context.Context, string) (domain.Tournament, error) {
						return domain.Tournament{ID: "tournament-id"}, nil
					},
				})
				service.inviteCode = func() (string, error) { return "invite", nil }
				return service
			}(),
			wantErr: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.CreatePool(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreatePool error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceUpdatePoolTheme(t *testing.T) {
	now := time.Date(2026, time.June, 5, 10, 0, 0, 0, time.UTC)
	createdAt := now.Add(-time.Hour)
	getCalls := 0
	var updatedTheme domain.PoolTheme
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("UpdatePoolTheme did not trim inputs: %q %q", id, userID)
			}
			getCalls++
			return domain.Pool{
				ID:              "pool-id",
				Name:            "Oficina",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Theme: domain.PoolTheme{
					ID:             "theme-id",
					PoolID:         "pool-id",
					DisplayName:    "Viejo",
					PrimaryColor:   "#0F766E",
					SecondaryColor: "#111827",
					AccentColor:    "#F59E0B",
					CreatedAt:      createdAt,
					UpdatedAt:      createdAt,
				},
			}, nil
		},
		updateTheme: func(_ context.Context, poolID string, theme domain.PoolTheme) error {
			if poolID != "pool-id" {
				t.Fatalf("UpdateTheme poolID = %q, want pool-id", poolID)
			}
			updatedTheme = theme
			return nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	pool, err := service.UpdatePoolTheme(context.Background(), ports.UpdatePoolThemeInput{
		PoolID: " pool-id ",
		UserID: " admin-id ",
		Theme: ports.PoolThemeInput{
			DisplayName:    " Mundialistas ",
			LogoURL:        " https://cdn.example.com/logo.png ",
			BannerURL:      " /assets/banner.png ",
			MascotURL:      "",
			PrimaryColor:   "#007a3d",
			SecondaryColor: "#101828",
			AccentColor:    "#c8a45d",
		},
	})
	if err != nil {
		t.Fatalf("UpdatePoolTheme returned error: %v", err)
	}

	if updatedTheme.ID != "theme-id" || updatedTheme.PoolID != "pool-id" {
		t.Fatalf("UpdatePoolTheme did not preserve theme identity: %#v", updatedTheme)
	}
	if updatedTheme.DisplayName != "Mundialistas" ||
		updatedTheme.LogoURL != "https://cdn.example.com/logo.png" ||
		updatedTheme.BannerURL != "/assets/banner.png" ||
		updatedTheme.PrimaryColor != "#007A3D" ||
		updatedTheme.SecondaryColor != "#101828" ||
		updatedTheme.AccentColor != "#C8A45D" {
		t.Fatalf("UpdatePoolTheme normalized unexpected theme: %#v", updatedTheme)
	}
	if !updatedTheme.CreatedAt.Equal(createdAt) || !updatedTheme.UpdatedAt.Equal(now) {
		t.Fatalf("UpdatePoolTheme timestamps = %v/%v, want %v/%v", updatedTheme.CreatedAt, updatedTheme.UpdatedAt, createdAt, now)
	}
	if getCalls != 2 {
		t.Fatalf("GetByIDForUser calls = %d, want 2", getCalls)
	}
	if pool.ID != "pool-id" {
		t.Fatalf("UpdatePoolTheme returned unexpected pool: %#v", pool)
	}
}

func TestPoolServiceUpdatePoolThemeErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	validInput := ports.UpdatePoolThemeInput{
		PoolID: "pool-id",
		UserID: "admin-id",
		Theme:  ports.PoolThemeInput{DisplayName: "Tema"},
	}
	tests := []struct {
		name    string
		service PoolService
		input   ports.UpdatePoolThemeInput
		wantErr error
	}{
		{
			name:    "blank input",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpdatePoolThemeInput{},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "repository get",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
		{
			name: "not admin",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: domain.ErrForbidden,
		},
		{
			name: "invalid theme",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input: ports.UpdatePoolThemeInput{
				PoolID: "pool-id",
				UserID: "admin-id",
				Theme:  ports.PoolThemeInput{LogoURL: "javascript:alert(1)"},
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "repository update",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				updateTheme: func(context.Context, string, domain.PoolTheme) error {
					return repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.UpdatePoolTheme(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdatePoolTheme error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceListUserPools(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		list: func(_ context.Context, userID string) ([]domain.Pool, error) {
			if userID != "user-id" {
				t.Fatalf("ListUserPools did not trim userID: %q", userID)
			}
			return []domain.Pool{{ID: "pool-id"}}, nil
		},
	}, tournamentRepositoryStub{})

	pools, err := service.ListUserPools(context.Background(), " user-id ")
	if err != nil {
		t.Fatalf("ListUserPools returned error: %v", err)
	}
	if len(pools) != 1 || pools[0].ID != "pool-id" {
		t.Fatalf("ListUserPools returned unexpected pools: %#v", pools)
	}
}

func TestPoolServiceListUserPoolsErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		list: func(context.Context, string) ([]domain.Pool, error) {
			return nil, repositoryErr
		},
	}, tournamentRepositoryStub{})

	if _, err := service.ListUserPools(context.Background(), " "); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank user error = %v", err)
	}
	if _, err := service.ListUserPools(context.Background(), "user-id"); !errors.Is(err, repositoryErr) {
		t.Fatalf("repository error = %v", err)
	}
}

func TestPoolServiceGetUserPool(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("GetUserPool did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{ID: id}, nil
		},
	}, tournamentRepositoryStub{})

	pool, err := service.GetUserPool(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("GetUserPool returned error: %v", err)
	}
	if pool.ID != "pool-id" {
		t.Fatalf("GetUserPool returned unexpected pool: %#v", pool)
	}
}

func TestPoolServiceGetUserPoolErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{}, repositoryErr
		},
	}, tournamentRepositoryStub{})

	if _, err := service.GetUserPool(context.Background(), " ", "user-id"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank pool id error = %v", err)
	}
	if _, err := service.GetUserPool(context.Background(), "pool-id", " "); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank user id error = %v", err)
	}
	if _, err := service.GetUserPool(context.Background(), "pool-id", "user-id"); !errors.Is(err, repositoryErr) {
		t.Fatalf("repository error = %v", err)
	}
}

func TestPoolServiceListPoolScoringRules(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("ListPoolScoringRules did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{ID: id}, nil
		},
		listScoring: func(_ context.Context, poolID string) ([]domain.ScoringRule, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListScoringRules pool id = %q, want pool-id", poolID)
			}
			return []domain.ScoringRule{{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: false}}, nil
		},
	}, tournamentRepositoryStub{})

	rules, err := service.ListPoolScoringRules(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListPoolScoringRules returned error: %v", err)
	}
	if len(rules) != 5 ||
		rules[0].Code != domain.ScoringRuleExactScore ||
		rules[0].Points != 7 ||
		rules[0].Enabled ||
		rules[1].Code != domain.ScoringRuleScoreDifference ||
		rules[1].Points != 2 ||
		!rules[1].Enabled ||
		rules[2].Code != domain.ScoringRuleMatchResult ||
		rules[2].Points != 3 ||
		!rules[2].Enabled ||
		rules[3].Code != domain.ScoringRuleGroupPositionExact ||
		rules[3].Points != 2 ||
		!rules[3].Enabled ||
		rules[4].Code != domain.ScoringRuleUnderdogBonus ||
		rules[4].Points != 2 ||
		rules[4].Enabled {
		t.Fatalf("ListPoolScoringRules returned unexpected rules: %#v", rules)
	}
}

func TestPoolServiceListPoolScoringRulesDefaultsWhenEmpty(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id"}, nil
		},
		listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
			return nil, nil
		},
	}, tournamentRepositoryStub{})

	rules, err := service.ListPoolScoringRules(context.Background(), "pool-id", "user-id")
	if err != nil {
		t.Fatalf("ListPoolScoringRules returned error: %v", err)
	}
	if len(rules) != 5 || rules[0].Points != 5 || rules[1].Code != domain.ScoringRuleScoreDifference || rules[1].Points != 2 || rules[2].Points != 3 || rules[4].Code != domain.ScoringRuleUnderdogBonus || rules[4].Enabled {
		t.Fatalf("ListPoolScoringRules defaults = %#v", rules)
	}
}

func TestPoolServiceListPoolScoringRulesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id"}, nil
		},
		listScoring: func(context.Context, string) ([]domain.ScoringRule, error) {
			return nil, repositoryErr
		},
	}, tournamentRepositoryStub{})

	if _, err := service.ListPoolScoringRules(context.Background(), " ", "user-id"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank pool id error = %v", err)
	}
	if _, err := service.ListPoolScoringRules(context.Background(), "pool-id", " "); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank user id error = %v", err)
	}
	if _, err := service.ListPoolScoringRules(context.Background(), "pool-id", "user-id"); !errors.Is(err, repositoryErr) {
		t.Fatalf("repository error = %v", err)
	}
}

func TestPoolServiceUpdatePoolScoringRules(t *testing.T) {
	var replacedRules []domain.ScoringRule
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("UpdatePoolScoringRules did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{ID: id, CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
		replaceScoring: func(_ context.Context, poolID string, rules []domain.ScoringRule) ([]domain.ScoringRule, error) {
			if poolID != "pool-id" {
				t.Fatalf("ReplaceScoringRules pool id = %q, want pool-id", poolID)
			}
			replacedRules = rules
			return rules, nil
		},
	}, tournamentRepositoryStub{})

	rules, err := service.UpdatePoolScoringRules(context.Background(), ports.UpdateScoringRulesInput{
		PoolID: " pool-id ",
		UserID: " user-id ",
		Rules: []ports.ScoringRuleInput{
			{Code: " exact_score ", Points: 7, Enabled: false},
		},
	})
	if err != nil {
		t.Fatalf("UpdatePoolScoringRules returned error: %v", err)
	}
	if len(rules) != 5 || len(replacedRules) != 5 {
		t.Fatalf("UpdatePoolScoringRules returned unexpected rules: %#v replaced=%#v", rules, replacedRules)
	}
	if rules[0].Code != domain.ScoringRuleExactScore || rules[0].Points != 7 || rules[0].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not apply custom exact score: %#v", rules)
	}
	if rules[1].Code != domain.ScoringRuleScoreDifference || rules[1].Points != 2 || !rules[1].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not preserve default score difference: %#v", rules)
	}
	if rules[2].Code != domain.ScoringRuleMatchResult || rules[2].Points != 3 || !rules[2].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not preserve default match result: %#v", rules)
	}
	if rules[3].Code != domain.ScoringRuleGroupPositionExact || rules[3].Points != 2 || !rules[3].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not preserve default group position: %#v", rules)
	}
	if rules[4].Code != domain.ScoringRuleUnderdogBonus || rules[4].Points != 2 || rules[4].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not preserve disabled underdog bonus: %#v", rules)
	}
}

func TestPoolServiceUpdatePoolScoringRulesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	tests := []struct {
		name    string
		service PoolService
		input   ports.UpdateScoringRulesInput
		wantErr error
	}{
		{
			name:    "blank input",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpdateScoringRulesInput{},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "not admin",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdateScoringRulesInput{PoolID: "pool-id", UserID: "user-id", Rules: []ports.ScoringRuleInput{{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: true}}},
			wantErr: domain.ErrForbidden,
		},
		{
			name: "invalid code",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdateScoringRulesInput{PoolID: "pool-id", UserID: "user-id", Rules: []ports.ScoringRuleInput{{Code: "unknown", Points: 7, Enabled: true}}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "duplicate code",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input: ports.UpdateScoringRulesInput{PoolID: "pool-id", UserID: "user-id", Rules: []ports.ScoringRuleInput{
				{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: true},
				{Code: domain.ScoringRuleExactScore, Points: 8, Enabled: true},
			}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid points",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdateScoringRulesInput{PoolID: "pool-id", UserID: "user-id", Rules: []ports.ScoringRuleInput{{Code: domain.ScoringRuleExactScore, Points: domain.MaxScoringRulePoints + 1, Enabled: true}}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "repository get",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdateScoringRulesInput{PoolID: "pool-id", UserID: "user-id", Rules: []ports.ScoringRuleInput{{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: true}}},
			wantErr: repositoryErr,
		},
		{
			name: "repository replace",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				replaceScoring: func(context.Context, string, []domain.ScoringRule) ([]domain.ScoringRule, error) {
					return nil, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdateScoringRulesInput{PoolID: "pool-id", UserID: "user-id", Rules: []ports.ScoringRuleInput{{Code: domain.ScoringRuleExactScore, Points: 7, Enabled: true}}},
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.UpdatePoolScoringRules(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdatePoolScoringRules error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceUpdatePoolPredictionSettings(t *testing.T) {
	now := time.Date(2026, time.June, 4, 12, 0, 0, 0, time.UTC)
	var updatedPoolID string
	var updatedPredictionMode domain.PredictionMode
	var updatedScoringMode domain.MatchResultScoringMode
	var updatedAt time.Time
	getCalls := 0
	activityChecks := 0
	service := NewPoolServiceWithPredictionActivity(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("UpdatePoolPredictionSettings did not trim inputs: %q %q", id, userID)
			}
			getCalls++
			return domain.Pool{
				ID:                     id,
				CurrentUserRole:        domain.PoolParticipantRoleAdmin,
				PredictionMode:         updatedPredictionMode,
				MatchResultScoringMode: updatedScoringMode,
			}, nil
		},
		updateSettings: func(_ context.Context, poolID string, predictionMode domain.PredictionMode, matchResultScoringMode domain.MatchResultScoringMode, value time.Time) error {
			updatedPoolID = poolID
			updatedPredictionMode = predictionMode
			updatedScoringMode = matchResultScoringMode
			updatedAt = value
			return nil
		},
	}, tournamentRepositoryStub{}, predictionActivityReaderStub{
		hasActivity: func(_ context.Context, poolID string) (bool, error) {
			if poolID != "pool-id" {
				t.Fatalf("HasPoolPredictionActivity poolID = %q, want pool-id", poolID)
			}
			activityChecks++
			return false, nil
		},
	})
	service.now = func() time.Time { return now }

	pool, err := service.UpdatePoolPredictionSettings(context.Background(), ports.UpdatePredictionSettingsInput{
		PoolID:                 " pool-id ",
		UserID:                 " admin-id ",
		PredictionMode:         " outcome ",
		MatchResultScoringMode: " cumulative ",
	})
	if err != nil {
		t.Fatalf("UpdatePoolPredictionSettings returned error: %v", err)
	}
	if updatedPoolID != "pool-id" || updatedPredictionMode != domain.PredictionModeOutcome || updatedScoringMode != domain.MatchResultScoringModeCumulative {
		t.Fatalf("UpdatePredictionSettings input = %q/%q/%q", updatedPoolID, updatedPredictionMode, updatedScoringMode)
	}
	if !updatedAt.Equal(now) {
		t.Fatalf("UpdatePredictionSettings updatedAt = %v, want %v", updatedAt, now)
	}
	if getCalls != 2 {
		t.Fatalf("GetByIDForUser calls = %d, want 2", getCalls)
	}
	if activityChecks != 1 {
		t.Fatalf("HasPoolPredictionActivity calls = %d, want 1", activityChecks)
	}
	if pool.PredictionMode != domain.PredictionModeOutcome || pool.MatchResultScoringMode != domain.MatchResultScoringModeCumulative {
		t.Fatalf("UpdatePoolPredictionSettings returned pool = %#v", pool)
	}
}

func TestPoolServiceUpdatePoolPredictionSettingsAllowsNoopWhenActivityExists(t *testing.T) {
	var checkedActivity bool
	var updated bool
	service := NewPoolServiceWithPredictionActivity(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:                     "pool-id",
				CurrentUserRole:        domain.PoolParticipantRoleAdmin,
				PredictionMode:         domain.PredictionModeOutcome,
				MatchResultScoringMode: domain.MatchResultScoringModeCumulative,
			}, nil
		},
		updateSettings: func(context.Context, string, domain.PredictionMode, domain.MatchResultScoringMode, time.Time) error {
			updated = true
			return nil
		},
	}, tournamentRepositoryStub{}, predictionActivityReaderStub{
		hasActivity: func(context.Context, string) (bool, error) {
			checkedActivity = true
			return true, nil
		},
	})

	pool, err := service.UpdatePoolPredictionSettings(context.Background(), ports.UpdatePredictionSettingsInput{
		PoolID:                 "pool-id",
		UserID:                 "admin-id",
		PredictionMode:         string(domain.PredictionModeOutcome),
		MatchResultScoringMode: string(domain.MatchResultScoringModeCumulative),
	})
	if err != nil {
		t.Fatalf("UpdatePoolPredictionSettings returned error: %v", err)
	}
	if pool.PredictionMode != domain.PredictionModeOutcome || pool.MatchResultScoringMode != domain.MatchResultScoringModeCumulative {
		t.Fatalf("UpdatePoolPredictionSettings returned pool = %#v", pool)
	}
	if checkedActivity {
		t.Fatalf("UpdatePoolPredictionSettings should not check activity for noop")
	}
	if updated {
		t.Fatalf("UpdatePoolPredictionSettings should not persist noop")
	}
}

func TestPoolServiceUpdatePoolPredictionSettingsErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	activityErr := errors.New("activity failed")
	validInput := ports.UpdatePredictionSettingsInput{
		PoolID:                 "pool-id",
		UserID:                 "admin-id",
		PredictionMode:         string(domain.PredictionModeOutcome),
		MatchResultScoringMode: string(domain.MatchResultScoringModeCumulative),
	}
	tests := []struct {
		name    string
		service PoolService
		input   ports.UpdatePredictionSettingsInput
		wantErr error
	}{
		{
			name:    "blank input",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpdatePredictionSettingsInput{},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "not admin",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: domain.ErrForbidden,
		},
		{
			name: "invalid prediction mode",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input: ports.UpdatePredictionSettingsInput{
				PoolID:                 "pool-id",
				UserID:                 "admin-id",
				PredictionMode:         "goals",
				MatchResultScoringMode: string(domain.MatchResultScoringModeCumulative),
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid scoring mode",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input: ports.UpdatePredictionSettingsInput{
				PoolID:                 "pool-id",
				UserID:                 "admin-id",
				PredictionMode:         string(domain.PredictionModeOutcome),
				MatchResultScoringMode: "both",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "repository get",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
		{
			name: "repository update",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				updateSettings: func(context.Context, string, domain.PredictionMode, domain.MatchResultScoringMode, time.Time) error {
					return repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
		{
			name: "activity locked",
			service: NewPoolServiceWithPredictionActivity(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}, predictionActivityReaderStub{
				hasActivity: func(context.Context, string) (bool, error) {
					return true, nil
				},
			}),
			input:   validInput,
			wantErr: domain.ErrPredictionSettingsLocked,
		},
		{
			name: "activity error",
			service: NewPoolServiceWithPredictionActivity(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}, predictionActivityReaderStub{
				hasActivity: func(context.Context, string) (bool, error) {
					return false, activityErr
				},
			}),
			input:   validInput,
			wantErr: activityErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.UpdatePoolPredictionSettings(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdatePoolPredictionSettings error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceListPoolPrizeRules(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "user-id" {
				t.Fatalf("ListPoolPrizeRules did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{ID: id}, nil
		},
		listPrizes: func(_ context.Context, poolID string) ([]domain.PrizeRule, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListPrizeRules pool id = %q, want pool-id", poolID)
			}
			return []domain.PrizeRule{{PoolID: poolID, Type: domain.PrizeRuleRanking, Position: 1, Percentage: 100, Currency: "COP", Description: "Ganador"}}, nil
		},
	}, tournamentRepositoryStub{})

	rules, err := service.ListPoolPrizeRules(context.Background(), " pool-id ", " user-id ")
	if err != nil {
		t.Fatalf("ListPoolPrizeRules returned error: %v", err)
	}
	if len(rules) != 1 || rules[0].Position != 1 || rules[0].Percentage != 100 {
		t.Fatalf("ListPoolPrizeRules returned unexpected rules: %#v", rules)
	}
}

func TestPoolServiceListPoolPrizeRulesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id"}, nil
		},
		listPrizes: func(context.Context, string) ([]domain.PrizeRule, error) {
			return nil, repositoryErr
		},
	}, tournamentRepositoryStub{})

	if _, err := service.ListPoolPrizeRules(context.Background(), " ", "user-id"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank pool id error = %v", err)
	}
	if _, err := service.ListPoolPrizeRules(context.Background(), "pool-id", " "); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank user id error = %v", err)
	}
	if _, err := service.ListPoolPrizeRules(context.Background(), "pool-id", "user-id"); !errors.Is(err, repositoryErr) {
		t.Fatalf("repository error = %v", err)
	}
}

func TestPoolServiceUpdatePoolPrizeRules(t *testing.T) {
	var replacedRules []domain.PrizeRule
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("UpdatePoolPrizeRules did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{ID: id, Currency: "cop", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
		},
		replacePrizeConfig: func(_ context.Context, poolID string, percentage float64, rules []domain.PrizeRule, _ time.Time) ([]domain.PrizeRule, error) {
			if poolID != "pool-id" {
				t.Fatalf("ReplacePrizeConfiguration pool id = %q, want pool-id", poolID)
			}
			if percentage != domain.DefaultPrizePoolPercentage {
				t.Fatalf("ReplacePrizeConfiguration percentage = %v, want %v", percentage, domain.DefaultPrizePoolPercentage)
			}
			replacedRules = rules
			return rules, nil
		},
	}, tournamentRepositoryStub{})

	rules, err := service.UpdatePoolPrizeRules(context.Background(), ports.UpdatePrizeRulesInput{
		PoolID: " pool-id ",
		UserID: " admin-id ",
		Rules: []ports.PrizeRuleInput{
			{Position: 2, Percentage: 30.555, Description: "Segundo lugar"},
			{Position: 1, Percentage: 69.445},
		},
	})
	if err != nil {
		t.Fatalf("UpdatePoolPrizeRules returned error: %v", err)
	}
	if len(rules) != 2 || len(replacedRules) != 2 {
		t.Fatalf("UpdatePoolPrizeRules returned unexpected rules: %#v replaced=%#v", rules, replacedRules)
	}
	if rules[0].Position != 1 || rules[0].Percentage != 69.445 || rules[0].Description != "Posicion 1" || rules[0].Currency != "COP" {
		t.Fatalf("UpdatePoolPrizeRules first rule = %#v", rules[0])
	}
	if rules[1].Position != 2 || rules[1].Percentage != 30.555 || rules[1].Description != "Segundo lugar" {
		t.Fatalf("UpdatePoolPrizeRules second rule = %#v", rules[1])
	}
}

func TestPoolServiceUpdatePoolPrizeRulesErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	validInput := ports.UpdatePrizeRulesInput{
		PoolID: "pool-id",
		UserID: "admin-id",
		Rules:  []ports.PrizeRuleInput{{Position: 1, Percentage: 100, Description: "Ganador"}},
	}
	tests := []struct {
		name    string
		service PoolService
		input   ports.UpdatePrizeRulesInput
		wantErr error
	}{
		{
			name:    "blank input",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpdatePrizeRulesInput{},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "not admin",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: domain.ErrForbidden,
		},
		{
			name: "duplicate position",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input: ports.UpdatePrizeRulesInput{PoolID: "pool-id", UserID: "admin-id", Rules: []ports.PrizeRuleInput{
				{Position: 1, Percentage: 60},
				{Position: 1, Percentage: 40},
			}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid total percentage",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdatePrizeRulesInput{PoolID: "pool-id", UserID: "admin-id", Rules: []ports.PrizeRuleInput{{Position: 1, Percentage: 99}}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "near miss total percentage",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdatePrizeRulesInput{PoolID: "pool-id", UserID: "admin-id", Rules: []ports.PrizeRuleInput{{Position: 1, Percentage: 99.999}}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "not a number percentage",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdatePrizeRulesInput{PoolID: "pool-id", UserID: "admin-id", Rules: []ports.PrizeRuleInput{{Position: 1, Percentage: math.NaN()}}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid description",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   ports.UpdatePrizeRulesInput{PoolID: "pool-id", UserID: "admin-id", Rules: []ports.PrizeRuleInput{{Position: 1, Percentage: 100, Description: "<script>"}}},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "get error",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
		{
			name: "replace error",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				replacePrizeConfig: func(context.Context, string, float64, []domain.PrizeRule, time.Time) ([]domain.PrizeRule, error) {
					return nil, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.UpdatePoolPrizeRules(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdatePoolPrizeRules error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceGetPoolPrizePreview(t *testing.T) {
	var listedPrizePoolID string
	var listedPaymentPoolID string
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "participant-id" {
				t.Fatalf("GetPoolPrizePreview did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{ID: id, Currency: "COP", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
		},
		listPrizes: func(_ context.Context, poolID string) ([]domain.PrizeRule, error) {
			listedPrizePoolID = poolID
			return []domain.PrizeRule{
				{PoolID: poolID, Type: domain.PrizeRuleRanking, Position: 1, Percentage: 50, Currency: "COP", Description: "Primero"},
				{PoolID: poolID, Type: domain.PrizeRuleRanking, Position: 2, Percentage: 30, Currency: "COP", Description: "Segundo"},
				{PoolID: poolID, Type: domain.PrizeRuleRanking, Position: 3, Percentage: 20, Currency: "COP", Description: "Tercero"},
			}, nil
		},
		listPayments: func(_ context.Context, poolID string) ([]domain.Payment, error) {
			listedPaymentPoolID = poolID
			return []domain.Payment{
				{PoolID: poolID, UserID: "user-1", AmountCents: 5001, Status: domain.PaymentStatusConfirmed},
				{PoolID: poolID, UserID: "user-2", AmountCents: 5000, Status: domain.PaymentStatusConfirmed},
				{PoolID: poolID, UserID: "user-3", AmountCents: 5000, Status: domain.PaymentStatusPending},
			}, nil
		},
	}, tournamentRepositoryStub{})

	preview, err := service.GetPoolPrizePreview(context.Background(), " pool-id ", " participant-id ")
	if err != nil {
		t.Fatalf("GetPoolPrizePreview returned error: %v", err)
	}
	if listedPrizePoolID != "pool-id" || listedPaymentPoolID != "pool-id" {
		t.Fatalf("preview repositories called with %q/%q, want pool-id", listedPrizePoolID, listedPaymentPoolID)
	}
	if preview.PoolID != "pool-id" || preview.Currency != "COP" || preview.ConfirmedTotalCents != 10001 || len(preview.Payouts) != 3 {
		t.Fatalf("GetPoolPrizePreview returned unexpected preview: %#v", preview)
	}
	if preview.Payouts[0].EstimatedAmountCents != 5001 || preview.Payouts[1].EstimatedAmountCents != 3000 || preview.Payouts[2].EstimatedAmountCents != 2000 {
		t.Fatalf("GetPoolPrizePreview payouts = %#v", preview.Payouts)
	}
}

func TestPoolServiceGetPoolPrizePreviewErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id"}, nil
		},
		listPrizes: func(context.Context, string) ([]domain.PrizeRule, error) {
			return nil, repositoryErr
		},
	}, tournamentRepositoryStub{})

	if _, err := service.GetPoolPrizePreview(context.Background(), " ", "user-id"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank pool id error = %v", err)
	}
	if _, err := service.GetPoolPrizePreview(context.Background(), "pool-id", " "); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("blank user id error = %v", err)
	}
	if _, err := service.GetPoolPrizePreview(context.Background(), "pool-id", "user-id"); !errors.Is(err, repositoryErr) {
		t.Fatalf("repository error = %v", err)
	}

	paymentErr := errors.New("payments failed")
	service = NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{ID: "pool-id"}, nil
		},
		listPrizes: func(context.Context, string) ([]domain.PrizeRule, error) {
			return []domain.PrizeRule{{Position: 1, Percentage: 100}}, nil
		},
		listPayments: func(context.Context, string) ([]domain.Payment, error) {
			return nil, paymentErr
		},
	}, tournamentRepositoryStub{})
	if _, err := service.GetPoolPrizePreview(context.Background(), "pool-id", "user-id"); !errors.Is(err, paymentErr) {
		t.Fatalf("payments error = %v, want %v", err, paymentErr)
	}
}

func TestPoolServiceUpdatePoolRankingTiePolicy(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	var updatedPoolID string
	var updatedPolicy string
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("UpdatePoolRankingTiePolicy did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{
				ID:              id,
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
			}, nil
		},
		updateTiePolicy: func(_ context.Context, poolID string, policy string, updatedAt time.Time) error {
			updatedPoolID = poolID
			updatedPolicy = policy
			if !updatedAt.Equal(now) {
				t.Fatalf("updated at = %v, want %v", updatedAt, now)
			}
			return nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	pool, err := service.UpdatePoolRankingTiePolicy(context.Background(), ports.UpdateRankingTiePolicyInput{
		PoolID: " pool-id ",
		UserID: " admin-id ",
		Policy: " MANUAL ",
	})
	if err != nil {
		t.Fatalf("UpdatePoolRankingTiePolicy returned error: %v", err)
	}
	if updatedPoolID != "pool-id" || updatedPolicy != domain.RankingTiePolicyManual || pool.RankingTiePolicy != domain.RankingTiePolicyManual {
		t.Fatalf("unexpected ranking tie policy update: poolID=%q policy=%q pool=%#v", updatedPoolID, updatedPolicy, pool)
	}
}

func TestPoolServiceUpdatePoolRankingTiePolicyRejectsBlankPolicy(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			t.Fatal("GetByIDForUser should not be called for blank policy")
			return domain.Pool{}, nil
		},
		updateTiePolicy: func(context.Context, string, string, time.Time) error {
			t.Fatal("UpdateRankingTiePolicy should not be called for blank policy")
			return nil
		},
	}, tournamentRepositoryStub{})

	_, err := service.UpdatePoolRankingTiePolicy(context.Background(), ports.UpdateRankingTiePolicyInput{
		PoolID: "pool-id",
		UserID: "admin-id",
		Policy: " ",
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("blank policy error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestPoolServiceUpdatePoolRankingManualTiebreakersAllowsClearingDecisions(t *testing.T) {
	now := time.Date(2026, time.June, 6, 10, 0, 0, 0, time.UTC)
	var receivedDecisions []domain.RankingManualTiebreaker
	var receivedAudit domain.RankingManualTiebreakerAuditLog
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("GetByIDForUser = %q/%q, want pool-id/admin-id", id, userID)
			}
			return domain.Pool{
				ID:              "pool-id",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants: []domain.PoolParticipant{
					{UserID: "user-a"},
					{UserID: "user-b"},
				},
			}, nil
		},
		listManualTies: func(_ context.Context, poolID string) ([]domain.RankingManualTiebreaker, error) {
			if poolID != "pool-id" {
				t.Fatalf("ListRankingManualTiebreakers = %q, want pool-id", poolID)
			}
			return []domain.RankingManualTiebreaker{{PoolID: poolID, UserID: "user-a", Priority: 1}}, nil
		},
		replaceManualTies: func(_ context.Context, poolID string, decisions []domain.RankingManualTiebreaker, audit domain.RankingManualTiebreakerAuditLog) ([]domain.RankingManualTiebreaker, error) {
			if poolID != "pool-id" {
				t.Fatalf("ReplaceRankingManualTiebreakers = %q, want pool-id", poolID)
			}
			receivedDecisions = decisions
			receivedAudit = audit
			return decisions, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	decisions, err := service.UpdatePoolRankingManualTiebreakers(context.Background(), ports.UpdateRankingManualTiebreakersInput{
		PoolID:    "pool-id",
		UserID:    "admin-id",
		Reason:    "El empate ya no aplica",
		Decisions: []ports.RankingManualTiebreakerInput{},
	})
	if err != nil {
		t.Fatalf("UpdatePoolRankingManualTiebreakers returned error: %v", err)
	}
	if len(decisions) != 0 || len(receivedDecisions) != 0 {
		t.Fatalf("decisions were not cleared: returned=%#v received=%#v", decisions, receivedDecisions)
	}
	if receivedAudit.PoolID != "pool-id" || receivedAudit.ActorID != "admin-id" || receivedAudit.Reason != "El empate ya no aplica" {
		t.Fatalf("unexpected audit metadata: %#v", receivedAudit)
	}
	if len(receivedAudit.Previous) != 1 || len(receivedAudit.Current) != 0 {
		t.Fatalf("unexpected audit state: %#v", receivedAudit)
	}
}

func TestPoolServiceListPoolPayments(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	var listedPoolID string
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "collector-id" {
				t.Fatalf("ListPoolPayments did not trim inputs: %q %q", id, userID)
			}
			return domain.Pool{
				ID:                          id,
				Currency:                    "COP",
				CollectionResponsibleUserID: "collector-id",
				CurrentUserRole:             domain.PoolParticipantRoleParticipant,
			}, nil
		},
		listPayments: func(_ context.Context, poolID string) ([]domain.Payment, error) {
			listedPoolID = poolID
			return []domain.Payment{
				{ID: "payment-1", PoolID: poolID, UserID: "user-1", AmountCents: 5000000, Currency: "COP", Status: domain.PaymentStatusConfirmed, UpdatedAt: now.Add(time.Minute)},
				{ID: "payment-2", PoolID: poolID, UserID: "user-2", AmountCents: 5000000, Currency: "COP", Status: domain.PaymentStatusPending, UpdatedAt: now},
			}, nil
		},
	}, tournamentRepositoryStub{})

	collection, err := service.ListPoolPayments(context.Background(), " pool-id ", " collector-id ")
	if err != nil {
		t.Fatalf("ListPoolPayments returned error: %v", err)
	}
	if listedPoolID != "pool-id" {
		t.Fatalf("ListPayments pool id = %q, want pool-id", listedPoolID)
	}
	if collection.PoolID != "pool-id" || collection.Currency != "COP" || collection.ConfirmedTotalCents != 5000000 || len(collection.Payments) != 2 {
		t.Fatalf("ListPoolPayments returned unexpected collection: %#v", collection)
	}
}

func TestPoolServiceListPoolPaymentsErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	tests := []struct {
		name    string
		service PoolService
		poolID  string
		userID  string
		wantErr error
	}{
		{
			name:    "blank pool",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			poolID:  " ",
			userID:  "user-id",
			wantErr: domain.ErrUnauthorized,
		},
		{
			name:    "blank user",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			poolID:  "pool-id",
			userID:  " ",
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "get error",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			poolID:  "pool-id",
			userID:  "user-id",
			wantErr: repositoryErr,
		},
		{
			name: "not payment manager",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CollectionResponsibleUserID: "collector-id", CurrentUserRole: domain.PoolParticipantRoleParticipant}, nil
				},
			}, tournamentRepositoryStub{}),
			poolID:  "pool-id",
			userID:  "user-id",
			wantErr: domain.ErrForbidden,
		},
		{
			name: "list error",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin}, nil
				},
				listPayments: func(context.Context, string) ([]domain.Payment, error) {
					return nil, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			poolID:  "pool-id",
			userID:  "user-id",
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.ListPoolPayments(context.Background(), tt.poolID, tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ListPoolPayments error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceUpsertPoolPayment(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	var savedPayment domain.Payment
	service := NewPoolService(poolRepositoryStub{
		get: func(_ context.Context, id string, userID string) (domain.Pool, error) {
			if id != "pool-id" || userID != "admin-id" {
				t.Fatalf("UpsertPoolPayment did not trim lookup inputs: %q %q", id, userID)
			}
			return domain.Pool{
				ID:              id,
				Currency:        "COP",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants: []domain.PoolParticipant{
					{UserID: "admin-id", Role: domain.PoolParticipantRoleAdmin},
					{UserID: "participant-id", Role: domain.PoolParticipantRoleParticipant},
				},
			}, nil
		},
		upsertPayment: func(_ context.Context, payment domain.Payment) (domain.Payment, error) {
			savedPayment = payment
			payment.ID = "payment-id"
			return payment, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	payment, err := service.UpsertPoolPayment(context.Background(), ports.UpsertPoolPaymentInput{
		PoolID:       " pool-id ",
		ActorUserID:  " admin-id ",
		TargetUserID: " participant-id ",
		AmountCents:  5000000,
		Currency:     "",
		Method:       " bank_transfer ",
		Reference:    "  TRX-123  ",
		Status:       " confirmed ",
	})
	if err != nil {
		t.Fatalf("UpsertPoolPayment returned error: %v", err)
	}
	if payment.ID != "payment-id" {
		t.Fatalf("UpsertPoolPayment returned unexpected payment: %#v", payment)
	}
	if savedPayment.PoolID != "pool-id" || savedPayment.UserID != "participant-id" || savedPayment.AmountCents != 5000000 || savedPayment.Currency != "COP" {
		t.Fatalf("UpsertPoolPayment forwarded unexpected payment: %#v", savedPayment)
	}
	if savedPayment.Method != domain.PaymentMethodBankTransfer || savedPayment.Status != domain.PaymentStatusConfirmed || savedPayment.Reference != "TRX-123" {
		t.Fatalf("UpsertPoolPayment normalized unexpected payment fields: %#v", savedPayment)
	}
	if savedPayment.ConfirmedBy != "admin-id" || savedPayment.ConfirmedAt == nil || !savedPayment.ConfirmedAt.Equal(now) {
		t.Fatalf("UpsertPoolPayment assigned unexpected confirmation metadata: %#v", savedPayment)
	}
	if !savedPayment.CreatedAt.Equal(now) || !savedPayment.UpdatedAt.Equal(now) {
		t.Fatalf("UpsertPoolPayment assigned unexpected timestamps: %#v", savedPayment)
	}
}

func TestPoolServiceUpsertPoolPaymentDefaultsToPendingCash(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	var savedPayment domain.Payment
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:              "pool-id",
				Currency:        "usd",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants:    []domain.PoolParticipant{{UserID: "participant-id"}},
			}, nil
		},
		upsertPayment: func(_ context.Context, payment domain.Payment) (domain.Payment, error) {
			savedPayment = payment
			return payment, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	_, err := service.UpsertPoolPayment(context.Background(), ports.UpsertPoolPaymentInput{
		PoolID:       "pool-id",
		ActorUserID:  "admin-id",
		TargetUserID: "participant-id",
		AmountCents:  0,
	})
	if err != nil {
		t.Fatalf("UpsertPoolPayment returned error: %v", err)
	}
	if savedPayment.Currency != "USD" || savedPayment.Method != domain.PaymentMethodCash || savedPayment.Status != domain.PaymentStatusPending {
		t.Fatalf("UpsertPoolPayment defaults = %#v", savedPayment)
	}
	if savedPayment.ConfirmedBy != "" || savedPayment.ConfirmedAt != nil {
		t.Fatalf("pending payment should not have confirmation metadata: %#v", savedPayment)
	}
}

func TestPoolServiceUpsertPoolPaymentErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	basePool := domain.Pool{
		ID:              "pool-id",
		Currency:        "COP",
		CurrentUserRole: domain.PoolParticipantRoleAdmin,
		Participants:    []domain.PoolParticipant{{UserID: "participant-id"}},
	}
	validInput := ports.UpsertPoolPaymentInput{
		PoolID:       "pool-id",
		ActorUserID:  "admin-id",
		TargetUserID: "participant-id",
		AmountCents:  5000000,
		Method:       string(domain.PaymentMethodCash),
		Status:       string(domain.PaymentStatusPending),
	}
	tests := []struct {
		name    string
		service PoolService
		input   ports.UpsertPoolPaymentInput
		wantErr error
	}{
		{
			name:    "blank pool",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpsertPoolPaymentInput{ActorUserID: "admin-id", TargetUserID: "participant-id"},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name:    "blank actor",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpsertPoolPaymentInput{PoolID: "pool-id", TargetUserID: "participant-id"},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name:    "blank target",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpsertPoolPaymentInput{PoolID: "pool-id", ActorUserID: "admin-id"},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name:    "negative amount",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpsertPoolPaymentInput{PoolID: "pool-id", ActorUserID: "admin-id", TargetUserID: "participant-id", AmountCents: -1},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "unknown method",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpsertPoolPaymentInput{PoolID: "pool-id", ActorUserID: "admin-id", TargetUserID: "participant-id", Method: "crypto"},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "unknown status",
			service: NewPoolService(poolRepositoryStub{}, tournamentRepositoryStub{}),
			input:   ports.UpsertPoolPaymentInput{PoolID: "pool-id", ActorUserID: "admin-id", TargetUserID: "participant-id", Status: "paid"},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "get error",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
		{
			name: "not payment manager",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleParticipant, CollectionResponsibleUserID: "collector-id", Participants: []domain.PoolParticipant{{UserID: "participant-id"}}}, nil
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: domain.ErrForbidden,
		},
		{
			name: "target user not in pool",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return domain.Pool{ID: "pool-id", CurrentUserRole: domain.PoolParticipantRoleAdmin, Participants: []domain.PoolParticipant{{UserID: "other-id"}}}, nil
				},
				listJoinRequests: func(context.Context, string) ([]domain.PoolJoinRequest, error) {
					return nil, nil
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: domain.ErrUserNotFound,
		},
		{
			name: "upsert error",
			service: NewPoolService(poolRepositoryStub{
				get: func(context.Context, string, string) (domain.Pool, error) {
					return basePool, nil
				},
				upsertPayment: func(context.Context, domain.Payment) (domain.Payment, error) {
					return domain.Payment{}, repositoryErr
				},
			}, tournamentRepositoryStub{}),
			input:   validInput,
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.service.UpsertPoolPayment(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpsertPoolPayment error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPoolServiceUpsertPoolPaymentAllowsPendingJoinRequest(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	var savedPayment domain.Payment
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:              "pool-id",
				Currency:        "COP",
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants:    []domain.PoolParticipant{{UserID: "admin-id", Role: domain.PoolParticipantRoleAdmin}},
			}, nil
		},
		listJoinRequests: func(context.Context, string) ([]domain.PoolJoinRequest, error) {
			return []domain.PoolJoinRequest{
				{
					ID:     "request-id",
					PoolID: "pool-id",
					UserID: "candidate-id",
					Status: domain.PoolJoinRequestStatusPending,
				},
			}, nil
		},
		upsertPayment: func(_ context.Context, payment domain.Payment) (domain.Payment, error) {
			savedPayment = payment
			payment.ID = "payment-id"
			return payment, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	payment, err := service.UpsertPoolPayment(context.Background(), ports.UpsertPoolPaymentInput{
		PoolID:       "pool-id",
		ActorUserID:  "admin-id",
		TargetUserID: "candidate-id",
		AmountCents:  1000000,
		Currency:     "COP",
		Method:       string(domain.PaymentMethodCash),
		Status:       string(domain.PaymentStatusConfirmed),
	})
	if err != nil {
		t.Fatalf("UpsertPoolPayment returned error: %v", err)
	}
	if payment.ID != "payment-id" || savedPayment.UserID != "candidate-id" || savedPayment.Status != domain.PaymentStatusConfirmed {
		t.Fatalf("UpsertPoolPayment saved unexpected pending request payment: %#v", savedPayment)
	}
}

func TestPoolServiceApprovePoolJoinRequestRequiresConfirmedFullPayment(t *testing.T) {
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:              "pool-id",
				EntryFeeCents:   1000000,
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants:    []domain.PoolParticipant{{UserID: "admin-id", Role: domain.PoolParticipantRoleAdmin}},
			}, nil
		},
		listJoinRequests: func(context.Context, string) ([]domain.PoolJoinRequest, error) {
			return []domain.PoolJoinRequest{
				{
					ID:     "request-id",
					PoolID: "pool-id",
					UserID: "candidate-id",
					Status: domain.PoolJoinRequestStatusPending,
				},
			}, nil
		},
		listPayments: func(context.Context, string) ([]domain.Payment, error) {
			return []domain.Payment{
				{
					PoolID:      "pool-id",
					UserID:      "candidate-id",
					AmountCents: 999999,
					Status:      domain.PaymentStatusConfirmed,
				},
			}, nil
		},
		approveJoinRequest: func(context.Context, string, string, string, time.Time) (domain.PoolJoinRequest, error) {
			t.Fatal("ApproveJoinRequest should not be called without full confirmed payment")
			return domain.PoolJoinRequest{}, nil
		},
	}, tournamentRepositoryStub{})

	_, err := service.ApprovePoolJoinRequest(context.Background(), ports.ReviewPoolJoinRequestInput{
		PoolID:    "pool-id",
		RequestID: "request-id",
		ActorID:   "admin-id",
	})
	if !errors.Is(err, domain.ErrPaymentRequired) {
		t.Fatalf("ApprovePoolJoinRequest error = %v, want %v", err, domain.ErrPaymentRequired)
	}
}

func TestPoolServiceApprovePoolJoinRequestWithConfirmedFullPayment(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	service := NewPoolService(poolRepositoryStub{
		get: func(context.Context, string, string) (domain.Pool, error) {
			return domain.Pool{
				ID:              "pool-id",
				EntryFeeCents:   1000000,
				CurrentUserRole: domain.PoolParticipantRoleAdmin,
				Participants:    []domain.PoolParticipant{{UserID: "admin-id", Role: domain.PoolParticipantRoleAdmin}},
			}, nil
		},
		listJoinRequests: func(context.Context, string) ([]domain.PoolJoinRequest, error) {
			return []domain.PoolJoinRequest{
				{
					ID:     "request-id",
					PoolID: "pool-id",
					UserID: "candidate-id",
					Status: domain.PoolJoinRequestStatusPending,
				},
			}, nil
		},
		listPayments: func(context.Context, string) ([]domain.Payment, error) {
			return []domain.Payment{
				{
					PoolID:      "pool-id",
					UserID:      "candidate-id",
					AmountCents: 1000000,
					Status:      domain.PaymentStatusConfirmed,
				},
			}, nil
		},
		approveJoinRequest: func(_ context.Context, poolID string, requestID string, actorID string, reviewedAt time.Time) (domain.PoolJoinRequest, error) {
			if poolID != "pool-id" || requestID != "request-id" || actorID != "admin-id" || !reviewedAt.Equal(now) {
				t.Fatalf("ApproveJoinRequest inputs = %q %q %q %s", poolID, requestID, actorID, reviewedAt)
			}
			return domain.PoolJoinRequest{ID: requestID, PoolID: poolID, UserID: "candidate-id", Status: domain.PoolJoinRequestStatusApproved}, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	request, err := service.ApprovePoolJoinRequest(context.Background(), ports.ReviewPoolJoinRequestInput{
		PoolID:    "pool-id",
		RequestID: "request-id",
		ActorID:   "admin-id",
	})
	if err != nil {
		t.Fatalf("ApprovePoolJoinRequest returned error: %v", err)
	}
	if request.Status != domain.PoolJoinRequestStatusApproved {
		t.Fatalf("ApprovePoolJoinRequest status = %q, want approved", request.Status)
	}
}

func TestPoolServiceJoinPool(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	service := NewPoolService(poolRepositoryStub{
		createJoinRequest: func(_ context.Context, inviteCode string, userID string, requestedAt time.Time) (domain.PoolJoinRequest, error) {
			if inviteCode != "ABC123" || userID != "user-id" || !requestedAt.Equal(now) {
				t.Fatalf("JoinPool did not normalize inputs: %q %q %s", inviteCode, userID, requestedAt)
			}
			return domain.PoolJoinRequest{
				ID:          "request-id",
				PoolID:      "pool-id",
				UserID:      userID,
				Status:      domain.PoolJoinRequestStatusPending,
				RequestedAt: requestedAt,
			}, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	result, err := service.JoinPool(context.Background(), ports.JoinPoolInput{
		InviteCode: " abc123 ",
		UserID:     " user-id ",
	})
	if err != nil {
		t.Fatalf("JoinPool returned error: %v", err)
	}
	if result.Status != "pending" || result.Request.PoolID != "pool-id" || result.Request.UserID != "user-id" {
		t.Fatalf("JoinPool returned unexpected result: %#v", result)
	}
}

func TestPoolServiceJoinPoolErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		createJoinRequest: func(context.Context, string, string, time.Time) (domain.PoolJoinRequest, error) {
			return domain.PoolJoinRequest{}, repositoryErr
		},
	}, tournamentRepositoryStub{})

	if _, err := service.JoinPool(context.Background(), ports.JoinPoolInput{InviteCode: " ", UserID: "user-id"}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("blank invite error = %v", err)
	}
	if _, err := service.JoinPool(context.Background(), ports.JoinPoolInput{InviteCode: "invite", UserID: " "}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("blank user error = %v", err)
	}
	if _, err := service.JoinPool(context.Background(), ports.JoinPoolInput{InviteCode: "invite", UserID: "user-id"}); !errors.Is(err, repositoryErr) {
		t.Fatalf("repository error = %v", err)
	}
}

func TestNewInviteCode(t *testing.T) {
	code, err := newInviteCode()
	if err != nil {
		t.Fatalf("newInviteCode returned error: %v", err)
	}
	if len(code) == 0 || code != normalizeInviteCode(code) {
		t.Fatalf("newInviteCode returned unexpected code: %q", code)
	}
}

func TestNewInviteCodeReturnsRandomError(t *testing.T) {
	previousReader := inviteRandomReader
	inviteRandomReader = failingInviteReader{}
	t.Cleanup(func() {
		inviteRandomReader = previousReader
	})

	_, err := newInviteCode()
	if err == nil || err.Error() != "random failed" {
		t.Fatalf("newInviteCode error = %v, want random failed", err)
	}
}
