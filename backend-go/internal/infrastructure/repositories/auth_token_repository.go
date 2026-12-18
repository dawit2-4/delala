package repositories

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
)

// AuthCodeRepository stores hashed single-use codes.
type AuthCodeRepository struct {
	pool *pgxpool.Pool
}

func NewAuthCodeRepository(pool *pgxpool.Pool) *AuthCodeRepository {
	return &AuthCodeRepository{pool: pool}
}

func (r *AuthCodeRepository) Create(ctx context.Context, code *entities.AuthCode) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// A fresh code invalidates previous unused codes for the same purpose.
	if _, err := tx.Exec(ctx,
		`UPDATE auth_codes SET used_at = NOW()
		 WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL`,
		code.UserID, code.Purpose); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO auth_codes (id, user_id, purpose, code_hash, expires_at, attempts, created_at)
		 VALUES ($1, $2, $3, $4, $5, 0, $6)`,
		code.ID, code.UserID, code.Purpose, code.CodeHash, code.ExpiresAt, code.CreatedAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AuthCodeRepository) FindLatestUnused(ctx context.Context, userID uuid.UUID, purpose string) (*entities.AuthCode, error) {
	var code entities.AuthCode
	var usedAt sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, purpose, code_hash, expires_at, used_at, attempts, created_at
		 FROM auth_codes
		 WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL
		 ORDER BY created_at DESC LIMIT 1`,
		userID, purpose).Scan(
		&code.ID, &code.UserID, &code.Purpose, &code.CodeHash,
		&code.ExpiresAt, &usedAt, &code.Attempts, &code.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if usedAt.Valid {
		code.UsedAt = &usedAt.Time
	}
	return &code, nil
}

// FindUnusedByHash resolves a presented code without knowing the user
// (Google exchange codes). Only the hash is ever stored/compared.
func (r *AuthCodeRepository) FindUnusedByHash(ctx context.Context, purpose, codeHash string) (*entities.AuthCode, error) {
	var code entities.AuthCode
	var usedAt sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, purpose, code_hash, expires_at, used_at, attempts, created_at
		 FROM auth_codes
		 WHERE purpose = $1 AND code_hash = $2 AND used_at IS NULL
		 ORDER BY created_at DESC LIMIT 1`,
		purpose, codeHash).Scan(
		&code.ID, &code.UserID, &code.Purpose, &code.CodeHash,
		&code.ExpiresAt, &usedAt, &code.Attempts, &code.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if usedAt.Valid {
		code.UsedAt = &usedAt.Time
	}
	return &code, nil
}

func (r *AuthCodeRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE auth_codes SET used_at = NOW() WHERE id = $1 AND used_at IS NULL`, id)
	return err
}

func (r *AuthCodeRepository) IncrementAttempts(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE auth_codes SET attempts = attempts + 1 WHERE id = $1`, id)
	return err
}

var _ ports.AuthCodeRepository = (*AuthCodeRepository)(nil)

// RefreshTokenRepository stores hashed refresh tokens.
type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

func (r *RefreshTokenRepository) Save(ctx context.Context, token *entities.RefreshToken) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.CreatedAt)
	return err
}

func (r *RefreshTokenRepository) FindByHash(ctx context.Context, tokenHash string) (*entities.RefreshToken, error) {
	var token entities.RefreshToken
	var revokedAt sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		 FROM refresh_tokens WHERE token_hash = $1`,
		tokenHash).Scan(
		&token.ID, &token.UserID, &token.TokenHash,
		&token.ExpiresAt, &revokedAt, &token.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if revokedAt.Valid {
		token.RevokedAt = &revokedAt.Time
	}
	return &token, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW()
		 WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > NOW()`, userID)
	return err
}

var _ ports.RefreshTokenRepository = (*RefreshTokenRepository)(nil)
