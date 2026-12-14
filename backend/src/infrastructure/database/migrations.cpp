#include "migrations.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <stdexcept>
#include <iostream>

namespace delala::infrastructure::database {

std::vector<MigrationManager::Migration> MigrationManager::getMigrations() {
    return {
        {
            1,
            "create_users_table",
            R"(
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
            )"
        },
        {
            2,
            "create_properties_table",
            R"(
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
            )"
        },
        {
            3,
            "create_property_media_table",
            R"(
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
            )"
        },
        {
            4,
            "create_favorites_table",
            R"(
                CREATE TABLE IF NOT EXISTS favorites (
                    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
                    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                    UNIQUE(user_id, property_id)
                );

                CREATE INDEX IF NOT EXISTS idx_favorites_user ON favorites(user_id);
                CREATE INDEX IF NOT EXISTS idx_favorites_property ON favorites(property_id);
            )"
        },
        {
            5,
            "create_inquiries_table",
            R"(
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
            )"
        },
        {
            6,
            "create_property_views_table",
            R"(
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
            )"
        },
        {
            7,
            "create_contact_events_table",
            R"(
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
            )"
        },
        {
            8,
            "create_market_observations_table",
            R"(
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
            )"
        },
        {
            9,
            "create_transactions_table",
            R"(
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
            )"
        },
        {
            10,
            "create_audit_logs_table",
            R"(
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
            )"
        },
        {
            11,
            "create_game_tables",
            R"(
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
            )"
        },
        {
            12,
            "create_features_table",
            R"(
                CREATE TABLE IF NOT EXISTS property_features (
                    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
                    feature VARCHAR(100) NOT NULL
                );

                CREATE INDEX IF NOT EXISTS idx_property_features_property ON property_features(property_id);
            )"
        }
    };
}

void MigrationManager::runMigrations(const DatabaseConfig& config) {
    pqxx::connection conn(config.connectionString());
    if (!conn.is_open()) {
        throw std::runtime_error("Failed to connect to database for migrations");
    }

    // Create migrations table if not exists
    {
        pqxx::work txn(conn);
        txn.exec(R"(
            CREATE TABLE IF NOT EXISTS schema_migrations (
                version INTEGER PRIMARY KEY,
                name VARCHAR(255) NOT NULL,
                applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
            );
        )");
        txn.commit();
    }

    auto migrations = getMigrations();
    int currentVersion = getCurrentVersion(conn);

    for (const auto& migration : migrations) {
        if (migration.version <= currentVersion) {
            continue;
        }

        if (isMigrationApplied(conn, migration.version)) {
            std::cout << "Migration " << migration.version << " (" << migration.name << ") already applied, skipping..." << std::endl;
            setVersion(conn, migration.version);
            continue;
        }

        std::cout << "Applying migration " << migration.version << ": " << migration.name << std::endl;

        try {
            pqxx::work txn(conn);
            txn.exec(migration.sql);
            txn.commit();
            markMigrationApplied(conn, migration.version, migration.name);
            setVersion(conn, migration.version);
            std::cout << "Migration " << migration.version << " applied successfully" << std::endl;
        } catch (const std::exception& e) {
            std::cerr << "Failed to apply migration " << migration.version << ": " << e.what() << std::endl;
            throw;
        }
    }

    std::cout << "All migrations completed. Current version: " << getCurrentVersion(conn) << std::endl;
}

int MigrationManager::getCurrentVersion(pqxx::connection& conn) {
    pqxx::work txn(conn);
    pqxx::result result = txn.exec("SELECT COALESCE(MAX(version), 0) FROM schema_migrations");
    return result[0][0].as<int>();
}

void MigrationManager::setVersion(pqxx::connection& conn, int version) {
    // Version is tracked in schema_migrations table
}

bool MigrationManager::isMigrationApplied(pqxx::connection& conn, int version) {
    pqxx::work txn(conn);
    pqxx::result result = txn.exec("SELECT 1 FROM schema_migrations WHERE version = " + std::to_string(version));
    return !result.empty();
}

void MigrationManager::markMigrationApplied(pqxx::connection& conn, int version, const std::string& name) {
    pqxx::work txn(conn);
    txn.exec("INSERT INTO schema_migrations (version, name) VALUES (" +
             std::to_string(version) + ", '" + txn.esc(name) + "')");
    txn.commit();
}

} // namespace delala::infrastructure::database