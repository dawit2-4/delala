package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	query := `
		SELECT id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at
		FROM users WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return r.scanUser(row)
}

func (r *UserRepository) FindByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (*entities.User, error) {
	query := `
		SELECT id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at
		FROM users WHERE phone_number = $1
	`
	row := r.pool.QueryRow(ctx, query, phone.Value())
	return r.scanUser(row)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email valueobjects.Email) (*entities.User, error) {
	query := `
		SELECT id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at
		FROM users WHERE email = $1
	`
	row := r.pool.QueryRow(ctx, query, email.Value())
	return r.scanUser(row)
}

func (r *UserRepository) FindByGoogleSubject(ctx context.Context, subject string) (*entities.User, error) {
	query := `
		SELECT id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at
		FROM users WHERE google_subject = $1
	`
	row := r.pool.QueryRow(ctx, query, subject)
	return r.scanUser(row)
}

func (r *UserRepository) FindByRole(ctx context.Context, role enums.UserRole) ([]*entities.User, error) {
	query := `
		SELECT id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at
		FROM users WHERE role = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, role.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanUsers(rows)
}

func (r *UserRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.User, error) {
	query := `
		SELECT id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at
		FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanUsers(rows)
}

func (r *UserRepository) CountByRole(ctx context.Context, role enums.UserRole) (int64, error) {
	query := `SELECT COUNT(*) FROM users WHERE role = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, role.String()).Scan(&count)
	return count, err
}

func (r *UserRepository) Save(ctx context.Context, user *entities.User) error {
	query := `
		INSERT INTO users (id, full_name, phone_number, email, password_hash, google_subject, role, is_active, email_verified, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.pool.Exec(ctx, query,
		user.ID, user.FullName, phoneValue(user),
		emailValue(user), passwordHashValue(user), user.GoogleSubject, user.Role.String(),
		user.IsActive, user.EmailVerified, user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save user")
		return fmt.Errorf("failed to save user: %w", err)
	}
	return nil
}

func (r *UserRepository) Update(ctx context.Context, user *entities.User) error {
	query := `
		UPDATE users SET full_name = $2, phone_number = $3, email = $4,
			password_hash = $5, google_subject = $6, role = $7, is_active = $8, email_verified = $9, updated_at = $10
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		user.ID, user.FullName, phoneValue(user),
		emailValue(user), passwordHashValue(user), user.GoogleSubject, user.Role.String(),
		user.IsActive, user.EmailVerified, user.UpdatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update user")
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (r *UserRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *UserRepository) ExistsByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE phone_number = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, phone.Value()).Scan(&exists)
	return exists, err
}

func (r *UserRepository) ExistsByEmail(ctx context.Context, email valueobjects.Email) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, email.Value()).Scan(&exists)
	return exists, err
}

func (r *UserRepository) CountAll(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM users`
	var count int64
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	return count, err
}

func (r *UserRepository) GetRecent(ctx context.Context, limit int) ([]dtos.TripleString, error) {
	query := `
		SELECT id, full_name, COALESCE(phone_number, '')
		FROM users ORDER BY created_at DESC LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []dtos.TripleString{}
	for rows.Next() {
		var id uuid.UUID
		var fullName, phoneNumber string
		if err := rows.Scan(&id, &fullName, &phoneNumber); err != nil {
			return nil, err
		}
		users = append(users, dtos.TripleString{
			First:  id.String(),
			Second: fullName,
			Third:  phoneNumber,
		})
	}
	return users, rows.Err()
}

// phoneValue/passwordHashValue map empty (Google-only account) to SQL NULL.
func phoneValue(user *entities.User) *string {
	if user.PhoneNumber.Value() == "" {
		return nil
	}
	value := user.PhoneNumber.Value()
	return &value
}

func passwordHashValue(user *entities.User) *string {
	if user.PasswordHash == "" {
		return nil
	}
	return &user.PasswordHash
}

func emailValue(user *entities.User) *string {
	if user.Email == nil {
		return nil
	}
	value := user.Email.Value()
	return &value
}

func (r *UserRepository) scanUser(row pgx.Row) (*entities.User, error) {
	var user entities.User
	var email, phoneStr, passwordHash, googleSubject sql.NullString
	var roleStr string

	err := row.Scan(
		&user.ID, &user.FullName, &phoneStr, &email,
		&passwordHash, &googleSubject, &roleStr, &user.IsActive, &user.EmailVerified,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if phoneStr.Valid && phoneStr.String != "" {
		phone, err := valueobjects.NewPhoneNumber(phoneStr.String)
		if err != nil {
			return nil, fmt.Errorf("invalid phone number in database: %w", err)
		}
		user.PhoneNumber = phone
	}
	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}
	if googleSubject.Valid && googleSubject.String != "" {
		subject := googleSubject.String
		user.GoogleSubject = &subject
	}

	if email.Valid {
		e, err := valueobjects.NewEmail(email.String)
		if err != nil {
			return nil, fmt.Errorf("invalid email in database: %w", err)
		}
		user.Email = &e
	}

	role, err := enums.ParseUserRole(roleStr)
	if err != nil {
		return nil, fmt.Errorf("invalid role in database: %w", err)
	}
	user.Role = role

	return &user, nil
}

func (r *UserRepository) scanUsers(rows pgx.Rows) ([]*entities.User, error) {
	users := []*entities.User{}
	for rows.Next() {
		user, err := r.scanUser(rows)
		if err != nil {
			return nil, err
		}
		if user != nil {
			users = append(users, user)
		}
	}
	return users, rows.Err()
}

// Ensure UserRepository implements the interface
var _ ports.UserRepository = (*UserRepository)(nil)
