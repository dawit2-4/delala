package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/infrastructure/config"
)

func TestEmail_UnconfiguredProductionFails(t *testing.T) {
	service := NewEmailService(config.SMTPConfig{}, false)
	err := service.SendVerificationEmail("user@example.com", "123456")
	require.ErrorIs(t, err, ErrNotConfigured)
}

func TestEmail_UnconfiguredDevelopmentLogsCode(t *testing.T) {
	service := NewEmailService(config.SMTPConfig{}, true)
	assert.NoError(t, service.SendVerificationEmail("user@example.com", "123456"))
	assert.NoError(t, service.SendEmail("user@example.com", "Subject", "Body"))
}

func TestEmail_HeaderInjectionRejected(t *testing.T) {
	service := NewEmailService(config.SMTPConfig{Host: "localhost", Port: 25, From: "a@example.com"}, false)
	err := service.SendEmail("user@example.com\r\nBcc: evil@example.com", "Subject", "Body")
	require.Error(t, err)
}
