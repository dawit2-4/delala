#pragma once

#include <string>
#include <vector>
#include <optional>
#include <chrono>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include "enums.hpp"

namespace delala::domain {

using UUID = boost::uuids::uuid;
using DateTime = std::chrono::system_clock::time_point;
using Money = long long; // Stored in cents (ETB * 100)

struct User {
    UUID id;
    std::string fullName;
    std::string phoneNumber;
    std::optional<std::string> email;
    std::string passwordHash;
    UserRole role;
    bool isActive;
    DateTime createdAt;
    DateTime updatedAt;

    User() = default;
    User(UUID id, std::string fullName, std::string phoneNumber,
         std::optional<std::string> email, std::string passwordHash,
         UserRole role, bool isActive, DateTime createdAt, DateTime updatedAt)
        : id(id), fullName(std::move(fullName)), phoneNumber(std::move(phoneNumber)),
          email(std::move(email)), passwordHash(std::move(passwordHash)),
          role(role), isActive(isActive), createdAt(createdAt), updatedAt(updatedAt) {}
};

struct Property {
    UUID id;
    UUID brokerId;
    std::string title;
    std::string description;
    PropertyType propertyType;
    Money priceEtb; // in cents
    std::string currency;
    std::string location;
    std::string neighborhood;
    std::string city;
    int areaSqm;
    int bedrooms;
    int bathrooms;
    int parkingSpaces;
    PropertyStatus status;
    bool isFeatured;
    DateTime createdAt;
    DateTime updatedAt;

    Property() = default;
    Property(UUID id, UUID brokerId, std::string title, std::string description,
             PropertyType propertyType, Money priceEtb, std::string currency,
             std::string location, std::string neighborhood, std::string city,
             int areaSqm, int bedrooms, int bathrooms, int parkingSpaces,
             PropertyStatus status, bool isFeatured, DateTime createdAt, DateTime updatedAt)
        : id(id), brokerId(brokerId), title(std::move(title)), description(std::move(description)),
          propertyType(propertyType), priceEtb(priceEtb), currency(std::move(currency)),
          location(std::move(location)), neighborhood(std::move(neighborhood)),
          city(std::move(city)), areaSqm(areaSqm), bedrooms(bedrooms),
          bathrooms(bathrooms), parkingSpaces(parkingSpaces), status(status),
          isFeatured(isFeatured), createdAt(createdAt), updatedAt(updatedAt) {}
};

struct PropertyMedia {
    UUID id;
    UUID propertyId;
    MediaType mediaType;
    std::string mediaUrl;
    std::optional<std::string> thumbnailUrl;
    int displayOrder;
    DateTime createdAt;

    PropertyMedia() = default;
    PropertyMedia(UUID id, UUID propertyId, MediaType mediaType,
                  std::string mediaUrl, std::optional<std::string> thumbnailUrl,
                  int displayOrder, DateTime createdAt)
        : id(id), propertyId(propertyId), mediaType(mediaType),
          mediaUrl(std::move(mediaUrl)), thumbnailUrl(std::move(thumbnailUrl)),
          displayOrder(displayOrder), createdAt(createdAt) {}
};

struct Favorite {
    UUID id;
    UUID userId;
    UUID propertyId;
    DateTime createdAt;

    Favorite() = default;
    Favorite(UUID id, UUID userId, UUID propertyId, DateTime createdAt)
        : id(id), userId(userId), propertyId(propertyId), createdAt(createdAt) {}
};

struct Inquiry {
    UUID id;
    UUID userId;
    UUID propertyId;
    std::string message;
    InquiryStatus status;
    DateTime createdAt;
    DateTime updatedAt;

    Inquiry() = default;
    Inquiry(UUID id, UUID userId, UUID propertyId, std::string message,
            InquiryStatus status, DateTime createdAt, DateTime updatedAt)
        : id(id), userId(userId), propertyId(propertyId), message(std::move(message)),
          status(status), createdAt(createdAt), updatedAt(updatedAt) {}
};

struct PropertyView {
    UUID id;
    UUID propertyId;
    std::optional<UUID> userId;
    std::optional<std::string> sessionIdentifier;
    DateTime createdAt;

