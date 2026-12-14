#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../dtos.hpp"
#include "../service_interfaces.hpp"
#include "../../domain/entities.hpp"
#include "../../domain/value_objects.hpp"
#include "../../domain/enums.hpp"

namespace delala::application::services {

class FavoriteService : public IFavoriteService {
private:
    std::shared_ptr<IFavoriteRepository> favoriteRepository_;
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

public:
    FavoriteService(std::shared_ptr<IFavoriteRepository> favoriteRepository,
                    std::shared_ptr<IPropertyRepository> propertyRepository,
                    std::shared_ptr<IAuditLogRepository> auditLogRepository);

    FavoriteResponse addFavorite(const domain::UUID& userId, const AddFavoriteRequest& request,
                                  const std::string& ipAddress, const std::string& userAgent) override;
    void removeFavorite(const domain::UUID& userId, const domain::UUID& propertyId,
                         const std::string& ipAddress, const std::string& userAgent) override;
    PaginatedResponse<FavoriteResponse> getUserFavorites(const domain::UUID& userId, int page, int limit) override;
    bool isFavorite(const domain::UUID& userId, const domain::UUID& propertyId) override;
    int64_t getFavoriteCount(const domain::UUID& userId) override;
};

} // namespace delala::application::services