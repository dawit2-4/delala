# Delala Backend - Go/Gin Implementation

This is the Go/Gin implementation of the Delala real estate platform backend, migrated from the original C++20/Drogon implementation.

## Architecture

This project follows Clean Architecture with clear separation of concerns:

```
backend-go/
├── cmd/
│   └── server/                 # Application entry point
├── internal/
│   ├── application/            # Application layer (use cases)
│   │   ├── dtos/               # Data Transfer Objects
│   │   ├── ports/              # Interfaces (repository & service contracts)
│   │   └── services/           # Business logic implementations
│   ├── domain/                 # Domain layer (core business logic)
│   │   ├── entities/           # Domain entities
│   │   ├── enums/              # Enumeration types
│   │   ├── errors/             # Domain errors
│   │   └── valueobjects/       # Value objects
│   ├── infrastructure/         # Infrastructure layer (external concerns)
│   │   ├── cloudinary/         # Cloudinary integration (stub)
│   │   ├── config/             # Configuration management
│   │   ├── database/           # Database connection & migrations
│   │   ├── email/              # Email service (stub)
│   │   ├── repositories/       # Repository implementations
│   │   └── security/           # Security services (password hashing, JWT)
│   └── presentation/           # Presentation layer (HTTP handlers)
│       ├── handlers/           # HTTP handlers
│       └── middleware/         # HTTP middleware
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── .env.example
```

## Features

- **Authentication & Authorization**: JWT-based auth with access/refresh tokens, bcrypt password hashing
- **Property Management**: CRUD operations for property listings with media and features
- **Favorites**: Users can save/unsave properties
- **Inquiries**: Customers can inquire about properties, brokers can manage inquiries
- **Contact Events**: Track phone reveals, WhatsApp clicks, phone clicks
- **Analytics**: Platform, broker, and property analytics
- **Market Insights**: Market observations, neighborhood stats, price trends
- **Price Guessing Game**: Interactive game for user engagement
- **Admin Panel**: User/property/transaction management, audit logs

## Prerequisites

- Go 1.23+
- PostgreSQL 16+
- Docker & Docker Compose (for containerized deployment)

## Getting Started

### Local Development

1. **Clone the repository and navigate to backend-go:**
   ```bash
   cd backend-go
   ```

2. **Copy environment file:**
   ```bash
   cp .env.example .env
   ```

3. **Update .env with your configuration** (database credentials, JWT secret, etc.)

4. **Start PostgreSQL (if not running):**
   ```bash
   docker-compose up -d postgres
   ```

5. **Run the application:**
   ```bash
   go run ./cmd/server
   ```

   Or with air for hot reload:
   ```bash
   air
   ```

6. **Access the API at:** http://localhost:8080
   - Health check: http://localhost:8080/health

### Docker Deployment

1. **Build and start all services:**
   ```bash
   docker-compose up -d --build
   ```

2. **View logs:**
   ```bash
   docker-compose logs -f backend
   ```

3. **Stop services:**
   ```bash
   docker-compose down
   ```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - Logout (protected)
- `GET /api/v1/auth/me` - Get current user (protected)
- `POST /api/v1/auth/change-password` - Change password (protected)
- `POST /api/v1/auth/forgot-password` - Request password reset
- `POST /api/v1/auth/reset-password` - Reset password
- `POST /api/v1/auth/verify-email` - Verify email
- `POST /api/v1/auth/resend-verification` - Resend verification email

### Properties
- `GET /api/v1/properties` - List properties (with filters)
- `GET /api/v1/properties/featured` - Get featured properties
- `GET /api/v1/properties/:id` - Get property by ID
- `GET /api/v1/properties/:id/similar` - Get similar properties
- `POST /api/v1/properties/:id/views` - Increment view count
- `POST /api/v1/properties` - Create property (protected, broker)
- `PUT /api/v1/properties/:id` - Update property (protected, broker)
- `DELETE /api/v1/properties/:id` - Delete property (protected, broker)
- `GET /api/v1/properties/my` - Get my properties (protected, broker)

### Property Media
- `POST /api/v1/properties/media` - Upload media (protected, broker)
- `DELETE /api/v1/properties/:propertyId/media/:mediaId` - Delete media (protected, broker)
- `PUT /api/v1/properties/:propertyId/media/:mediaId/primary` - Set primary media (protected, broker)

### Favorites
- `POST /api/v1/favorites` - Add to favorites (protected)
- `GET /api/v1/favorites` - List favorites (protected)
- `GET /api/v1/favorites/:propertyId/check` - Check if favorited (protected)
- `DELETE /api/v1/favorites/:propertyId` - Remove from favorites (protected)

