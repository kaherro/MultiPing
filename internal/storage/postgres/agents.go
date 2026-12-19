package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaherro/MultiPing/internal/auth"
	"github.com/kaherro/MultiPing/internal/domain"
)

type AgentsRepo struct {
	pool *pgxpool.Pool
}

func NewAgentsRepo(pool *pgxpool.Pool) *AgentsRepo {
	return &AgentsRepo{pool: pool}
}

func (r *AgentsRepo) Create(ctx context.Context, a *domain.Agent) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO agents (
			name, token_hash, enabled, last_seen_at
		)
		VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		a.Name, a.TokenHash, a.Enabled, a.LastSeenAt,
	).Scan(&a.ID, &a.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "agents_name_key" {
		return domain.ErrAlreadyExists
	}
	return err
}

func (r *AgentsRepo) List(ctx context.Context) ([]domain.Agent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, enabled, last_seen_at, created_at
		FROM agents ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	agents := []domain.Agent{}
	for rows.Next() {
		var a domain.Agent
		if err := rows.Scan(&a.ID, &a.Name, &a.Enabled,
			&a.LastSeenAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		agents = append(agents, a)
	}
	return agents, rows.Err()
}

func (r *AgentsRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Agent, error) {
	var agent domain.Agent
	err := r.pool.QueryRow(ctx, `SELECT id, name, enabled FROM agents WHERE token_hash = $1`,
		tokenHash).Scan(
		&agent.ID, &agent.Name, &agent.Enabled)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &agent, nil
}

func (r *AgentsRepo) ValidateToken(ctx context.Context, token string) (bool, error) {
	tokenHash := auth.HashToken(token)
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (
            SELECT 1 FROM agents WHERE token_hash = $1 AND enabled = TRUE
		)`, tokenHash).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *AgentsRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM agents WHERE id = $1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrAgentInUse
	}
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AgentsRepo) Touch(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, "UPDATE agents SET last_seen_at=NOW() WHERE id=$1 AND enabled", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
