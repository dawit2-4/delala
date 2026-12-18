package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
)

type AdminService struct {
	userRepo        ports.UserRepository
	propertyRepo    ports.PropertyRepository
	propertyService *PropertyService
	transactionRepo ports.TransactionRepository
	auditLogRepo    ports.AuditLogRepository
	refreshRepo     ports.RefreshTokenRepository
	contactRepo     ports.DelalaContactRepository
	analytics       ports.AnalyticsService
	passwordHasher  ports.PasswordHasher
}

func NewAdminService(
	userRepo ports.UserRepository,
	propertyRepo ports.PropertyRepository,
	propertyService *PropertyService,
	transactionRepo ports.TransactionRepository,
	auditLogRepo ports.AuditLogRepository,
	refreshRepo ports.RefreshTokenRepository,
	contactRepo ports.DelalaContactRepository,
	analytics ports.AnalyticsService,
	passwordHasher ports.PasswordHasher,
) *AdminService {
	return &AdminService{
		userRepo:        userRepo,
		propertyRepo:    propertyRepo,
		propertyService: propertyService,
		transactionRepo: transactionRepo,
		auditLogRepo:    auditLogRepo,
		refreshRepo:     refreshRepo,
		contactRepo:     contactRepo,
		analytics:       analytics,
		passwordHasher:  passwordHasher,
	}
}

func (s *AdminService) CreateDelala(ctx context.Context, actorID uuid.UUID, fullName, phoneNumber string, email *string, password string) (*entities.User, error) {
	phone, err := valueobjects.NewPhoneNumber(phoneNumber)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}
	exists, err := s.userRepo.ExistsByPhoneNumber(ctx, phone)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to check phone existence", err)
	}
	if exists {
		return nil, errors.NewConflictError("phone number already registered")
	}
	var emailVO *valueobjects.Email
	if email != nil && strings.TrimSpace(*email) != "" {
		e, err := valueobjects.NewEmail(*email)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		exists, err = s.userRepo.ExistsByEmail(ctx, e)
		if err != nil {
			return nil, errors.NewDatabaseError("failed to check email existence", err)
		}
		if exists {
			return nil, errors.NewConflictError("email already registered")
		}
		emailVO = &e
	}
	if err := ValidateStrongPassword(password); err != nil {
		return nil, err
	}
	passwordHash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to hash password", err)
	}

	now := time.Now()
	user := &entities.User{
		ID:           uuid.New(),
		FullName:     strings.TrimSpace(fullName),
		PhoneNumber:  phone,
		Email:        emailVO,
		PasswordHash: passwordHash,
		Role:         enums.UserRoleDelala,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, errors.NewDatabaseError("failed to save delala", err)
	}
	if s.contactRepo != nil {
		contact := &entities.DelalaContact{
			ID: uuid.New(), UserID: &user.ID, FullName: user.FullName,
			Phone: phone.Value(), WhatsApp: phone.Value(), CreatedAt: now,
		}
		if err := s.contactRepo.UpsertForUser(ctx, contact); err != nil {
			log.Error().Err(err).Msg("Failed to create delala contact")
		}
	}
	writeAudit(ctx, s.auditLogRepo, &actorID, "CREATE_DELALA", "user", &user.ID, nil,
		map[string]interface{}{"role": user.Role.String()}, "", "")
	return user, nil
}

func (s *AdminService) ListDelalas(ctx context.Context) ([]*entities.User, error) {
	users, err := s.userRepo.FindByRole(ctx, enums.UserRoleDelala)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find delalas", err)
	}
	return users, nil
}

func (s *AdminService) setDelalaActive(ctx context.Context, actorID, id uuid.UUID, active bool) error {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find delala", err)
	}
	if user == nil {
		return errors.NewNotFoundError("delala not found")
	}
	if user.Role != enums.UserRoleDelala {
		return errors.NewForbiddenError("user is not a delala")
	}
	oldActive := user.IsActive
	user.IsActive = active
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update delala", err)
	}
	if !active {
		if err := s.refreshRepo.RevokeAllForUser(ctx, id); err != nil {
			log.Error().Err(err).Msg("Failed to revoke refresh tokens for deactivated delala")
		}
	}
	action := "ACTIVATE_DELALA"
	if !active {
		action = "DEACTIVATE_DELALA"
	}
	writeAudit(ctx, s.auditLogRepo, &actorID, action, "user", &id,
		map[string]interface{}{"is_active": oldActive},
		map[string]interface{}{"is_active": active}, "", "")
	return nil
}

func (s *AdminService) ActivateDelala(ctx context.Context, actorID, id uuid.UUID) error {
	return s.setDelalaActive(ctx, actorID, id, true)
}

