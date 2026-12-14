# Delala Backend - Ethiopian Real Estate Marketplace

A high-performance C++20 backend for the Delala real estate marketplace, built with the Drogon web framework following Clean Architecture principles.

## 🏗️ Architecture

```
src/
├── domain/                 # Enterprise business rules (no dependencies)
│   ├── entities.hpp/cpp    # Core domain entities
│   ├── value_objects.hpp   # Validated value objects (Email, PhoneNumber, Money, etc.)
│   ├── enums.hpp/cpp       # Domain enums (UserRole, PropertyType, etc.)
│   └── exceptions.hpp      # Domain exceptions
├── application/            # Application business rules
│   ├── dtos.hpp            # Data Transfer Objects
│   ├── repository_interfaces.hpp  # Repository contracts
│   └── service_interfaces.hpp     # Service contracts
│   └── services/           # Service implementations
├── infrastructure/         # Frameworks & external services
│   ├── config/             # Configuration management
│   ├── database/           # Connection pool, migrations
│   ├── security/           # Password hashing (Argon2), JWT
│   ├── cloudinary/         # Media storage integration
│   └── repositories/       # Repository implementations
└── presentation/           # HTTP layer (Drogon controllers)
    ├── controllers/        # REST API controllers
    └── middleware/         # Auth & RBAC middleware
```

## 🚀 Features

- **Multi-Delala Platform**: Multiple brokers (Delalas) with strict data isolation
- **Role-Based Access Control**: CUSTOMER, DELALA, SUPER_ADMIN roles
- **Property Management**: Full CRUD with approval workflow
- **Media Uploads**: Cloudinary integration for images/videos/virtual tours
- **Broker Contact Protection**: Tracked contact reveal events (phone, email, WhatsApp)
- **Favorites & Inquiries**: Customer engagement features
- **Analytics & Market Insights**: Property views, conversion rates, price trends
- **House Price Guessing Game**: Gamified engagement with scoring
- **Audit Logging**: Comprehensive audit trail for all actions
- **JWT Authentication**: Access/refresh tokens with secure rotation

## 📋 Requirements

- C++20 compatible compiler (GCC 11+, Clang 13+, MSVC 19.30+)
- CMake 3.20+
- PostgreSQL 14+
- libpq-dev, libssl-dev, libsodium-dev
- nlohmann-json, fmt
- Drogon framework
- jwt-cpp
- GoogleTest (for testing)

## 🛠️ Building from Source

### Linux/macOS

```bash
# Install dependencies (Ubuntu/Debian)
sudo apt-get update && sudo apt-get install -y \
    build-essential cmake git libpq-dev libssl-dev libsodium-dev \
    nlohmann-json3-dev libfmt-dev pkg-config

# Install Drogon
cd /opt
git clone https://github.com/drogonframework/drogon.git
cd drogon && git submodule update --init
mkdir build && cd build
cmake .. -DCMAKE_BUILD_TYPE=Release
make -j$(nproc)
sudo make install
sudo ldconfig

# Install jwt-cpp
cd /opt
git clone https://github.com/Thalhammer/jwt-cpp.git
cd jwt-cpp && mkdir build && cd build
cmake .. -DCMAKE_BUILD_TYPE=Release
make -j$(nproc)
sudo make install

# Build Delala Backend
cd /path/to/delala/backend
mkdir build && cd build
cmake .. -DCMAKE_BUILD_TYPE=Release
make -j$(nproc)
```

### Using Docker (Recommended)

```bash
cd backend
docker-compose up --build
```

This starts:
- PostgreSQL database (port 5432)
- Backend API (port 8080)
- Frontend dev server (port 3000)

## ⚙️ Configuration

Copy `config.json` and adjust values:

```json
{
  "database": {
    "host": "localhost",
    "port": 5432,
    "name": "delala",
    "user": "delala_user",
    "password": "delala_password",
    "poolSize": 10
  },
  "jwt": {
    "secret": "your-super-secret-jwt-key-change-in-production",
    "accessTokenExpiryMinutes": 15,
    "refreshTokenExpiryDays": 7
  },
  "cloudinary": {
    "cloudName": "your-cloud-name",
    "apiKey": "your-api-key",
    "apiSecret": "your-api-secret"
  },
  "server": {
    "host": "0.0.0.0",
    "port": 8080,
    "threads": 4,
    "logLevel": 3
  }
}
```

### Environment Variables (Docker)

All config values can be overridden via environment variables:

```bash
DATABASE_HOST=postgres
DATABASE_PORT=5432
DATABASE_NAME=delala
DATABASE_USER=delala_user
DATABASE_PASSWORD=delala_password
JWT_SECRET=your-production-secret
CLOUDINARY_CLOUD_NAME=your-cloud
CLOUDINARY_API_KEY=your-key
CLOUDINARY_API_SECRET=your-secret
```

## 🏃 Running

```bash
# Development
./build/delala-backend

# Production (with Docker)
docker-compose up -d
```

The API will be available at `http://localhost:8080`

## 📚 API Documentation

### Authentication
```
POST   /api/auth/register          # Register new user
POST   /api/auth/login             # Login
POST   /api/auth/refresh           # Refresh access token
POST   /api/auth/logout            # Logout (revoke refresh token)
POST   /api/auth/change-password   # Change password
GET    /api/auth/me                # Get current user profile
```

