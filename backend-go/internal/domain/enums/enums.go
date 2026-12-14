package enums

import "fmt"

// UserRole represents the role of a user
type UserRole string

const (
	UserRoleCustomer   UserRole = "CUSTOMER"
	UserRoleDelala     UserRole = "DELALA"
	UserRoleSuperAdmin UserRole = "SUPER_ADMIN"
)

func (r UserRole) String() string {
	return string(r)
}

func ParseUserRole(s string) (UserRole, error) {
	switch s {
	case "CUSTOMER":
		return UserRoleCustomer, nil
	case "DELALA":
		return UserRoleDelala, nil
	case "SUPER_ADMIN", "ADMIN":
		return UserRoleSuperAdmin, nil
	default:
		return "", fmt.Errorf("invalid user role: %s", s)
	}
}

// PropertyType represents the type of property
type PropertyType string

const (
	PropertyTypeHouse       PropertyType = "HOUSE"
	PropertyTypeApartment   PropertyType = "APARTMENT"
	PropertyTypeVilla       PropertyType = "VILLA"
	PropertyTypeCondominium PropertyType = "CONDOMINIUM"
	PropertyTypeLand        PropertyType = "LAND"
)

func (t PropertyType) String() string {
	return string(t)
}

func ParsePropertyType(s string) (PropertyType, error) {
	switch s {
	case "HOUSE":
		return PropertyTypeHouse, nil
	case "APARTMENT":
		return PropertyTypeApartment, nil
	case "VILLA":
		return PropertyTypeVilla, nil
	case "CONDOMINIUM":
		return PropertyTypeCondominium, nil
	case "LAND":
		return PropertyTypeLand, nil
	default:
		return "", fmt.Errorf("invalid property type: %s", s)
	}
}

// PropertyStatus represents the status of a property
type PropertyStatus string

const (
	PropertyStatusAvailable PropertyStatus = "AVAILABLE"
	PropertyStatusReserved  PropertyStatus = "RESERVED"
	PropertyStatusSold      PropertyStatus = "SOLD"
	PropertyStatusInactive  PropertyStatus = "INACTIVE"
)

func (s PropertyStatus) String() string {
	return string(s)
}

func ParsePropertyStatus(s string) (PropertyStatus, error) {
	switch s {
	case "AVAILABLE":
		return PropertyStatusAvailable, nil
	case "RESERVED":
		return PropertyStatusReserved, nil
	case "SOLD":
		return PropertyStatusSold, nil
	case "INACTIVE":
		return PropertyStatusInactive, nil
	default:
		return "", fmt.Errorf("invalid property status: %s", s)
	}
}

// MediaType represents the type of media
type MediaType string

const (
	MediaTypeImage MediaType = "IMAGE"
	MediaTypeVideo MediaType = "VIDEO"
)

func (m MediaType) String() string {
	return string(m)
}

func ParseMediaType(s string) (MediaType, error) {
	switch s {
	case "IMAGE":
		return MediaTypeImage, nil
	case "VIDEO":
		return MediaTypeVideo, nil
	default:
		return "", fmt.Errorf("invalid media type: %s", s)
	}
}

// InquiryStatus represents the status of an inquiry
type InquiryStatus string

const (
	InquiryStatusNew              InquiryStatus = "NEW"
	InquiryStatusContacted        InquiryStatus = "CONTACTED"
	InquiryStatusViewingScheduled InquiryStatus = "VIEWING_SCHEDULED"
	InquiryStatusNegotiating      InquiryStatus = "NEGOTIATING"
	InquiryStatusCompleted        InquiryStatus = "COMPLETED"
	InquiryStatusCancelled        InquiryStatus = "CANCELLED"
)

func (s InquiryStatus) String() string {
	return string(s)
}

func ParseInquiryStatus(s string) (InquiryStatus, error) {
	switch s {
	case "NEW":
		return InquiryStatusNew, nil
	case "CONTACTED":
		return InquiryStatusContacted, nil
	case "VIEWING_SCHEDULED":
		return InquiryStatusViewingScheduled, nil
	case "NEGOTIATING":
		return InquiryStatusNegotiating, nil
	case "COMPLETED":
		return InquiryStatusCompleted, nil
	case "CANCELLED":
		return InquiryStatusCancelled, nil
	default:
		return "", fmt.Errorf("invalid inquiry status: %s", s)
	}
}

// ContactType represents the type of contact event
type ContactType string

const (
	ContactTypePhoneReveal   ContactType = "PHONE_REVEAL"
	ContactTypeWhatsAppClick ContactType = "WHATSAPP_CLICK"
	ContactTypePhoneClick    ContactType = "PHONE_CLICK"
)

func (c ContactType) String() string {
	return string(c)
}

func ParseContactType(s string) (ContactType, error) {
	switch s {
	case "PHONE_REVEAL":
		return ContactTypePhoneReveal, nil
	case "WHATSAPP_CLICK":
		return ContactTypeWhatsAppClick, nil
	case "PHONE_CLICK":
		return ContactTypePhoneClick, nil
	default:
		return "", fmt.Errorf("invalid contact type: %s", s)
	}
}

// PaymentStatus represents the payment status
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusPartial   PaymentStatus = "PARTIAL"
	PaymentStatusCompleted PaymentStatus = "COMPLETED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusRefunded  PaymentStatus = "REFUNDED"
)

func (p PaymentStatus) String() string {
	return string(p)
}

func ParsePaymentStatus(s string) (PaymentStatus, error) {
	switch s {
	case "PENDING":
		return PaymentStatusPending, nil
	case "PARTIAL":
		return PaymentStatusPartial, nil
	case "COMPLETED":
		return PaymentStatusCompleted, nil
	case "FAILED":
		return PaymentStatusFailed, nil
	case "REFUNDED":
		return PaymentStatusRefunded, nil
	default:
		return "", fmt.Errorf("invalid payment status: %s", s)
	}
}
