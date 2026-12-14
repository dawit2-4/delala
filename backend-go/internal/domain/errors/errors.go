package errors

import "errors"

var (
	ErrValidation       = errors.New("validation error")
	ErrNotFound         = errors.New("not found")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrConflict         = errors.New("conflict")
	ErrBusinessRule     = errors.New("business rule violation")
	ErrDatabase         = errors.New("database error")
	ErrExternalService  = errors.New("external service error")
	ErrAuthentication   = errors.New("authentication failed")
)

type DomainError struct {
	Code    string
	Message string
	Err     error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

func NewValidationError(message string) *DomainError {
	return &DomainError{Code: "VALIDATION_ERROR", Message: message, Err: ErrValidation}
}

func NewNotFoundError(message string) *DomainError {
	return &DomainError{Code: "NOT_FOUND", Message: message, Err: ErrNotFound}
}

func NewUnauthorizedError(message string) *DomainError {
	return &DomainError{Code: "UNAUTHORIZED", Message: message, Err: ErrUnauthorized}
}

func NewForbiddenError(message string) *DomainError {
	return &DomainError{Code: "FORBIDDEN", Message: message, Err: ErrForbidden}
}

func NewConflictError(message string) *DomainError {
	return &DomainError{Code: "CONFLICT", Message: message, Err: ErrConflict}
}

func NewBusinessRuleError(message string) *DomainError {
	return &DomainError{Code: "BUSINESS_RULE", Message: message, Err: ErrBusinessRule}
}

func NewDatabaseError(message string, err error) *DomainError {
	return &DomainError{Code: "DATABASE_ERROR", Message: message, Err: err}
}

func NewExternalServiceError(message string, err error) *DomainError {
	return &DomainError{Code: "EXTERNAL_SERVICE_ERROR", Message: message, Err: err}
}

func NewAuthenticationError(message string) *DomainError {
	return &DomainError{Code: "AUTHENTICATION_ERROR", Message: message, Err: ErrAuthentication}
}

// IsValidationError checks if error is a validation error
func IsValidationError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "VALIDATION_ERROR"
}

// IsNotFoundError checks if error is a not found error
func IsNotFoundError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "NOT_FOUND"
}

// IsUnauthorizedError checks if error is an unauthorized error
func IsUnauthorizedError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "UNAUTHORIZED"
}

// IsForbiddenError checks if error is a forbidden error
func IsForbiddenError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "FORBIDDEN"
}

// IsConflictError checks if error is a conflict error
func IsConflictError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "CONFLICT"
}

// IsBusinessRuleError checks if error is a business rule error
func IsBusinessRuleError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "BUSINESS_RULE"
}

// IsDatabaseError checks if error is a database error
func IsDatabaseError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "DATABASE_ERROR"
}

// IsExternalServiceError checks if error is an external service error
func IsExternalServiceError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "EXTERNAL_SERVICE_ERROR"
}

// IsAuthenticationError checks if error is an authentication error
func IsAuthenticationError(err error) bool {
	var de *DomainError
	return errors.As(err, &de) && de.Code == "AUTHENTICATION_ERROR"
}