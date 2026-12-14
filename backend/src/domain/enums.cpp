#include "enums.hpp"
#include <stdexcept>
#include <algorithm>

namespace delala::domain {

std::string toString(UserRole role) {
    switch (role) {
        case UserRole::Customer: return "CUSTOMER";
        case UserRole::Delala: return "DELALA";
        case UserRole::SuperAdmin: return "SUPER_ADMIN";
    }
    return "UNKNOWN";
}

std::string toString(PropertyType type) {
    switch (type) {
        case PropertyType::House: return "HOUSE";
        case PropertyType::Apartment: return "APARTMENT";
        case PropertyType::Villa: return "VILLA";
        case PropertyType::Condominium: return "CONDOMINIUM";
        case PropertyType::Land: return "LAND";
    }
    return "UNKNOWN";
}

std::string toString(PropertyStatus status) {
    switch (status) {
        case PropertyStatus::Available: return "AVAILABLE";
        case PropertyStatus::Reserved: return "RESERVED";
        case PropertyStatus::Sold: return "SOLD";
        case PropertyStatus::Inactive: return "INACTIVE";
    }
    return "UNKNOWN";
}

std::string toString(MediaType type) {
    switch (type) {
        case MediaType::Image: return "IMAGE";
        case MediaType::Video: return "VIDEO";
    }
    return "UNKNOWN";
}

std::string toString(InquiryStatus status) {
    switch (status) {
        case InquiryStatus::New: return "NEW";
        case InquiryStatus::Contacted: return "CONTACTED";
        case InquiryStatus::ViewingScheduled: return "VIEWING_SCHEDULED";
        case InquiryStatus::Negotiating: return "NEGOTIATING";
        case InquiryStatus::Completed: return "COMPLETED";
        case InquiryStatus::Cancelled: return "CANCELLED";
    }
    return "UNKNOWN";
}

std::string toString(ContactType type) {
    switch (type) {
        case ContactType::PhoneReveal: return "PHONE_REVEAL";
        case ContactType::WhatsAppClick: return "WHATSAPP_CLICK";
        case ContactType::PhoneClick: return "PHONE_CLICK";
    }
    return "UNKNOWN";
}

std::string toString(PaymentStatus status) {
    switch (status) {
        case PaymentStatus::Pending: return "PENDING";
        case PaymentStatus::Partial: return "PARTIAL";
        case PaymentStatus::Completed: return "COMPLETED";
        case PaymentStatus::Failed: return "FAILED";
        case PaymentStatus::Refunded: return "REFUNDED";
    }
    return "UNKNOWN";
}

UserRole userRoleFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "CUSTOMER") return UserRole::Customer;
    if (upper == "DELALA") return UserRole::Delala;
    if (upper == "SUPER_ADMIN") return UserRole::SuperAdmin;
    throw std::invalid_argument("Invalid user role: " + std::string(str));
}

PropertyType propertyTypeFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "HOUSE") return PropertyType::House;
    if (upper == "APARTMENT") return PropertyType::Apartment;
    if (upper == "VILLA") return PropertyType::Villa;
    if (upper == "CONDOMINIUM") return PropertyType::Condominium;
    if (upper == "LAND") return PropertyType::Land;
    throw std::invalid_argument("Invalid property type: " + std::string(str));
}

PropertyStatus propertyStatusFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "AVAILABLE") return PropertyStatus::Available;
    if (upper == "RESERVED") return PropertyStatus::Reserved;
    if (upper == "SOLD") return PropertyStatus::Sold;
    if (upper == "INACTIVE") return PropertyStatus::Inactive;
    throw std::invalid_argument("Invalid property status: " + std::string(str));
}

MediaType mediaTypeFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "IMAGE") return MediaType::Image;
    if (upper == "VIDEO") return MediaType::Video;
    throw std::invalid_argument("Invalid media type: " + std::string(str));
}

InquiryStatus inquiryStatusFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "NEW") return InquiryStatus::New;
    if (upper == "CONTACTED") return InquiryStatus::Contacted;
    if (upper == "VIEWING_SCHEDULED") return InquiryStatus::ViewingScheduled;
    if (upper == "NEGOTIATING") return InquiryStatus::Negotiating;
    if (upper == "COMPLETED") return InquiryStatus::Completed;
    if (upper == "CANCELLED") return InquiryStatus::Cancelled;
    throw std::invalid_argument("Invalid inquiry status: " + std::string(str));
}

ContactType contactTypeFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "PHONE_REVEAL") return ContactType::PhoneReveal;
    if (upper == "WHATSAPP_CLICK") return ContactType::WhatsAppClick;
    if (upper == "PHONE_CLICK") return ContactType::PhoneClick;
    throw std::invalid_argument("Invalid contact type: " + std::string(str));
}

PaymentStatus paymentStatusFromString(std::string_view str) {
    std::string upper(str);
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    if (upper == "PENDING") return PaymentStatus::Pending;
    if (upper == "PARTIAL") return PaymentStatus::Partial;
    if (upper == "COMPLETED") return PaymentStatus::Completed;
    if (upper == "FAILED") return PaymentStatus::Failed;
    if (upper == "REFUNDED") return PaymentStatus::Refunded;
    throw std::invalid_argument("Invalid payment status: " + std::string(str));
}

} // namespace delala::domain