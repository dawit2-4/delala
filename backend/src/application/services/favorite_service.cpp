#include "favorite_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>

namespace delala::application::services {

FavoriteService::FavoriteService(std::shared_ptr<IFavoriteRepository> favoriteRepository,
                                 std::shared_ptr<IPropertyRepository> propertyRepository,
                                 std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : favoriteRepository_(favoriteRepository), propertyRepository_(propertyRepository), auditLogRepository_(auditLogRepository) {}

void FavoriteService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                               const std::string& entityType, const std::optional<domain::UUID>& entityId,
                               const std::string& ipAddress, const std::string& userAgent) {
    domain::AuditLog log;
    log.id = domain::UUID(boost::uuids::random_generator()());
    log.userId = userId;
    log.action = action;
    log.entityType = entityType;
    log.entityId = entityId;
    log.ipAddress = ipAddress;
    log.userAgent = userAgent;
    log.createdAt = std::chrono::system_clock::now();
    auditLogRepository_->save(log);
}

FavoriteResponse FavoriteService::addFavorite(const domain::UUID& userId, const AddFavoriteRequest& request,
                                               const std::string& ipAddress, const std::string& userAgent) {
    auto propertyOpt = propertyRepository_->findById(request.propertyId);
    if (!propertyOpt) {
        throw domain::NotFoundException("Property not found");
    }

    if (favoriteRepository_->existsByUserAndProperty(userId, request.propertyId)) {
        throw domain::ValidationException("Property already in favorites");
    }

    domain::Favorite favorite;
    favorite.id = domain::UUID(boost::uuids::random_generator()());
    favorite.userId = userId;
    favorite.propertyId = request.propertyId;
    favorite.createdAt = std::chrono::system_clock::now();

    auto savedFavorite = favoriteRepository_->save(favorite);

    logAudit(userId, "FAVORITE_ADDED", "Favorite", savedFavorite.id, ipAddress, userAgent);

    FavoriteResponse response;
    response.id = savedFavorite.id.toString();
    response.userId = savedFavorite.userId.toString();
    response.propertyId = savedFavorite.propertyId.toString();
    response.createdAt = savedFavorite.createdAt;
    return response;
}

void FavoriteService::removeFavorite(const domain::UUID& userId, const domain::UUID& propertyId,
                                      const std::string& ipAddress, const std::string& userAgent) {
    if (!favoriteRepository_->existsByUserAndProperty(userId, propertyId)) {
        throw domain::NotFoundException("Favorite not found");
    }

    favoriteRepository_->deleteByUserAndProperty(userId, propertyId);

    logAudit(userId, "FAVORITE_REMOVED", "Favorite", propertyId, ipAddress, userAgent);
}

PaginatedResponse<FavoriteResponse> FavoriteService::getUserFavorites(const domain::UUID& userId, int page, int limit) {
    int offset = (page - 1) * limit;
    auto favorites = favoriteRepository_->findByUserId(userId, limit, offset);
    int64_t total = favoriteRepository_->countByUserId(userId);

    std::vector<FavoriteResponse> responses;
    for (const auto& favorite : favorites) {
        auto propOpt = propertyRepository_->findById(favorite.propertyId);
        if (!propOpt) continue; // Skip if property was deleted

        auto& property = *propOpt;
        FavoriteResponse resp;
        resp.id = favorite.id.toString();
        resp.userId = favorite.userId.toString();
        resp.propertyId = favorite.propertyId.toString();
        resp.createdAt = favorite.createdAt;
        // Include property summary
        resp.property = PropertySummaryResponse{
            .id = property.id.toString(),
            .title = property.title,
            .priceEtb = domain::Money(property.priceEtb, property.currency),
            .city = property.city,
            .neighborhood = property.neighborhood,
            .propertyType = domain::toString(property.propertyType),
            .status = domain::toString(property.status)
        };
        responses.push_back(resp);
    }

    PaginatedResponse<FavoriteResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

bool FavoriteService::isFavorite(const domain::UUID& userId, const domain::UUID& propertyId) {
    return favoriteRepository_->existsByUserAndProperty(userId, propertyId);
}

int64_t FavoriteService::getFavoriteCount(const domain::UUID& userId) {
    return favoriteRepository_->countByUserId(userId);
}

} // namespace delala::application::services