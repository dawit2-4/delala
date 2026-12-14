package email

import (
	"delala-backend/internal/application/ports"
)

// EmailService implements ports.EmailService
// This is a stub implementation - replace with actual email provider (SendGrid, AWS SES, etc.)
type EmailService struct{}

// NewEmailService creates a new email service
func NewEmailService() *EmailService {
	return &EmailService{}
}

// SendVerificationEmail sends a verification email
func (e *EmailService) SendVerificationEmail(email, code string) error {
	// TODO: Implement actual email sending
	// For now, just log the code
	return nil
}

// SendPasswordResetEmail sends a password reset email
func (e *EmailService) SendPasswordResetEmail(email, resetLink string) error {
	// TODO: Implement actual email sending
	return nil
}

// Compile-time check that EmailService implements ports.EmailService
var _ ports.EmailService = (*EmailService)(nil)