### Properties
```
POST   /api/properties                    # Create property (DELALA)
GET    /api/properties                    # List properties (with filters)
GET    /api/properties/:id                # Get property details
PUT    /api/properties/:id                # Update property (owner DELALA)
DELETE /api/properties/:id                # Delete property (owner DELALA)
POST   /api/properties/:id/submit         # Submit for approval (DELALA)
POST   /api/properties/:id/approve        # Approve property (SUPER_ADMIN)
POST   /api/properties/:id/reject         # Reject property (SUPER_ADMIN)
POST   /api/properties/:id/media          # Add media (DELALA)
DELETE /api/properties/:id/media/:mediaId # Delete media (DELALA)
GET    /api/properties/:id/media          # Get property media
```

### Favorites
```
POST   /api/favorites              # Add to favorites
DELETE /api/favorites/:propertyId  # Remove from favorites
GET    /api/favorites              # List user's favorites
GET    /api/favorites/check/:propertyId  # Check if favorited
```

### Inquiries
```
POST   /api/inquiries                    # Create inquiry (CUSTOMER)
GET    /api/inquiries                    # List inquiries (DELALA: own properties, CUSTOMER: own)
GET    /api/inquiries/:id                # Get inquiry details
POST   /api/inquiries/:id/respond        # Respond to inquiry (DELALA)
```

### Contact Protection
```
POST   /api/contact/phone-reveal    # Reveal phone number (tracked)
POST   /api/contact/email-reveal    # Reveal email (tracked)
POST   /api/contact/whatsapp-click  # Track WhatsApp click
GET    /api/contact/events          # List contact events (DELALA: own properties)
```

### Analytics
```
GET    /api/analytics/properties/:id        # Property analytics (DELALA)
GET    /api/analytics/delala/dashboard      # Delala dashboard (DELALA)
GET    /api/analytics/platform/overview     # Platform overview (SUPER_ADMIN)
```

### Market Insights
```
GET    /api/market-insights/trends          # Price trends
GET    /api/market-insights/areas           # Area comparisons
GET    /api/market-insights/recommendations # Investment recommendations
```

### Game
```
POST   /api/game/play              # Play price guessing game
GET    /api/game/leaderboard       # Global leaderboard
GET    /api/game/history           # User's game history
```

### Admin
```
GET    /api/admin/users                    # List all users (SUPER_ADMIN)
PUT    /api/admin/users/:id/role           # Change user role (SUPER_ADMIN)
PUT    /api/admin/users/:id/status         # Activate/deactivate user (SUPER_ADMIN)
GET    /api/admin/properties/pending       # Pending approvals (SUPER_ADMIN)
GET    /api/admin/audit-logs               # Audit logs (SUPER_ADMIN)
GET    /api/admin/stats                    # Platform statistics (SUPER_ADMIN)
```

## 🧪 Testing

```bash
# Build with tests
cmake .. -DCMAKE_BUILD_TYPE=Debug
make -j$(nproc)

# Run tests
./build/run_tests
```

### Test Coverage
- **Auth Service**: Registration, login, token validation, refresh, password change
- **Property Service**: CRUD, approval workflow, media management, filters
- **Repositories**: User, Property, Favorite, Inquiry CRUD operations
- **Value Objects**: Email, PhoneNumber, Password, Money, Address, Coordinates validation
- **Security**: Argon2 hashing, JWT token generation/validation

## 🗄️ Database Schema

Key tables:
- `users` - All users (customers, delalas, admins)
- `properties` - Property listings with full details
- `property_media` - Images, videos, virtual tours
- `favorites` - User property favorites
- `inquiries` - Customer inquiries to delalas
- `property_views` - View tracking for analytics
- `contact_events` - Broker contact reveal tracking
- `market_observations` - Aggregated market data
- `transactions` - Completed sales/rentals
- `audit_logs` - Comprehensive audit trail
- `games` - Price guessing game results
- `delala_contacts` - Verified broker contact info
- `refresh_tokens` - JWT refresh token store

## 🔐 Security

- **Password Hashing**: Argon2id via libsodium (memory-hard, resistant to GPU attacks)
- **JWT Tokens**: RS256 signing, short-lived access tokens (15min), rotating refresh tokens (7 days)
- **SQL Injection Prevention**: Parameterized queries via libpqxx
- **Role-Based Access**: Middleware-enforced RBAC at controller level
- **Data Isolation**: Delala-scoped queries prevent cross-broker data leaks
- **Audit Logging**: All sensitive actions logged with user context

## 📦 Deployment

### Production Checklist
1. Change default JWT secret in config
2. Configure Cloudinary credentials
3. Use strong PostgreSQL passwords
4. Enable TLS/SSL (reverse proxy recommended)
5. Set up database backups
6. Configure log aggregation
7. Set up monitoring/alerting

### Docker Production
```bash
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

## 🤝 Contributing

1. Follow Clean Architecture boundaries
2. Write tests for new features
3. Run clang-format before committing
4. Ensure all tests pass
5. Update documentation

## 📄 License

Proprietary - Delala Platform