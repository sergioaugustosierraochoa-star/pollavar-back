package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	httpadapter "pollavar-back/internal/adapters/http"
	"pollavar-back/internal/adapters/persistence/memory"
	"pollavar-back/internal/adapters/persistence/postgres"
	"pollavar-back/internal/core/ports"
	"pollavar-back/internal/core/usecases"
	"pollavar-back/internal/platform/config"
	"pollavar-back/internal/platform/security"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Handler http.Handler
	Close   func()
}

func NewApp(ctx context.Context, cfg config.Config) (App, error) {
	userRepository := memory.NewUserRepository()
	sessionRepository := memory.NewSessionRepository()
	passwordHasher := security.NewPBKDF2PasswordHasher()
	authService := usecases.NewAuthService(userRepository, sessionRepository, passwordHasher)

	tournamentRepository, closeRepository, err := newTournamentRepository(ctx, cfg)
	if err != nil {
		return App{}, err
	}

	tournamentService := usecases.NewTournamentService(tournamentRepository)

	return App{
		Handler: httpadapter.NewAPI(cfg, authService, tournamentService),
		Close:   closeRepository,
	}, nil
}

func newTournamentRepository(ctx context.Context, cfg config.Config) (ports.TournamentRepository, func(), error) {
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return memory.NewTournamentRepository(), func() {}, nil
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("create postgres pool: %w", err)
	}

	return postgres.NewTournamentRepository(pgxPoolQueryer{pool: pool}), pool.Close, nil
}

type pgxPool interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type pgxPoolQueryer struct {
	pool pgxPool
}

func (q pgxPoolQueryer) Query(ctx context.Context, sql string, args ...any) (postgres.Rows, error) {
	return q.pool.Query(ctx, sql, args...)
}
