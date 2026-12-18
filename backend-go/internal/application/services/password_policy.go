package services

import (
	"strings"
	"unicode"

	"delala-backend/internal/domain/errors"
)

// Strong-password policy for NEW passwords (register, reset, change,
// admin-created brokers). Existing passwords keep working at login; the
// policy only applies when a password is set. Seeded demo/admin accounts
// are created directly and are not subject to it.
//
// Policy: at least 10 characters, at most 72 (bcrypt limit), and at
// least 3 of {lowercase, uppercase, digit, symbol}.
const (
	MinPasswordLength = 10
	MaxPasswordLength = 72
)

// ValidateStrongPassword returns a user-facing validation error naming
// exactly what is missing, or nil when the password satisfies the policy.
func ValidateStrongPassword(password string) error {
	var problems []string
	if len(password) < MinPasswordLength {
		problems = append(problems, "be at least 10 characters long")
	}
	if len(password) > MaxPasswordLength {
		problems = append(problems, "be at most 72 characters long")
	}
	var hasLower, hasUpper, hasDigit, hasSymbol bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	classes := 0
	for _, ok := range []bool{hasLower, hasUpper, hasDigit, hasSymbol} {
		if ok {
			classes++
		}
	}
	if classes < 3 {
		problems = append(problems,
			"include at least 3 of: lowercase letters, uppercase letters, numbers, symbols")
	}
	if len(problems) > 0 {
		return errors.NewValidationError("password must " + strings.Join(problems, " and "))
	}
	return nil
}
