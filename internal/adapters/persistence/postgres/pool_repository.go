package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"pollavar-back/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type PoolQueryer interface {
	Queryer
	AuthQueryer
}

type PoolRepository struct {
	db PoolQueryer
}

func NewPoolRepository(db PoolQueryer) PoolRepository {
	return PoolRepository{db: db}
}

func (r PoolRepository) Create(ctx context.Context, pool domain.Pool, owner domain.PoolParticipant) (domain.Pool, error) {
	createdPool, err := scanPool(r.db.QueryRow(ctx, createPoolQuery,
		pool.TournamentID,
		pool.Name,
		nullableString(pool.Description),
		pool.InviteCode,
		pool.EntryFeeCents,
		pool.Currency,
		nullableString(pool.CollectionResponsibleUserID),
		pool.PredictionCloseHoursBefore,
		nullableString(pool.CreatedBy),
		pool.CreatedAt,
		pool.UpdatedAt,
		owner.UserID,
		string(owner.Role),
		string(owner.PaymentStatus),
		owner.PrizeEligible,
		owner.JoinedAt,
	))
	if err != nil {
		return domain.Pool{}, mapCreatePoolError(err)
	}

	return createdPool, nil
}

func (r PoolRepository) ListByUser(ctx context.Context, userID string) ([]domain.Pool, error) {
	rows, err := r.db.Query(ctx, listPoolsByUserQuery, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pools, err := scanPools(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pools, nil
}

func (r PoolRepository) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Pool, error) {
	pool, err := scanPool(r.db.QueryRow(ctx, poolByIDForUserQuery, strings.TrimSpace(id), userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Pool{}, domain.ErrPoolNotFound
		}

		return domain.Pool{}, err
	}

	return pool, nil
}

func (r PoolRepository) JoinByInviteCode(ctx context.Context, inviteCode string, userID string, joinedAt time.Time) (domain.Pool, error) {
	pool, err := scanPool(r.db.QueryRow(ctx, joinPoolByInviteCodeQuery,
		strings.ToUpper(strings.TrimSpace(inviteCode)),
		userID,
		string(domain.PoolParticipantRoleParticipant),
		string(domain.PaymentStatusPending),
		true,
		joinedAt,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Pool{}, domain.ErrPoolNotFound
		}

		return domain.Pool{}, err
	}

	return pool, nil
}

func scanPools(rows Rows) ([]domain.Pool, error) {
	pools := make([]domain.Pool, 0)
	for rows.Next() {
		pool, err := scanPool(rows)
		if err != nil {
			return nil, err
		}
		pools = append(pools, pool)
	}

	return pools, nil
}

func scanPool(row Row) (domain.Pool, error) {
	var pool domain.Pool
	var participant domain.PoolParticipant
	var participantRole string
	var paymentStatus string

	err := row.Scan(
		&pool.ID,
		&pool.TournamentID,
		&pool.Name,
		&pool.Description,
		&pool.InviteCode,
		&pool.EntryFeeCents,
		&pool.Currency,
		&pool.CollectionResponsibleUserID,
		&pool.PredictionCloseHoursBefore,
		&pool.CreatedBy,
		&pool.CreatedAt,
		&pool.UpdatedAt,
		&participant.ID,
		&participant.PoolID,
		&participant.UserID,
		&participantRole,
		&paymentStatus,
		&participant.PrizeEligible,
		&participant.JoinedAt,
	)
	if err != nil {
		return domain.Pool{}, err
	}

	participant.Role = domain.PoolParticipantRole(participantRole)
	participant.PaymentStatus = domain.PaymentStatus(paymentStatus)
	pool.Participants = []domain.PoolParticipant{participant}

	return pool, nil
}

func nullableString(value string) any {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return trimmed
}

func mapCreatePoolError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrPoolInviteCodeAlreadyExists
	}

	return err
}

const poolRowFields = `
    p.id::text,
    p.tournament_id::text,
    p.name,
    COALESCE(p.description, ''),
    p.invite_code,
    p.entry_fee_cents,
    p.currency,
    COALESCE(p.collection_responsible_user_id::text, ''),
    p.prediction_close_hours_before,
    COALESCE(p.created_by::text, ''),
    p.created_at,
    p.updated_at,
    pp.id::text,
    pp.pool_id::text,
    pp.user_id::text,
    pp.role,
    pp.payment_status,
    pp.prize_eligible,
    pp.joined_at
`

const createPoolQuery = `
WITH created_pool AS (
    INSERT INTO pools (
        tournament_id,
        name,
        description,
        invite_code,
        entry_fee_cents,
        currency,
        collection_responsible_user_id,
        prediction_close_hours_before,
        created_by,
        created_at,
        updated_at
    )
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
    RETURNING *
),
created_owner AS (
    INSERT INTO pool_participants (
        pool_id,
        user_id,
        role,
        payment_status,
        prize_eligible,
        joined_at
    )
    SELECT id, $12, $13, $14, $15, $16
    FROM created_pool
    RETURNING *
)
SELECT` + poolRowFields + `
FROM created_pool p
JOIN created_owner pp ON pp.pool_id = p.id
`

const listPoolsByUserQuery = `
SELECT` + poolRowFields + `
FROM pools p
JOIN pool_participants pp ON pp.pool_id = p.id
WHERE pp.user_id = $1
ORDER BY p.created_at DESC, p.name
`

const poolByIDForUserQuery = `
SELECT` + poolRowFields + `
FROM pools p
JOIN pool_participants pp ON pp.pool_id = p.id
WHERE p.id = $1 AND pp.user_id = $2
`

const joinPoolByInviteCodeQuery = `
WITH target_pool AS (
    SELECT *
    FROM pools
    WHERE invite_code = $1
),
joined AS (
    INSERT INTO pool_participants (
        pool_id,
        user_id,
        role,
        payment_status,
        prize_eligible,
        joined_at
    )
    SELECT id, $2, $3, $4, $5, $6
    FROM target_pool
    ON CONFLICT (pool_id, user_id) DO NOTHING
)
SELECT` + poolRowFields + `
FROM target_pool p
JOIN pool_participants pp ON pp.pool_id = p.id AND pp.user_id = $2
`
