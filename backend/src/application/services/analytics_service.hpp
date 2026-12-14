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

class AnalyticsService : public IAnalyticsService {
private:
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IPropertyViewRepository> propertyViewRepository_;
    std::shared_ptr<IInquiryRepository> inquiryRepository_;
    std::shared_ptr<IContactEventRepository> contactEventRepository_;
    std::shared_ptr<ITransactionRepository> transactionRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

public:
    AnalyticsService(std::shared_ptr<IPropertyRepository> propertyRepository,
                     std::shared_ptr<IPropertyViewRepository> propertyViewRepository,
                     std::shared_ptr<IInquiryRepository> inquiryRepository,
                     std::shared_ptr<IContactEventRepository> contactEventRepository,
                     std::shared_ptr<ITransactionRepository> transactionRepository,
                     std::shared_ptr<IAuditLogRepository> auditLogRepository);

    BrokerAnalyticsResponse getBrokerAnalytics(const domain::UUID& brokerId,
                                                const std::chrono::system_clock::time_point& start,
                                                const std::chrono::system_clock::time_point& end) override;
    PropertyAnalyticsResponse getPropertyAnalytics(const domain::UUID& propertyId,
                                                    const std::chrono::system_clock::time_point& start,
                                                    const std::chrono::system_clock::time_point& end) override;
    PlatformAnalyticsResponse getPlatformAnalytics(const std::chrono::system_clock::time_point& start,
                                                    const std::chrono::system_clock::time_point& end) override;
    std::vector<TopPropertyResponse> getTopProperties(int limit, const std::string& metric) override;
};

} // namespace delala::application::services