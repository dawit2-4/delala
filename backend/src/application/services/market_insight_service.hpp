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

class MarketInsightService : public IMarketInsightService {
private:
    std::shared_ptr<IMarketObservationRepository> marketObservationRepository_;
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

public:
    MarketInsightService(std::shared_ptr<IMarketObservationRepository> marketObservationRepository,
                         std::shared_ptr<IPropertyRepository> propertyRepository,
                         std::shared_ptr<IAuditLogRepository> auditLogRepository);

    MarketInsightResponse getMarketInsights(const std::string& city,
                                             const std::optional<std::string>& neighborhood,
                                             const std::optional<domain::PropertyType>& propertyType) override;
    NeighborhoodInsightResponse getNeighborhoodInsights(const std::string& city,
                                                         const std::string& neighborhood,
                                                         const std::optional<domain::PropertyType>& propertyType) override;
    PriceTrendResponse getPriceTrends(const std::string& city,
                                       const std::optional<std::string>& neighborhood,
                                       const std::optional<domain::PropertyType>& propertyType,
                                       int months) override;
    MarketObservationResponse createMarketObservation(const CreateMarketObservationRequest& request,
                                                       const std::string& ipAddress, const std::string& userAgent) override;
    void updateMarketObservation(const domain::UUID& id, const UpdateMarketObservationRequest& request,
                                  const std::string& ipAddress, const std::string& userAgent) override;
};

} // namespace delala::application::services