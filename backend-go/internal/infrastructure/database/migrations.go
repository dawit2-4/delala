package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

var Migrations = []Migration{
	{
		Version: 1,
		Name:    "create_users_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS users (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				full_name VARCHAR(255) NOT NULL,
				phone_number VARCHAR(20) NOT NULL UNIQUE,
				email VARCHAR(255) UNIQUE,
				password_hash VARCHAR(255) NOT NULL,
				role VARCHAR(20) NOT NULL DEFAULT 'CUSTOMER',
				is_active BOOLEAN NOT NULL DEFAULT true,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone_number);
			CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
			CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
		`,
	},
	{
		Version: 2,
		Name:    "create_properties_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS properties (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				broker_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
				title VARCHAR(255) NOT NULL,
				description TEXT,
				property_type VARCHAR(20) NOT NULL,
				price_etb BIGINT NOT NULL,
				currency VARCHAR(3) NOT NULL DEFAULT 'ETB',
				location VARCHAR(255),
				neighborhood VARCHAR(100),
				city VARCHAR(100) NOT NULL DEFAULT 'Addis Ababa',
				area_sqm INTEGER,
				bedrooms INTEGER NOT NULL DEFAULT 0,
				bathrooms INTEGER NOT NULL DEFAULT 0,
				parking_spaces INTEGER NOT NULL DEFAULT 0,
				status VARCHAR(20) NOT NULL DEFAULT 'AVAILABLE',
				is_featured BOOLEAN NOT NULL DEFAULT false,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_properties_broker ON properties(broker_id);
			CREATE INDEX IF NOT EXISTS idx_properties_status ON properties(status);
			CREATE INDEX IF NOT EXISTS idx_properties_city_neighborhood ON properties(city, neighborhood);
			CREATE INDEX IF NOT EXISTS idx_properties_price ON properties(price_etb);
			CREATE INDEX IF NOT EXISTS idx_properties_type ON properties(property_type);
			CREATE INDEX IF NOT EXISTS idx_properties_featured ON properties(is_featured) WHERE is_featured = true;
			CREATE INDEX IF NOT EXISTS idx_properties_created ON properties(created_at DESC);
		`,
	},
	{
		Version: 3,
		Name:    "create_property_media_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS property_media (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				media_type VARCHAR(10) NOT NULL,
				media_url TEXT NOT NULL,
				thumbnail_url TEXT,
				display_order INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_property_media_property ON property_media(property_id, display_order);
		`,
	},
	{
		Version: 4,
		Name:    "create_favorites_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS favorites (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				UNIQUE(user_id, property_id)
			);

			CREATE INDEX IF NOT EXISTS idx_favorites_user ON favorites(user_id);
			CREATE INDEX IF NOT EXISTS idx_favorites_property ON favorites(property_id);
		`,
	},
	{
		Version: 5,
		Name:    "create_inquiries_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS inquiries (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				message TEXT NOT NULL,
				status VARCHAR(20) NOT NULL DEFAULT 'NEW',
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_inquiries_user ON inquiries(user_id);
			CREATE INDEX IF NOT EXISTS idx_inquiries_property ON inquiries(property_id);
			CREATE INDEX IF NOT EXISTS idx_inquiries_status ON inquiries(status);
			CREATE INDEX IF NOT EXISTS idx_inquiries_created ON inquiries(created_at DESC);
		`,
	},
	{
		Version: 6,
		Name:    "create_property_views_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS property_views (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				user_id UUID REFERENCES users(id) ON DELETE SET NULL,
				session_identifier VARCHAR(255),
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_property_views_property ON property_views(property_id);
			CREATE INDEX IF NOT EXISTS idx_property_views_user ON property_views(user_id);
			CREATE INDEX IF NOT EXISTS idx_property_views_created ON property_views(created_at DESC);
		`,
	},
	{
		Version: 7,
		Name:    "create_contact_events_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS contact_events (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				property_id UUID REFERENCES properties(id) ON DELETE SET NULL,
				contact_type VARCHAR(20) NOT NULL,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_contact_events_user ON contact_events(user_id);
			CREATE INDEX IF NOT EXISTS idx_contact_events_property ON contact_events(property_id);
			CREATE INDEX IF NOT EXISTS idx_contact_events_type ON contact_events(contact_type);
			CREATE INDEX IF NOT EXISTS idx_contact_events_created ON contact_events(created_at DESC);
		`,
	},
	{
		Version: 8,
		Name:    "create_market_observations_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS market_observations (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				neighborhood VARCHAR(100) NOT NULL,
				property_type VARCHAR(20),
				price_etb BIGINT,
				area_sqm INTEGER,
				observation_date DATE NOT NULL DEFAULT CURRENT_DATE,
				source_description TEXT,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_market_obs_neighborhood ON market_observations(neighborhood);
			CREATE INDEX IF NOT EXISTS idx_market_obs_date ON market_observations(observation_date DESC);
		`,
	},
	{
		Version: 9,
		Name:    "create_transactions_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS transactions (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE RESTRICT,
				buyer_id UUID REFERENCES users(id) ON DELETE SET NULL,
				seller_name VARCHAR(255) NOT NULL,
				final_sale_price_etb BIGINT NOT NULL,
				buyer_commission_rate DECIMAL(5,4) NOT NULL,
				seller_commission_rate DECIMAL(5,4) NOT NULL,
				buyer_commission_amount_etb BIGINT NOT NULL,
				seller_commission_amount_etb BIGINT NOT NULL,
				transaction_date DATE NOT NULL,
				payment_status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_transactions_property ON transactions(property_id);
			CREATE INDEX IF NOT EXISTS idx_transactions_broker ON transactions(property_id);
			CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(transaction_date DESC);
		`,
	},
	{
		Version: 10,
		Name:    "create_audit_logs_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS audit_logs (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				user_id UUID REFERENCES users(id) ON DELETE SET NULL,
				action VARCHAR(50) NOT NULL,
				entity_type VARCHAR(50) NOT NULL,
				entity_id UUID,
				old_values JSONB,
				new_values JSONB,
				ip_address VARCHAR(45),
				user_agent TEXT,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);

			CREATE INDEX IF NOT EXISTS idx_audit_logs_user ON audit_logs(user_id);
			CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
			CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs(created_at DESC);
		`,
	},
	{
		Version: 11,
		Name:    "create_game_tables",
		SQL: `
			CREATE TABLE IF NOT EXISTS game_rounds (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				start_date DATE NOT NULL DEFAULT CURRENT_DATE,
				end_date DATE,
				is_active BOOLEAN NOT NULL DEFAULT true
			);

			CREATE TABLE IF NOT EXISTS game_guesses (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				round_id UUID NOT NULL REFERENCES game_rounds(id) ON DELETE CASCADE,
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				guessed_etb BIGINT NOT NULL,
				actual_etb BIGINT NOT NULL,
				points INTEGER NOT NULL,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				UNIQUE(round_id, user_id)
			);

			CREATE INDEX IF NOT EXISTS idx_game_guesses_user ON game_guesses(user_id);
			CREATE INDEX IF NOT EXISTS idx_game_guesses_round ON game_guesses(round_id);
		`,
	},
	{
		Version: 12,
		Name:    "create_features_table",
		SQL: `
			CREATE TABLE IF NOT EXISTS property_features (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
				feature VARCHAR(100) NOT NULL
			);

			CREATE INDEX IF NOT EXISTS idx_property_features_property ON property_features(property_id);
		`,
	},
	{
		Version: 13,
		Name:    "create_delala_contacts_table",
		SQL: `
				CREATE TABLE IF NOT EXISTS delala_contacts (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					full_name VARCHAR(255) NOT NULL,
					phone VARCHAR(20) NOT NULL,
					whatsapp VARCHAR(20) NOT NULL,
					is_primary BOOLEAN NOT NULL DEFAULT false,
					created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
				);
			`,
	},
	{
		Version: 14,
		Name:    "auth_codes_refresh_tokens_email_verified",
		SQL: `
			ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified BOOLEAN NOT NULL DEFAULT false;

			CREATE TABLE IF NOT EXISTS auth_codes (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				purpose VARCHAR(30) NOT NULL,
				code_hash VARCHAR(128) NOT NULL,
				expires_at TIMESTAMPTZ NOT NULL,
				used_at TIMESTAMPTZ,
				attempts INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_auth_codes_user_purpose
				ON auth_codes(user_id, purpose, created_at DESC);

			CREATE TABLE IF NOT EXISTS refresh_tokens (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				token_hash VARCHAR(128) NOT NULL UNIQUE,
				expires_at TIMESTAMPTZ NOT NULL,
				revoked_at TIMESTAMPTZ,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
		`,
	},
	{
		Version: 15,
		Name:    "delala_contacts_user_link_and_index_fixes",
		SQL: `
			ALTER TABLE delala_contacts
				ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE CASCADE;
			CREATE UNIQUE INDEX IF NOT EXISTS idx_delala_contacts_user
				ON delala_contacts(user_id) WHERE user_id IS NOT NULL;

			-- idx_transactions_broker indexed property_id (duplicate of
			-- idx_transactions_property); brokers are reached via properties,
			-- so index the buyer instead.
			DROP INDEX IF EXISTS idx_transactions_broker;
			CREATE INDEX IF NOT EXISTS idx_transactions_buyer ON transactions(buyer_id);
			CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(payment_status);

			CREATE UNIQUE INDEX IF NOT EXISTS idx_property_features_unique
				ON property_features(property_id, feature);
			CREATE INDEX IF NOT EXISTS idx_properties_status_created
				ON properties(status, created_at DESC);
			CREATE INDEX IF NOT EXISTS idx_properties_broker_status
				ON properties(broker_id, status);
			CREATE INDEX IF NOT EXISTS idx_inquiries_property_created
				ON inquiries(property_id, created_at DESC);
			CREATE INDEX IF NOT EXISTS idx_favorites_user_created
				ON favorites(user_id, created_at DESC);
			CREATE INDEX IF NOT EXISTS idx_contact_events_property_type
				ON contact_events(property_id, contact_type);
			CREATE INDEX IF NOT EXISTS idx_audit_logs_action_created
				ON audit_logs(action, created_at DESC);
			CREATE INDEX IF NOT EXISTS idx_market_obs_neighborhood_date
				ON market_observations(neighborhood, observation_date DESC);
			CREATE INDEX IF NOT EXISTS idx_game_guesses_points
				ON game_guesses(user_id, points);
			-- At most one active game round at a time.
			CREATE UNIQUE INDEX IF NOT EXISTS idx_game_rounds_single_active
				ON game_rounds(is_active) WHERE is_active = true;
		`,
	},
	{
		Version: 16,
		Name:    "normalize_roles_and_check_constraints",
		SQL: `
			UPDATE users SET role = 'SUPER_ADMIN' WHERE role = 'ADMIN';

			DO $$ BEGIN
				ALTER TABLE users ADD CONSTRAINT chk_users_role
					CHECK (role IN ('CUSTOMER', 'DELALA', 'SUPER_ADMIN'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE properties ADD CONSTRAINT chk_properties_status
					CHECK (status IN ('AVAILABLE', 'RESERVED', 'SOLD', 'INACTIVE'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE properties ADD CONSTRAINT chk_properties_type
					CHECK (property_type IN ('HOUSE', 'APARTMENT', 'VILLA', 'CONDOMINIUM', 'LAND'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE properties ADD CONSTRAINT chk_properties_price
					CHECK (price_etb > 0);
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE inquiries ADD CONSTRAINT chk_inquiries_status
					CHECK (status IN ('NEW', 'CONTACTED', 'VIEWING_SCHEDULED', 'NEGOTIATING', 'COMPLETED', 'CANCELLED'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE property_media ADD CONSTRAINT chk_property_media_type
					CHECK (media_type IN ('IMAGE', 'VIDEO'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE contact_events ADD CONSTRAINT chk_contact_events_type
					CHECK (contact_type IN ('PHONE_REVEAL', 'WHATSAPP_CLICK', 'PHONE_CLICK'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE transactions ADD CONSTRAINT chk_transactions_status
					CHECK (payment_status IN ('PENDING', 'PARTIAL', 'COMPLETED', 'FAILED', 'REFUNDED'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			DO $$ BEGIN
				ALTER TABLE auth_codes ADD CONSTRAINT chk_auth_codes_purpose
					CHECK (purpose IN ('email_verification', 'password_reset'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
		`,
	},
	{
		Version: 17,
		Name:    "property_coordinates",
		SQL: `
			ALTER TABLE properties ADD COLUMN IF NOT EXISTS latitude DOUBLE PRECISION;
			ALTER TABLE properties ADD COLUMN IF NOT EXISTS longitude DOUBLE PRECISION;
			DO $$ BEGIN
				ALTER TABLE properties ADD CONSTRAINT chk_properties_coordinates
					CHECK (
						(latitude IS NULL AND longitude IS NULL)
						OR (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180)
					);
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
		`,
	},
	{
		Version: 18,
		Name:    "google_login_nullable_phone_password",
		SQL: `
			ALTER TABLE users ADD COLUMN IF NOT EXISTS google_subject TEXT;
			CREATE UNIQUE INDEX IF NOT EXISTS idx_users_google_subject
				ON users(google_subject) WHERE google_subject IS NOT NULL;
			-- Google-only accounts have no phone and no password.
			ALTER TABLE users ALTER COLUMN phone_number DROP NOT NULL;
			ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
			DO $$ BEGIN
				ALTER TABLE users ADD CONSTRAINT chk_users_has_credential
					CHECK (password_hash IS NOT NULL OR google_subject IS NOT NULL);
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
			-- One-time Google exchange codes reuse auth_codes.
			ALTER TABLE auth_codes DROP CONSTRAINT IF EXISTS chk_auth_codes_purpose;
			DO $$ BEGIN
				ALTER TABLE auth_codes ADD CONSTRAINT chk_auth_codes_purpose
					CHECK (purpose IN ('email_verification', 'password_reset', 'google_exchange'));
			EXCEPTION WHEN duplicate_object THEN NULL; END $$;
		`,
	},
}