    PropertyView() = default;
    PropertyView(UUID id, UUID propertyId, std::optional<UUID> userId,
                 std::optional<std::string> sessionIdentifier, DateTime createdAt)
        : id(id), propertyId(propertyId), userId(userId),
          sessionIdentifier(std::move(sessionIdentifier)), createdAt(createdAt) {}
};

struct ContactEvent {
    UUID id;
    UUID userId;
    std::optional<UUID> propertyId;
    ContactType contactType;
    DateTime createdAt;

    ContactEvent() = default;
    ContactEvent(UUID id, UUID userId, std::optional<UUID> propertyId,
                 ContactType contactType, DateTime createdAt)
        : id(id), userId(userId), propertyId(propertyId),
          contactType(contactType), createdAt(createdAt) {}
};

struct MarketObservation {
    UUID id;
    std::string neighborhood;
    std::optional<PropertyType> propertyType;
    std::optional<Money> priceEtb;
    std::optional<int> areaSqm;
    std::chrono::sys_days observationDate;
    std::string sourceDescription;
    DateTime createdAt;

    MarketObservation() = default;
    MarketObservation(UUID id, std::string neighborhood,
                      std::optional<PropertyType> propertyType,
                      std::optional<Money> priceEtb, std::optional<int> areaSqm,
                      std::chrono::sys_days observationDate,
                      std::string sourceDescription, DateTime createdAt)
        : id(id), neighborhood(std::move(neighborhood)), propertyType(propertyType),
          priceEtb(priceEtb), areaSqm(areaSqm), observationDate(observationDate),
          sourceDescription(std::move(sourceDescription)), createdAt(createdAt) {}
};

struct Transaction {
    UUID id;
    UUID propertyId;
    std::optional<UUID> buyerId;
    std::string sellerName;
    Money finalSalePriceEtb;
    double buyerCommissionRate; // e.g., 0.02 for 2%
    double sellerCommissionRate;
    Money buyerCommissionAmountEtb;
    Money sellerCommissionAmountEtb;
    std::chrono::sys_days transactionDate;
    PaymentStatus paymentStatus;
    DateTime createdAt;

    Transaction() = default;
    Transaction(UUID id, UUID propertyId, std::optional<UUID> buyerId,
                std::string sellerName, Money finalSalePriceEtb,
                double buyerCommissionRate, double sellerCommissionRate,
                Money buyerCommissionAmountEtb, Money sellerCommissionAmountEtb,
                std::chrono::sys_days transactionDate, PaymentStatus paymentStatus,
                DateTime createdAt)
        : id(id), propertyId(propertyId), buyerId(buyerId),
          sellerName(std::move(sellerName)), finalSalePriceEtb(finalSalePriceEtb),
          buyerCommissionRate(buyerCommissionRate), sellerCommissionRate(sellerCommissionRate),
          buyerCommissionAmountEtb(buyerCommissionAmountEtb),
          sellerCommissionAmountEtb(sellerCommissionAmountEtb),
          transactionDate(transactionDate), paymentStatus(paymentStatus),
          createdAt(createdAt) {}
};

struct AuditLog {
    UUID id;
    std::optional<UUID> userId;
    std::string action;
    std::string entityType;
    std::optional<UUID> entityId;
    std::string oldValues;
    std::string newValues;
    std::string ipAddress;
    std::string userAgent;
    DateTime createdAt;

    AuditLog() = default;
    AuditLog(UUID id, std::optional<UUID> userId, std::string action,
             std::string entityType, std::optional<UUID> entityId,
             std::string oldValues, std::string newValues,
             std::string ipAddress, std::string userAgent, DateTime createdAt)
        : id(id), userId(userId), action(std::move(action)),
          entityType(std::move(entityType)), entityId(entityId),
          oldValues(std::move(oldValues)), newValues(std::move(newValues)),
          ipAddress(std::move(ipAddress)), userAgent(std::move(userAgent)),
          createdAt(createdAt) {}
};

struct DelalaContact {
    std::string fullName;
    std::string phone;
    std::string whatsapp;
};

} // namespace delala::domain