func (s *AdminService) DeactivateDelala(ctx context.Context, actorID, id uuid.UUID) error {
	return s.setDelalaActive(ctx, actorID, id, false)
}

func (s *AdminService) ListCustomers(ctx context.Context) ([]*entities.User, error) {
	users, err := s.userRepo.FindByRole(ctx, enums.UserRoleCustomer)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find customers", err)
	}
	return users, nil
}

func (s *AdminService) GetPlatformAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error) {
	return s.analytics.GetOverviewAnalytics(ctx)
}

func (s *AdminService) GetPlatformStats(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error) {
	return s.analytics.GetOverviewAnalytics(ctx)
}

func (s *AdminService) GetAllUsers(ctx context.Context, page, pageSize int) ([]*entities.User, int64, error) {
	users, err := s.userRepo.FindAll(ctx, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, errors.NewDatabaseError("failed to find users", err)
	}
	total, err := s.userRepo.CountAll(ctx)
	if err != nil {
		return nil, 0, errors.NewDatabaseError("failed to count users", err)
	}
	return users, total, nil
}

func (s *AdminService) UpdateUserRole(ctx context.Context, actorID, id uuid.UUID, role enums.UserRole) error {
	if actorID == id {
		return errors.NewValidationError("you cannot change your own role")
	}
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return errors.NewNotFoundError("user not found")
	}
	oldRole := user.Role
	user.Role = role
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update user role", err)
	}
	// Existing tokens carry the old role; force re-login.
	if err := s.refreshRepo.RevokeAllForUser(ctx, id); err != nil {
		log.Error().Err(err).Msg("Failed to revoke refresh tokens after role change")
	}
	if role == enums.UserRoleDelala && s.contactRepo != nil {
		contact := &entities.DelalaContact{
			ID: uuid.New(), UserID: &user.ID, FullName: user.FullName,
			Phone: user.PhoneNumber.Value(), WhatsApp: user.PhoneNumber.Value(),
			CreatedAt: time.Now(),
		}
		if err := s.contactRepo.UpsertForUser(ctx, contact); err != nil {
			log.Error().Err(err).Msg("Failed to create delala contact after role change")
		}
	}
	writeAudit(ctx, s.auditLogRepo, &actorID, "UPDATE_USER_ROLE", "user", &id,
		map[string]interface{}{"role": oldRole.String()},
		map[string]interface{}{"role": role.String()}, "", "")
	return nil
}

func (s *AdminService) GetAllProperties(ctx context.Context) ([]*ports.PropertyWithMedia, error) {
	all := "ALL"
	properties, err := s.propertyRepo.FindAll(ctx, dtos.PropertyFilters{Status: &all}, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find properties", err)
	}
	return s.propertyService.withMedia(ctx, properties)
}

func (s *AdminService) FeatureProperty(ctx context.Context, actorID, id uuid.UUID, featured bool) error {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}
	oldFeatured := property.IsFeatured
	property.IsFeatured = featured
	property.UpdatedAt = time.Now()
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return errors.NewDatabaseError("failed to update property", err)
	}
	writeAudit(ctx, s.auditLogRepo, &actorID, "FEATURE_PROPERTY", "property", &id,
		map[string]interface{}{"is_featured": oldFeatured},
		map[string]interface{}{"is_featured": featured}, "", "")
	return nil
}

func (s *AdminService) DeleteProperty(ctx context.Context, actorID, id uuid.UUID) error {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}
	return s.propertyService.deleteProperty(ctx, property, actorID, "DELETE_PROPERTY_ADMIN")
}

func (s *AdminService) GetAllTransactions(ctx context.Context) ([]*entities.Transaction, error) {
	transactions, err := s.transactionRepo.FindAll(ctx, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find transactions", err)
	}
	return transactions, nil
}

func (s *AdminService) UpdateTransactionStatus(ctx context.Context, actorID, id uuid.UUID, status enums.PaymentStatus) error {
	transaction, err := s.transactionRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find transaction", err)
	}
	if transaction == nil {
		return errors.NewNotFoundError("transaction not found")
	}
	oldStatus := transaction.PaymentStatus
	transaction.PaymentStatus = status
	if err := s.transactionRepo.Update(ctx, transaction); err != nil {
		return errors.NewDatabaseError("failed to update transaction", err)
	}
	writeAudit(ctx, s.auditLogRepo, &actorID, "UPDATE_TRANSACTION_STATUS", "transaction", &id,
		map[string]interface{}{"status": oldStatus.String()},
		map[string]interface{}{"status": status.String()}, "", "")
	return nil
}

func (s *AdminService) GetAuditLogs(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error) {
	logs, err := s.auditLogRepo.FindAll(ctx, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find audit logs", err)
	}
	return logs, nil
}

var _ ports.AdminService = (*AdminService)(nil)
