package services

import (
	"context"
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
	userRepo       ports.UserRepository
	propertyRepo   ports.PropertyRepository
	transactionRepo ports.TransactionRepository
	auditLogRepo   ports.AuditLogRepository
	passwordHasher ports.PasswordHasher
}

func NewAdminService(
	userRepo ports.UserRepository,
	propertyRepo ports.PropertyRepository,
	transactionRepo ports.TransactionRepository,
	auditLogRepo ports.AuditLogRepository,
	passwordHasher ports.PasswordHasher,
) *AdminService {
	return &AdminService{
		userRepo:        userRepo,
		propertyRepo:    propertyRepo,
		transactionRepo: transactionRepo,
		auditLogRepo:    auditLogRepo,
		passwordHasher:  passwordHasher,
	}
}

func (s *AdminService) CreateDelala(ctx context.Context, fullName, phoneNumber string, email *string, password string) (*entities.User, error) {
	phone, err := valueobjects.NewPhoneNumber(phoneNumber)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	// Check if phone already exists
	exists, err := s.userRepo.ExistsByPhoneNumber(ctx, phone)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to check phone existence", err)
	}
	if exists {
		return nil, errors.NewConflictError("phone number already registered")
	}

	// Check email if provided
	var emailVO *valueobjects.Email
	if email != nil && *email != "" {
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

	// Hash password
	passwordHash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to hash password", err)
	}

	// Create delala user
	now := time.Now()
	user := &entities.User{
		ID:           uuid.New(),
		FullName:     fullName,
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

	// Log audit
	s.logAudit(ctx, nil, "CREATE_DELALA", "user", &user.ID, nil, map[string]interface{}{
		"full_name":    user.FullName,
		"phone_number": user.PhoneNumber.Value(),
		"email":        email,
		"role":         user.Role.String(),
	}, "", "")

	return user, nil
}

func (s *AdminService) ListDelalas(ctx context.Context) ([]*entities.User, error) {
	users, err := s.userRepo.FindByRole(ctx, enums.UserRoleDelala)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find delalas", err)
	}
	return users, nil
}

func (s *AdminService) ActivateDelala(ctx context.Context, id uuid.UUID) error {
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

	user.IsActive = true
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update delala", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "ACTIVATE_DELALA", "user", &id, map[string]interface{}{
		"is_active": false,
	}, map[string]interface{}{
		"is_active": true,
	}, "", "")

	return nil
}

func (s *AdminService) DeactivateDelala(ctx context.Context, id uuid.UUID) error {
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

	user.IsActive = false
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update delala", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "DEACTIVATE_DELALA", "user", &id, map[string]interface{}{
		"is_active": true,
	}, map[string]interface{}{
		"is_active": false,
	}, "", "")

	return nil
}

func (s *AdminService) ListCustomers(ctx context.Context) ([]*entities.User, error) {
	users, err := s.userRepo.FindByRole(ctx, enums.UserRoleCustomer)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find customers", err)
	}
	return users, nil
}

func (s *AdminService) GetPlatformAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error) {
	// This would delegate to AnalyticsService
	// For now, return empty
	return &dtos.OverviewAnalyticsDTO{}, nil
}

func (s *AdminService) GetAllUsers(ctx context.Context) ([]*entities.User, error) {
	users, err := s.userRepo.FindAll(ctx, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find users", err)
	}
	return users, nil
}

func (s *AdminService) UpdateUserRole(ctx context.Context, id uuid.UUID, role enums.UserRole) error {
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

	// Log audit
	s.logAudit(ctx, nil, "UPDATE_USER_ROLE", "user", &id, map[string]interface{}{
		"role": oldRole.String(),
	}, map[string]interface{}{
		"role": role.String(),
	}, "", "")

	return nil
}

func (s *AdminService) GetAllProperties(ctx context.Context) ([]*entities.Property, error) {
	properties, err := s.propertyRepo.FindAll(ctx, dtos.PropertyFilters{}, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find properties", err)
	}
	return properties, nil
}

func (s *AdminService) FeatureProperty(ctx context.Context, id uuid.UUID) error {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}

	property.IsFeatured = true
	property.UpdatedAt = time.Now()

	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return errors.NewDatabaseError("failed to update property", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "FEATURE_PROPERTY", "property", &id, map[string]interface{}{
		"is_featured": false,
	}, map[string]interface{}{
		"is_featured": true,
	}, "", "")

	return nil
}

func (s *AdminService) DeleteProperty(ctx context.Context, id uuid.UUID) error {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}

	if err := s.propertyRepo.DeleteByID(ctx, id); err != nil {
		return errors.NewDatabaseError("failed to delete property", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "DELETE_PROPERTY_ADMIN", "property", &id, map[string]interface{}{
		"title": property.Title,
	}, nil, "", "")

	return nil
}

func (s *AdminService) GetAllTransactions(ctx context.Context) ([]*entities.Transaction, error) {
	transactions, err := s.transactionRepo.FindAll(ctx, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find transactions", err)
	}
	return transactions, nil
}

func (s *AdminService) UpdateTransactionStatus(ctx context.Context, id uuid.UUID, status enums.PaymentStatus) error {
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

	// Log audit
	s.logAudit(ctx, nil, "UPDATE_TRANSACTION_STATUS", "transaction", &id, map[string]interface{}{
		"status": oldStatus.String(),
	}, map[string]interface{}{
		"status": status.String(),
	}, "", "")

	return nil
}

func (s *AdminService) GetPlatformStats(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error) {
	// Delegate to AnalyticsService
	return &dtos.OverviewAnalyticsDTO{}, nil
}

func (s *AdminService) GetAuditLogs(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error) {
	// This would need a FindAll method on audit log repo
	logs, err := s.auditLogRepo.FindByUserID(ctx, uuid.Nil, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find audit logs", err)
	}
	return logs, nil
}

func (s *AdminService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
	auditLog := &entities.AuditLog{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		EntityType: entityType,
		EntityID:  entityID,
		OldValues: "{}",
		NewValues: "{}",
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}

	if err := s.auditLogRepo.Save(ctx, auditLog); err != nil {
		log.Error().Err(err).Msg("Failed to save audit log")
	}
}