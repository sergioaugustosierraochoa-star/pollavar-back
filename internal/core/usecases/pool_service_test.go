package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type poolRepositoryStub struct {
	create         func(context.Context, domain.Pool, domain.PoolParticipant) (domain.Pool, error)
	list           func(context.Context, string) ([]domain.Pool, error)
	get            func(context.Context, string, string) (domain.Pool, error)
	join           func(context.Context, string, string, time.Time) (domain.Pool, error)
	listScoring    func(context.Context, string) ([]domain.ScoringRule, error)
	replaceScoring func(context.Context, string, []domain.ScoringRule) ([]domain.ScoringRule, error)
}

type failingInviteReader struct{}

func (failingInviteReader) Read(_ []byte) (int, error) {
	return 0, errors.New("random failed")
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

func (s poolRepositoryStub) JoinByInviteCode(ctx context.Context, inviteCode string, userID string, joinedAt time.Time) (domain.Pool, error) {
	return s.join(ctx, inviteCode, userID, joinedAt)
}

func (s poolRepositoryStub) ListScoringRules(ctx context.Context, poolID string) ([]domain.ScoringRule, error) {
	return s.listScoring(ctx, poolID)
}

func (s poolRepositoryStub) ReplaceScoringRules(ctx context.Context, poolID string, rules []domain.ScoringRule) ([]domain.ScoringRule, error) {
	return s.replaceScoring(ctx, poolID, rules)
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
	if len(createdPool.ScoringRules) != 2 ||
		createdPool.ScoringRules[0].Code != domain.ScoringRuleExactScore ||
		createdPool.ScoringRules[0].Points != 5 ||
		!createdPool.ScoringRules[0].Enabled ||
		createdPool.ScoringRules[1].Code != domain.ScoringRuleMatchResult ||
		createdPool.ScoringRules[1].Points != 3 ||
		!createdPool.ScoringRules[1].Enabled {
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
	if len(rules) != 2 ||
		rules[0].Code != domain.ScoringRuleExactScore ||
		rules[0].Points != 7 ||
		rules[0].Enabled ||
		rules[1].Code != domain.ScoringRuleMatchResult ||
		rules[1].Points != 3 ||
		!rules[1].Enabled {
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
	if len(rules) != 2 || rules[0].Points != 5 || rules[1].Points != 3 {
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
	if len(rules) != 2 || len(replacedRules) != 2 {
		t.Fatalf("UpdatePoolScoringRules returned unexpected rules: %#v replaced=%#v", rules, replacedRules)
	}
	if rules[0].Code != domain.ScoringRuleExactScore || rules[0].Points != 7 || rules[0].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not apply custom exact score: %#v", rules)
	}
	if rules[1].Code != domain.ScoringRuleMatchResult || rules[1].Points != 3 || !rules[1].Enabled {
		t.Fatalf("UpdatePoolScoringRules did not preserve default match result: %#v", rules)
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
			wantErr: domain.ErrUnauthorized,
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

func TestPoolServiceJoinPool(t *testing.T) {
	now := time.Date(2026, time.May, 28, 10, 0, 0, 0, time.UTC)
	service := NewPoolService(poolRepositoryStub{
		join: func(_ context.Context, inviteCode string, userID string, joinedAt time.Time) (domain.Pool, error) {
			if inviteCode != "ABC123" || userID != "user-id" || !joinedAt.Equal(now) {
				t.Fatalf("JoinPool did not normalize inputs: %q %q %s", inviteCode, userID, joinedAt)
			}
			return domain.Pool{ID: "pool-id", InviteCode: inviteCode}, nil
		},
	}, tournamentRepositoryStub{})
	service.now = func() time.Time { return now }

	pool, err := service.JoinPool(context.Background(), ports.JoinPoolInput{
		InviteCode: " abc123 ",
		UserID:     " user-id ",
	})
	if err != nil {
		t.Fatalf("JoinPool returned error: %v", err)
	}
	if pool.ID != "pool-id" || pool.InviteCode != "ABC123" {
		t.Fatalf("JoinPool returned unexpected pool: %#v", pool)
	}
}

func TestPoolServiceJoinPoolErrors(t *testing.T) {
	repositoryErr := errors.New("repository failed")
	service := NewPoolService(poolRepositoryStub{
		join: func(context.Context, string, string, time.Time) (domain.Pool, error) {
			return domain.Pool{}, repositoryErr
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
