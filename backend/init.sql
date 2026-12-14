-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create enums
CREATE TYPE user_role AS ENUM ('CUSTOMER', 'DELALA', 'SUPER_ADMIN');
CREATE TYPE property_type AS ENUM ('APARTMENT', 'HOUSE', 'COMMERCIAL', 'LAND');
CREATE TYPE listing_type AS ENUM ('FOR_SALE', 'FOR_RENT');
CREATE TYPE property_status AS ENUM ('DRAFT', 'PENDING_APPROVAL', 'ACTIVE', 'SOLD', 'RENTED', 'EXPIRED', 'REJECTED');
CREATE TYPE media_type AS ENUM ('IMAGE', 'VIDEO', 'VIRTUAL_TOUR');
CREATE TYPE inquiry_status AS ENUM ('PENDING', 'RESPONDED', 'CLOSED');
CREATE TYPE transaction_type AS ENUM ('SALE', 'RENT');
CREATE TYPE transaction_status AS ENUM ('PENDING', 'COMPLETED', 'CANCELLED', 'DISPUTED');
CREATE TYPE contact_event_type AS ENUM ('PHONE_REVEAL', 'EMAIL_REVEAL', 'WHATSAPP_CLICK', 'CALL_INITIATED');
CREATE TYPE audit_action AS ENUM ('CREATE', 'UPDATE', 'DELETE', 'LOGIN', 'LOGOUT', 'PASSWORD_CHANGE', 'ROLE_CHANGE', 'PROPERTY_APPROVE', 'PROPERTY_REJECT', 'CONTACT_REVEAL');

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20),
    role user_role NOT NULL DEFAULT 'CUSTOMER',
    delala_id UUID REFERENCES users(id),
    is_active BOOLEAN NOT NULL DEFAULT true,
    email_verified BOOLEAN NOT NULL DEFAULT false,
    phone_verified BOOLEAN NOT NULL DEFAULT false,
    last_login TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Properties table
