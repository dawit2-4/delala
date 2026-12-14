package valueobjects

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// PhoneNumber represents a validated Ethiopian phone number
type PhoneNumber struct {
	value string
}

// Phone number regex for Ethiopian format: +2519XXXXXXXX, 09XXXXXXXX, 2519XXXXXXXX
var phoneRegex = regexp.MustCompile(`^(\+?251|0)9\d{8}$`)

var (
	ErrInvalidPhoneNumber = errors.New("invalid Ethiopian phone number format. Use +2519XXXXXXXX or 09XXXXXXXX")
)

// NewPhoneNumber creates a new PhoneNumber from a string
func NewPhoneNumber(phone string) (PhoneNumber, error) {
	normalized := normalizePhone(phone)
	if !phoneRegex.MatchString(normalized) {
		return PhoneNumber{}, ErrInvalidPhoneNumber
	}
	return PhoneNumber{value: normalized}, nil
}

// MustNewPhoneNumber creates a PhoneNumber and panics if invalid
func MustNewPhoneNumber(phone string) PhoneNumber {
	pn, err := NewPhoneNumber(phone)
	if err != nil {
		panic(err)
	}
	return pn
}

// normalizePhone normalizes phone number to +2519XXXXXXXX format
func normalizePhone(phone string) string {
	// Remove spaces and dashes
	normalized := strings.ReplaceAll(phone, " ", "")
	normalized = strings.ReplaceAll(normalized, "-", "")

	// Convert 09... to +2519...
	if strings.HasPrefix(normalized, "09") {
		normalized = "+251" + normalized[1:]
	} else if strings.HasPrefix(normalized, "2519") {
		normalized = "+" + normalized
	}
	// If already has +251, keep as is

	return normalized
}

// Value returns the phone number value
func (p PhoneNumber) Value() string {
	return p.value
}

// String returns the phone number as string
func (p PhoneNumber) String() string {
	return p.value
}

// Equals checks if two phone numbers are equal
func (p PhoneNumber) Equals(other PhoneNumber) bool {
	return p.value == other.value
}

// Email represents a validated email address
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

var (
	ErrInvalidEmail = errors.New("invalid email format")
)

// NewEmail creates a new Email from a string
func NewEmail(email string) (Email, error) {
	if !emailRegex.MatchString(email) {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: strings.ToLower(strings.TrimSpace(email))}, nil
}

// MustNewEmail creates an Email and panics if invalid
func MustNewEmail(email string) Email {
	e, err := NewEmail(email)
	if err != nil {
		panic(err)
	}
	return e
}

// Value returns the email value
func (e Email) Value() string {
	return e.value
}

// String returns the email as string
func (e Email) String() string {
	return e.value
}

// Equals checks if two emails are equal
func (e Email) Equals(other Email) bool {
	return e.value == other.value
}

// UUID represents a UUID value object
type UUID struct {
	value uuid.UUID
}

var (
	ErrInvalidUUID = errors.New("invalid UUID format")
)

// NewUUID creates a new UUID from a string
func NewUUID(s string) (UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UUID{}, ErrInvalidUUID
	}
	return UUID{value: id}, nil
}

// MustNewUUID creates a UUID and panics if invalid
func MustNewUUID(s string) UUID {
	id, err := NewUUID(s)
	if err != nil {
		panic(err)
	}
	return id
}

// Generate creates a new random UUID
func Generate() UUID {
	return UUID{value: uuid.New()}
}

// Nil creates a nil UUID
func Nil() UUID {
	return UUID{value: uuid.Nil}
}

// Value returns the underlying uuid.UUID
func (u UUID) Value() uuid.UUID {
	return u.value
}

// String returns the UUID as string
func (u UUID) String() string {
	return u.value.String()
}

// IsNil checks if the UUID is nil
func (u UUID) IsNil() bool {
	return u.value == uuid.Nil
}

// Equals checks if two UUIDs are equal
func (u UUID) Equals(other UUID) bool {
	return u.value == other.value
}

// Money represents monetary value in cents (ETB * 100)
type Money struct {
	cents int64
}

var (
	ErrNegativeMoney = errors.New("money cannot be negative")
)

// NewMoney creates a new Money from cents
func NewMoney(cents int64) Money {
	return Money{cents: cents}
}

// MoneyFromETB creates Money from ETB amount
func MoneyFromETB(etb float64) Money {
	return Money{cents: int64(etb*100 + 0.5)} // round to nearest cent
}

// MoneyFromCents creates Money from cents
func MoneyFromCents(cents int64) Money {
	return Money{cents: cents}
}

// Cents returns the value in cents
func (m Money) Cents() int64 {
	return m.cents
}

// ETB returns the value in ETB
func (m Money) ETB() float64 {
	return float64(m.cents) / 100.0
}

// ETBWhole returns the value in whole ETB, rounded. This is the wire format
// for every *Etb field in the API; cents never leave the backend.
func (m Money) ETBWhole() int64 {
	if m.cents >= 0 {
		return (m.cents + 50) / 100
	}
	return (m.cents - 50) / 100
}

// MoneyFromWholeETB creates Money from a whole-ETB amount (the API wire format).
func MoneyFromWholeETB(etb int64) Money {
	return Money{cents: etb * 100}
}

// String returns the money as formatted string
func (m Money) String() string {
	whole := m.cents / 100
	frac := m.cents % 100
	if frac < 0 {
		frac = -frac
	}
	return fmt.Sprintf("ETB %d.%02d", whole, frac)
}

// Add adds two Money values
func (m Money) Add(other Money) Money {
	return Money{cents: m.cents + other.cents}
}

// Sub subtracts two Money values
func (m Money) Sub(other Money) Money {
	return Money{cents: m.cents - other.cents}
}

// Mul multiplies Money by a factor
func (m Money) Mul(factor float64) Money {
	return Money{cents: int64(float64(m.cents)*factor + 0.5)}
}

// Div divides Money by a divisor
func (m Money) Div(divisor float64) Money {
	return Money{cents: int64(float64(m.cents)/divisor + 0.5)}
}

// Equals checks if two Money values are equal
func (m Money) Equals(other Money) bool {
	return m.cents == other.cents
}

// LessThan checks if this Money is less than other
func (m Money) LessThan(other Money) bool {
	return m.cents < other.cents
}

// LessThanOrEqual checks if this Money is less than or equal to other
func (m Money) LessThanOrEqual(other Money) bool {
	return m.cents <= other.cents
}

// GreaterThan checks if this Money is greater than other
func (m Money) GreaterThan(other Money) bool {
	return m.cents > other.cents
}

// GreaterThanOrEqual checks if this Money is greater than or equal to other
func (m Money) GreaterThanOrEqual(other Money) bool {
	return m.cents >= other.cents
}
