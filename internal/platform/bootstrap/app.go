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
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Handler http.Handler
	Close   func()
}

func NewApp(ctx context.Context, cfg config.Config) (App, error) {
	passwordHasher := security.NewPBKDF2PasswordHasher()
	userRepository, sessionRepository, tournamentRepository, poolRepository, predictionRepository, closeRepository, err := newRepositories(ctx, cfg)
	if err != nil {
		return App{}, err
	}

	authService := usecases.NewAuthService(userRepository, sessionRepository, passwordHasher)
	tournamentService := usecases.NewTournamentService(tournamentRepository)
	poolService := usecases.NewPoolServiceWithPredictionActivity(poolRepository, tournamentRepository, predictionRepository)
	predictionService := usecases.NewPredictionServiceWithTournaments(poolRepository, predictionRepository, tournamentRepository)

	return App{
		Handler: httpadapter.NewAPI(cfg, authService, tournamentService, poolService, predictionService),
		Close:   closeRepository,
	}, nil
}

func newRepositories(ctx context.Context, cfg config.Config) (ports.UserRepository, ports.SessionRepository, ports.TournamentRepository, ports.PoolRepository, ports.PredictionRepository, func(), error) {
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return memory.NewUserRepository(), memory.NewSessionRepository(), memory.NewTournamentRepository(), memory.NewPoolRepository(), memory.NewPredictionRepository(), func() {}, nil
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("create postgres pool: %w", err)
	}

	queryer := pgxPoolQueryer{pool: pool}
	return postgres.NewUserRepository(queryer), postgres.NewSessionRepository(queryer), postgres.NewTournamentRepository(queryer), postgres.NewPoolRepository(queryer), postgres.NewPredictionRepository(queryer), pool.Close, nil
}

type pgxPool interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type pgxPoolQueryer struct {
	pool pgxPool
}

func (q pgxPoolQueryer) Query(ctx context.Context, sql string, args ...any) (postgres.Rows, error) {
	return q.pool.Query(ctx, sql, args...)
}

func (q pgxPoolQueryer) QueryRow(ctx context.Context, sql string, args ...any) postgres.Row {
	return q.pool.QueryRow(ctx, sql, args...)
}

func (q pgxPoolQueryer) Begin(ctx context.Context) (postgres.PredictionTransaction, error) {
	tx, err := q.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return pgxTransaction{tx: tx}, nil
}

type pgxTransaction struct {
	tx pgx.Tx
}

func (t pgxTransaction) Query(ctx context.Context, sql string, args ...any) (postgres.Rows, error) {
	return t.tx.Query(ctx, sql, args...)
}

func (t pgxTransaction) QueryRow(ctx context.Context, sql string, args ...any) postgres.Row {
	return t.tx.QueryRow(ctx, sql, args...)
}

func (t pgxTransaction) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return t.tx.Exec(ctx, sql, args...)
}

func (t pgxTransaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t pgxTransaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}