CREATE TABLE properties (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    delala_id UUID NOT NULL REFERENCES users(id),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    property_type property_type NOT NULL,
    listing_type listing_type NOT NULL,
    status property_status NOT NULL DEFAULT 'DRAFT',
    price_cents BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'ETB',
    address TEXT NOT NULL,
    city VARCHAR(100) NOT NULL,
    subcity VARCHAR(100),
    woreda VARCHAR(100),
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    bedrooms INTEGER,
    bathrooms INTEGER,
    area_sqm DECIMAL(10, 2),
    floor_number INTEGER,
    total_floors INTEGER,
    year_built INTEGER,
    has_parking BOOLEAN NOT NULL DEFAULT false,
    has_elevator BOOLEAN NOT NULL DEFAULT false,
    has_generator BOOLEAN NOT NULL DEFAULT false,
    has_water_tank BOOLEAN NOT NULL DEFAULT false,
    has_internet BOOLEAN NOT NULL DEFAULT false,
    has_security BOOLEAN NOT NULL DEFAULT false,
    is_featured BOOLEAN NOT NULL DEFAULT false,
    views_count INTEGER NOT NULL DEFAULT 0,
    favorites_count INTEGER NOT NULL DEFAULT 0,
    inquiries_count INTEGER NOT NULL DEFAULT 0,
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMP WITH TIME ZONE,
    rejected_reason TEXT,
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Property media table
CREATE TABLE property_media (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    media_type media_type NOT NULL,
    url TEXT NOT NULL,
    cloudinary_public_id VARCHAR(255),
    display_order INTEGER NOT NULL DEFAULT 0,
    is_primary BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Favorites table
CREATE TABLE favorites (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, property_id)
);

-- Inquiries table
CREATE TABLE inquiries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delala_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subject VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    status inquiry_status NOT NULL DEFAULT 'PENDING',
    response TEXT,
    responded_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Property views table
CREATE TABLE property_views (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    ip_address INET,
    user_agent TEXT,
    referrer TEXT,
    viewed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Contact events table
CREATE TABLE contact_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delala_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_type contact_event_type NOT NULL,
    contact_value VARCHAR(255),
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Market observations table
CREATE TABLE market_observations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    city VARCHAR(100) NOT NULL,
    subcity VARCHAR(100),
    woreda VARCHAR(100),
    property_type property_type NOT NULL,
    listing_type listing_type NOT NULL,
    avg_price_per_sqm_cents BIGINT,
    median_price_cents BIGINT,
    min_price_cents BIGINT,
    max_price_cents BIGINT,
    sample_size INTEGER NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(city, subcity, woreda, property_type, listing_type, period_start, period_end)
);

-- Transactions table
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    buyer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seller_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delala_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    transaction_type transaction_type NOT NULL,
    status transaction_status NOT NULL DEFAULT 'PENDING',
    agreed_price_cents BIGINT NOT NULL,
    commission_rate DECIMAL(5, 4) NOT NULL DEFAULT 0.0300,
    commission_amount_cents BIGINT NOT NULL,
    contract_document_url TEXT,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Audit logs table
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action audit_action NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Games table
CREATE TABLE games (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    guessed_price_cents BIGINT NOT NULL,
    actual_price_cents BIGINT NOT NULL,
    difference_cents BIGINT NOT NULL,
    percentage_error DECIMAL(10, 4) NOT NULL,
    score INTEGER NOT NULL,
    played_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Delala contacts table
CREATE TABLE delala_contacts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    delala_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    phone_number VARCHAR(20) NOT NULL,
    email VARCHAR(255),
    whatsapp_number VARCHAR(20),
    office_address TEXT,
    office_hours VARCHAR(100),
    is_primary BOOLEAN NOT NULL DEFAULT false,
    is_verified BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Refresh tokens table
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMP WITH TIME ZONE
);

-- Indexes for performance
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_delala_id ON users(delala_id);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_properties_delala_id ON properties(delala_id);
CREATE INDEX idx_properties_status ON properties(status);
CREATE INDEX idx_properties_city ON properties(city);
CREATE INDEX idx_properties_property_type ON properties(property_type);
CREATE INDEX idx_properties_listing_type ON properties(listing_type);
CREATE INDEX idx_properties_price_cents ON properties(price_cents);
CREATE INDEX idx_properties_created_at ON properties(created_at);
CREATE INDEX idx_properties_expires_at ON properties(expires_at);
CREATE INDEX idx_properties_is_featured ON properties(is_featured);
CREATE INDEX idx_property_media_property_id ON property_media(property_id);
CREATE INDEX idx_favorites_user_id ON favorites(user_id);
CREATE INDEX idx_favorites_property_id ON favorites(property_id);
CREATE INDEX idx_inquiries_property_id ON inquiries(property_id);
CREATE INDEX idx_inquiries_customer_id ON inquiries(customer_id);
CREATE INDEX idx_inquiries_delala_id ON inquiries(delala_id);
CREATE INDEX idx_inquiries_status ON inquiries(status);
CREATE INDEX idx_property_views_property_id ON property_views(property_id);
CREATE INDEX idx_property_views_user_id ON property_views(user_id);
CREATE INDEX idx_property_views_viewed_at ON property_views(viewed_at);
CREATE INDEX idx_contact_events_property_id ON contact_events(property_id);
CREATE INDEX idx_contact_events_customer_id ON contact_events(customer_id);
CREATE INDEX idx_contact_events_delala_id ON contact_events(delala_id);
CREATE INDEX idx_contact_events_created_at ON contact_events(created_at);
CREATE INDEX idx_market_observations_city ON market_observations(city);
CREATE INDEX idx_market_observations_property_type ON market_observations(property_type);
CREATE INDEX idx_market_observations_period ON market_observations(period_start, period_end);
CREATE INDEX idx_transactions_property_id ON transactions(property_id);
CREATE INDEX idx_transactions_buyer_id ON transactions(buyer_id);
CREATE INDEX idx_transactions_seller_id ON transactions(seller_id);
CREATE INDEX idx_transactions_delala_id ON transactions(delala_id);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX idx_games_user_id ON games(user_id);
CREATE INDEX idx_games_property_id ON games(property_id);
CREATE INDEX idx_games_played_at ON games(played_at);
CREATE INDEX idx_delala_contacts_delala_id ON delala_contacts(delala_id);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- Trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_properties_updated_at BEFORE UPDATE ON properties FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_inquiries_updated_at BEFORE UPDATE ON inquiries FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_transactions_updated_at BEFORE UPDATE ON transactions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_delala_contacts_updated_at BEFORE UPDATE ON delala_contacts FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert default SUPER_ADMIN user (password: admin123 - should be changed immediately)
INSERT INTO users (email, password_hash, full_name, role, is_active, email_verified, phone_verified)
VALUES ('admin@delala.com', '$argon2id$v=19$m=65536,t=3,p=4$c29tZXNhbHQ$X9fR2+JqK8vL7N3mP5zQ1w', 'System Administrator', 'SUPER_ADMIN', true, true, true)
ON CONFLICT (email) DO NOTHING;