#include "analytics_service.hpp"
#include <chrono>
#include <map>
#include <algorithm>

namespace delala::application::services {

AnalyticsService::AnalyticsService(std::shared_ptr<IPropertyRepository> propertyRepository,
                                   std::shared_ptr<IPropertyViewRepository> propertyViewRepository,
                                   std::shared_ptr<IInquiryRepository> inquiryRepository,
                                   std::shared_ptr<IContactEventRepository> contactEventRepository,
                                   std::shared_ptr<ITransactionRepository> transactionRepository,
                                   std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : propertyRepository_(propertyRepository), propertyViewRepository_(propertyViewRepository),
      inquiryRepository_(inquiryRepository), contactEventRepository_(contactEventRepository),
      transactionRepository_(transactionRepository), auditLogRepository_(auditLogRepository) {}

BrokerAnalyticsResponse AnalyticsService::getBrokerAnalytics(const domain::UUID& brokerId,
                                                              const std::chrono::system_clock::time_point& start,
                                                              const std::chrono::system_clock::time_point& end) {
    // Get broker's properties
    application::PropertyFilters filters;
    filters.status = domain::PropertyStatus::AVAILABLE;
    auto properties = propertyRepository_->findByBrokerId(brokerId, filters, 1000, 0);

    BrokerAnalyticsResponse response;
    response.brokerId = brokerId.toString();
    response.totalProperties = properties.size();
    response.activeProperties = 0;
    response.totalViews = 0;
    response.totalInquiries = 0;
    response.totalContacts = 0;
    response.totalFavorites = 0;
    response.viewsByProperty.clear();
    response.inquiriesByProperty.clear();
    response.contactsByProperty.clear();

    for (const auto& property : properties) {
        if (property.status == domain::PropertyStatus::AVAILABLE) {
            response.activeProperties++;
        }

        // Get views for this property in date range
        auto views = propertyViewRepository_->findByPropertyAndDateRange(property.id, start, end);
        int64_t viewCount = views.size();
        response.totalViews += viewCount;
        response.viewsByProperty[property.id.toString()] = viewCount;

        // Get inquiries for this property
        int64_t inquiryCount = inquiryRepository_->countByPropertyId(property.id);
        response.totalInquiries += inquiryCount;
        response.inquiriesByProperty[property.id.toString()] = inquiryCount;

        // Get contacts for this property
        int64_t contactCount = contactEventRepository_->countByPropertyId(property.id);
        response.totalContacts += contactCount;
        response.contactsByProperty[property.id.toString()] = contactCount;
    }

    response.periodStart = start;
    response.periodEnd = end;
    return response;
}

PropertyAnalyticsResponse AnalyticsService::getPropertyAnalytics(const domain::UUID& propertyId,
                                                                  const std::chrono::system_clock::time_point& start,
                                                                  const std::chrono::system_clock::time_point& end) {
    auto propOpt = propertyRepository_->findById(propertyId);
    if (!propOpt) {
        throw domain::NotFoundException("Property not found");
    }

    auto& property = *propOpt;

    auto views = propertyViewRepository_->findByPropertyAndDateRange(propertyId, start, end);
    int64_t totalViews = views.size();
    int64_t uniqueViewers = propertyViewRepository_->countUniqueViewersByPropertyId(propertyId);

    int64_t totalInquiries = inquiryRepository_->countByPropertyId(propertyId);
    int64_t totalContacts = contactEventRepository_->countByPropertyId(propertyId);

    // Get contact events by type
    std::map<std::string, int> contactsByType;
    for (const auto& type : {domain::ContactType::VIEW_PHONE, domain::ContactType::VIEW_EMAIL,
                             domain::ContactType::INQUIRY, domain::ContactType::SCHEDULE_VIEWING}) {
        auto typeEvents = contactEventRepository_->findByPropertyAndType(propertyId, type);
        contactsByType[domain::toString(type)] = typeEvents.size();
    }

    // Views over time (daily buckets)
    std::map<std::string, int> viewsOverTime;
    for (const auto& view : views) {
        auto timeT = std::chrono::system_clock::to_time_t(view.viewedAt);
        std::tm tm = *std::localtime(&timeT);
        char buffer[11];
        std::strftime(buffer, sizeof(buffer), "%Y-%m-%d", &tm);
        viewsOverTime[buffer]++;
    }

    PropertyAnalyticsResponse response;
    response.propertyId = propertyId.toString();
    response.title = property.title;
    response.totalViews = totalViews;
    response.uniqueViewers = uniqueViewers;
    response.totalInquiries = totalInquiries;
    response.totalContacts = totalContacts;
    response.contactsByType = contactsByType;
    response.viewsOverTime = viewsOverTime;
    response.periodStart = start;
    response.periodEnd = end;
    return response;
}

PlatformAnalyticsResponse AnalyticsService::getPlatformAnalytics(const std::chrono::system_clock::time_point& start,
                                                                  const std::chrono::system_clock::time_point& end) {
    // This would need more complex queries, simplified for now
    PlatformAnalyticsResponse response;
    response.totalUsers = 0; // Would query user repository
    response.totalProperties = 0; // Would query property repository
    response.totalBrokers = 0;
    response.totalViews = 0;
    response.totalInquiries = 0;
    response.totalTransactions = 0;
    response.totalVolume = 0;
    response.usersByRole.clear();
    response.propertiesByType.clear();
    response.propertiesByCity.clear();
    response.propertiesByStatus.clear();
    response.viewsOverTime.clear();
    response.inquiriesOverTime.clear();
    response.transactionsOverTime.clear();
    response.periodStart = start;
    response.periodEnd = end;
    return response;
}

std::vector<TopPropertyResponse> AnalyticsService::getTopProperties(int limit, const std::string& metric) {
    std::vector<TopPropertyResponse> response;
    // Simplified - would need complex query to rank properties by metric
    return response;
}

} // namespace delala::application::services