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
	}

type Migration struct {
	Version int
	Name    string
	SQL     string
}

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	// Create migrations table if not exists
	_, err := pool.Exec(ctx, `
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
		err = pool.QueryRow(ctx, "SELECT 1 FROM schema_migrations WHERE version = $1", migration.Version).Scan(&exists)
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