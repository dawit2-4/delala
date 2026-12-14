#pragma once

#include <string>
#include <vector>
#include <optional>
#include <chrono>
#include <cstdint>
#include "../domain/value_objects.hpp"
#include "../domain/enums.hpp"

namespace delala::application {

// Authentication DTOs
struct RegisterRequest {
    std::string fullName;
    std::string phoneNumber;
    std::optional<std::string> email;
    std::string password;
};

struct LoginRequest {
    std::string phoneNumber;
    std::string password;
};

struct AuthResponse {
    std::string accessToken;
    std::string refreshToken;
    struct UserInfo {
        std::string id;
        std::string fullName;
        std::string phoneNumber;
        std::optional<std::string> email;
        std::string role;
        std::string createdAt;
    } user;
};

struct MeResponse {
    std::string id;
    std::string fullName;
    std::string phoneNumber;
    std::optional<std::string> email;
    std::string role;
    std::string createdAt;
    bool isActive;
};

// Property DTOs
struct PropertyMediaDTO {
    std::string id;
    std::string type; // IMAGE, VIDEO
    std::string url;
    std::optional<std::string> thumbnailUrl;
    int displayOrder;
    std::string createdAt;
};

struct PropertyDTO {
    std::string id;
    std::string brokerId;
    std::string title;
    std::string description;
    std::string propertyType;
    int64_t priceEtb; // in cents
    std::string currency;
    std::string location;
    std::string neighborhood;
    std::string city;
    int areaSqm;
    int bedrooms;
    int bathrooms;
    int parkingSpaces;
    std::string status;
    bool isFeatured;
    std::vector<PropertyMediaDTO> media;
    std::vector<std::string> features;
    int views;
    std::string listedAt;
    std::string createdAt;
    std::string updatedAt;
    bool isDemo;
};

struct PaginatedPropertiesDTO {
    std::vector<PropertyDTO> items;
    int64_t total;
    int page;
    int pageSize;
};

struct CreatePropertyRequest {
    std::string title;
    std::string description;
    std::string propertyType;
    int64_t priceEtb;
    std::string currency;
    std::string location;
    std::string neighborhood;
    std::string city;
    int areaSqm;
    int bedrooms;
    int bathrooms;
    int parkingSpaces;
    std::string status;
    bool isFeatured;
    std::vector<std::string> features;
};

struct UpdatePropertyRequest {
    std::optional<std::string> title;
    std::optional<std::string> description;
    std::optional<std::string> propertyType;
    std::optional<int64_t> priceEtb;
    std::optional<std::string> currency;
    std::optional<std::string> location;
    std::optional<std::string> neighborhood;
    std::optional<std::string> city;
    std::optional<int> areaSqm;
    std::optional<int> bedrooms;
    std::optional<int> bathrooms;
    std::optional<int> parkingSpaces;
    std::optional<std::string> status;
    std::optional<bool> isFeatured;
    std::optional<std::vector<std::string>> features;
};

struct PropertyFilters {
    std::optional<std::string> q;
    std::optional<std::string> propertyType;
    std::optional<int64_t> minPrice;
    std::optional<int64_t> maxPrice;
    std::optional<int> bedrooms;
    std::optional<int> bathrooms;
    std::optional<std::string> neighborhood;
    std::optional<std::string> sort; // newest, price_asc, price_desc
    std::optional<std::string> status;
    std::optional<bool> featured;
    int page = 1;
    int pageSize = 6;
};

// Media DTOs
struct UploadMediaRequest {
    std::string propertyId;
    std::string mediaType; // IMAGE, VIDEO
    std::string mediaUrl;
    std::optional<std::string> thumbnailUrl;
    int displayOrder;
};

struct MediaResponse {
    std::string id;
    std::string propertyId;
    std::string mediaType;
    std::string mediaUrl;
    std::optional<std::string> thumbnailUrl;
    int displayOrder;
    std::string createdAt;
};

// Favorite DTOs
struct FavoriteDTO {
    std::string id;
    std::string userId;
    std::string propertyId;
    std::string createdAt;
};

// Inquiry DTOs
struct InquiryDTO {
    std::string id;
    std::string propertyId;
    std::string propertyTitle;
    std::string customerId;
    std::string customerName;
    std::string customerPhone;
    std::string message;
    std::string status;
    std::string createdAt;
    std::string updatedAt;
    bool isDemo;
};

struct CreateInquiryRequest {
    std::string propertyId;
    std::string message;
};

struct UpdateInquiryStatusRequest {
    std::string status;
};

// Contact DTOs
struct BrokerContactDTO {
    std::string fullName;
    std::string phone;
    std::string whatsapp;
};

struct ContactEventRequest {
    std::string type; // PHONE_REVEAL, WHATSAPP_CLICK, PHONE_CLICK
    std::optional<std::string> propertyId;
};

// Analytics DTOs
struct OverviewAnalyticsDTO {
    int64_t totalUsers;
    int64_t totalDelalas;
    int64_t totalProperties;
    int64_t availableProperties;
    int64_t soldProperties;
    int64_t totalViews;
    int64_t totalInquiries;
    int64_t phoneReveals;
    int64_t whatsappClicks;
    std::vector<std::pair<std::string, int64_t>> registrationsByDay;
    std::vector<std::pair<std::string, int64_t>> viewsByDay;
    std::vector<std::pair<std::string, int64_t>> inquiriesByDay;
    std::vector<std::pair<std::string, int64_t>> popularityByLocation;
    std::vector<std::tuple<std::string, std::string, int64_t>> topProperties; // id, title, views
    std::vector<std::tuple<std::string, std::string, std::string>> recentUsers; // name, phone, createdAt
};

struct DelalaAnalyticsDTO {
    int64_t totalProperties;
    int64_t availableProperties;
    int64_t soldProperties;
    int64_t totalViews;
    int64_t totalInquiries;
    int64_t phoneReveals;
    int64_t whatsappClicks;
    std::vector<std::pair<std::string, int64_t>> viewsByDay;
    std::vector<std::pair<std::string, int64_t>> inquiriesByDay;
    std::vector<std::tuple<std::string, std::string, int64_t>> topProperties;
};

struct PropertyAnalyticsDTO {
    std::string propertyId;
    std::string title;
    int64_t views;
    int64_t inquiries;
    int64_t phoneReveals;
    int64_t whatsappClicks;
};

// Market Insights DTOs
struct MarketObservationDTO {
    std::string id;
    std::string neighborhood;
    std::optional<std::string> propertyType;
    std::optional<int64_t> priceEtb;
    std::optional<int> areaSqm;
    std::string observationDate;
    std::string sourceDescription;
    std::string createdAt;
    bool isDemo;
};

struct CreateMarketObservationRequest {
    std::string neighborhood;
    std::string title;
    std::string body;
};

struct NeighborhoodStatDTO {
    std::string neighborhood;
    int64_t listings;
    std::optional<int64_t> avgPrice;
    std::optional<int64_t> pricePerSqm;
    std::optional<int64_t> minPrice;
    std::optional<int64_t> maxPrice;
};

// Game DTOs
struct GameRoundDTO {
    std::string roundId;
    PropertyDTO property;
};

struct GuessRequest {
    std::string roundId;
    std::string propertyId;
    int64_t guessedEtb;
};

struct GameGuessDTO {
    std::string id;
    std::string propertyId;
    std::string propertyTitle;
    int64_t guessedEtb;
    int64_t actualEtb;
    int points;
    std::string createdAt;
};

struct LeaderboardEntryDTO {
    std::string name;
    int points;
    int guesses;
    bool isDemo;
};

// Error Response
struct ErrorResponse {
    bool success = false;
    std::string message;
    std::optional<std::string> errorCode;
};

struct SuccessResponse {
    bool success = true;
    std::string message;
};

} // namespace delala::application