type Migration struct {
	Version int
	Name    string
	SQL     string
}

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	// Serialize concurrent startups so two instances cannot race migrations.
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire migration connection: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", 727272); err != nil {
		return fmt.Errorf("failed to lock migrations: %w", err)
	}
	defer conn.Exec(ctx, "SELECT pg_advisory_unlock($1)", 727272)

	// Create migrations table if not exists
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get current version
	var currentVersion int
	err = pool.QueryRow(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("failed to get current migration version: %w", err)
	}

	log.Info().Int("current_version", currentVersion).Msg("Current migration version")

	for _, migration := range Migrations {
		if migration.Version <= currentVersion {
			continue
		}

		// Check if already applied
		var exists bool
		err = pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", migration.Version).Scan(&exists)
		if err == nil && exists {
			log.Info().Int("version", migration.Version).Str("name", migration.Name).Msg("Migration already applied, skipping")
			continue
		}

		log.Info().Int("version", migration.Version).Str("name", migration.Name).Msg("Applying migration")

		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %d: %w", migration.Version, err)
		}

		_, err = tx.Exec(ctx, migration.SQL)
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("failed to execute migration %d (%s): %w", migration.Version, migration.Name, err)
		}

		_, err = tx.Exec(ctx, "INSERT INTO schema_migrations (version, name) VALUES ($1, $2)", migration.Version, migration.Name)
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("failed to record migration %d: %w", migration.Version, err)
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", migration.Version, err)
		}

		log.Info().Int("version", migration.Version).Str("name", migration.Name).Msg("Migration applied successfully")
	}

	var finalVersion int
	pool.QueryRow(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&finalVersion)
	log.Info().Int("version", finalVersion).Msg("All migrations completed")

	return nil
}

// Helper function to run a single migration for testing
func RunMigration(ctx context.Context, pool *pgxpool.Pool, version int) error {
	for _, migration := range Migrations {
		if migration.Version == version {
			tx, err := pool.Begin(ctx)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, migration.SQL)
			if err != nil {
				tx.Rollback(ctx)
				return err
			}
			return tx.Commit(ctx)
		}
	}
	return fmt.Errorf("migration version %d not found", version)
}