### Inquiries
- `POST /api/v1/inquiries` - Submit inquiry (protected)
- `GET /api/v1/inquiries/my` - List my inquiries (protected)
- `GET /api/v1/inquiries/property/:propertyId` - List inquiries for property (protected, broker)
- `PUT /api/v1/inquiries/:id/status` - Update inquiry status (protected, broker)

### Contacts
- `GET /api/v1/contacts/delalas/:delalaId` - Get broker contact info
- `POST /api/v1/contacts/events` - Record contact event (protected)
- `GET /api/v1/contacts/events` - Get broker contact events (protected, broker)
- `GET /api/v1/contacts/analytics` - Get contact analytics (protected, broker)

### Analytics
- `GET /api/v1/analytics/me` - Get my analytics (protected, broker)
- `GET /api/v1/analytics/properties` - Get property analytics (protected, broker)
- `GET /api/v1/analytics/overview` - Platform overview (admin)
- `GET /api/v1/analytics/delalas/:delalaId` - Delala analytics (admin)
- `GET /api/v1/analytics/top-properties` - Top properties (admin)

### Market Insights
- `GET /api/v1/market-insights` - List all observations
- `GET /api/v1/market-insights/neighborhood-stats` - Neighborhood statistics
- `GET /api/v1/market-insights/price-trends` - Price trends
- `POST /api/v1/market-insights` - Create observation (admin)
- `PUT /api/v1/market-insights/:id` - Update observation (admin)
- `DELETE /api/v1/market-insights/:id` - Delete observation (admin)

### Game
- `GET /api/v1/game/round` - Get current round (protected)
- `POST /api/v1/game/guess` - Submit guess (protected)
- `GET /api/v1/game/leaderboard` - Get leaderboard (protected)
- `GET /api/v1/game/history` - Get my history (protected)
- `GET /api/v1/game/rank` - Get my rank (protected)

### Admin
- `POST /api/v1/admin/delalas` - Create delala (admin)
- `GET /api/v1/admin/delalas` - List delalas (admin)
- `PUT /api/v1/admin/delalas/:id/activate` - Activate delala (admin)
- `PUT /api/v1/admin/delalas/:id/deactivate` - Deactivate delala (admin)
- `GET /api/v1/admin/customers` - List customers (admin)
- `GET /api/v1/admin/analytics` - Platform analytics (admin)
- `GET /api/v1/admin/stats` - Platform stats (admin)
- `GET /api/v1/admin/users` - List all users (admin)
- `PUT /api/v1/admin/users/:id/role` - Update user role (admin)
- `GET /api/v1/admin/properties` - List all properties (admin)
- `PUT /api/v1/admin/properties/:id/feature` - Feature property (admin)
- `DELETE /api/v1/admin/properties/:id` - Delete property (admin)
- `GET /api/v1/admin/transactions` - List all transactions (admin)
- `PUT /api/v1/admin/transactions/:id/status` - Update transaction status (admin)
- `GET /api/v1/admin/audit-logs` - Get audit logs (admin)

## Database Migrations

Migrations run automatically on application startup. They are defined in `internal/infrastructure/database/migrations.go`.

To run migrations manually:
```bash
go run ./cmd/server -migrate
```

## Project Structure Details

### Domain Layer
- **Entities**: User, Property, PropertyMedia, Favorite, Inquiry, PropertyView, ContactEvent, MarketObservation, Transaction, AuditLog, DelalaContact, GameRound, GameGuess, PropertyFeature
- **Enums**: UserRole, PropertyType, PropertyStatus, MediaType, InquiryStatus, ContactType, PaymentStatus
- **Value Objects**: PhoneNumber, Email, UUID, Money
- **Errors**: Typed domain errors with codes (VALIDATION_ERROR, NOT_FOUND, FORBIDDEN, etc.)

### Application Layer
- **Services**: AuthService, PropertyService, FavoriteService, InquiryService, ContactService, AnalyticsService, MarketInsightService, GameService, AdminService
- **Ports**: Repository and service interfaces for dependency inversion

### Infrastructure Layer
- **Repositories**: PostgreSQL implementations using pgx/v5
- **Security**: Bcrypt password hashing, HS256 JWT tokens
- **Database**: Connection pooling, health checks, migrations
- **Config**: Environment-based configuration with godotenv

### Presentation Layer
- **Handlers**: REST API handlers with proper error handling
- **Middleware**: JWT authentication, CORS, role-based authorization

## Environment Variables

See `.env.example` for all available configuration options.

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/application/services/...
```

## Code Quality

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Check for vulnerabilities
govulncheck ./...
```

## License

This project is part of the Delala real estate platform.