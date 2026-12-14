#pragma once

#include <string>
#include <string_view>

namespace delala::domain {

enum class UserRole {
    Customer,
    Delala,
    SuperAdmin
};

enum class PropertyType {
    House,
    Apartment,
    Villa,
    Condominium,
    Land
};

enum class PropertyStatus {
    Available,
    Reserved,
    Sold,
    Inactive
};

enum class MediaType {
    Image,
    Video
};

enum class InquiryStatus {
    New,
    Contacted,
    ViewingScheduled,
    Negotiating,
    Completed,
    Cancelled
};

enum class ContactType {
    PhoneReveal,
    WhatsAppClick,
    PhoneClick
};

enum class PaymentStatus {
    Pending,
    Partial,
    Completed,
    Failed,
    Refunded
};

// String conversion functions
std::string toString(UserRole role);
std::string toString(PropertyType type);
std::string toString(PropertyStatus status);
std::string toString(MediaType type);
std::string toString(InquiryStatus status);
std::string toString(ContactType type);
std::string toString(PaymentStatus status);

UserRole userRoleFromString(std::string_view str);
PropertyType propertyTypeFromString(std::string_view str);
PropertyStatus propertyStatusFromString(std::string_view str);
MediaType mediaTypeFromString(std::string_view str);
InquiryStatus inquiryStatusFromString(std::string_view str);
ContactType contactTypeFromString(std::string_view str);
PaymentStatus paymentStatusFromString(std::string_view str);

} // namespace delala::domain