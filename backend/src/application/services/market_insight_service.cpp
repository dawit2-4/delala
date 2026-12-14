#include "market_insight_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>
#include <algorithm>

namespace delala::application::services {

MarketInsightService::MarketInsightService(std::shared_ptr<IMarketObservationRepository> marketObservationRepository,
                                           std::shared_ptr<IPropertyRepository> propertyRepository,
                                           std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : marketObservationRepository_(marketObservationRepository), propertyRepository_(propertyRepository), auditLogRepository_(auditLogRepository) {}

void MarketInsightService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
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

MarketInsightResponse MarketInsightService::getMarketInsights(const std::string& city,
                                                               const std::optional<std::string>& neighborhood,
                                                               const std::optional<domain::PropertyType>& propertyType) {
    std::vector<domain::MarketObservation> observations;

    if (neighborhood) {
        observations = marketObservationRepository_->findByNeighborhood(*neighborhood, city);
    } else {
        observations = marketObservationRepository_->findByCity(city);
    }

    if (propertyType) {
        std::vector<domain::MarketObservation> filtered;
        for (const auto& obs : observations) {
            if (obs.propertyType == *propertyType) {
                filtered.push_back(obs);
            }
        }
        observations = filtered;
    }

    // Get latest observation
    std::optional<domain::MarketObservation> latest;
    if (!observations.empty()) {
        latest = observations[0];
    }

    MarketInsightResponse response;
    response.city = city;
    response.neighborhood = neighborhood.value_or("");
    response.propertyType = propertyType ? domain::toString(*propertyType) : "";
    response.avgPricePerSqm = latest ? latest->avgPricePerSqm : 0;
    response.medianPrice = latest ? latest->medianPrice : 0;
    response.totalListings = 0; // Would need to query property repository
    response.sampleSize = latest ? latest->sampleSize : 0;

    // Get price trends (last 12 months)
    auto trends = marketObservationRepository_->findRecent(365, 12);
    for (const auto& trend : trends) {
        if ((neighborhood && trend.neighborhood != *neighborhood) ||
            (propertyType && trend.propertyType != *propertyType) ||
            trend.city != city) {
            continue;
        }
        response.priceTrends.push_back(PriceTrendPoint{
            .period = trend.periodStart,
            .avgPricePerSqm = trend.avgPricePerSqm,
            .medianPrice = trend.medianPrice,
            .sampleSize = trend.sampleSize
        });
    }

    return response;
}

NeighborhoodInsightResponse MarketInsightService::getNeighborhoodInsights(const std::string& city,
                                                                           const std::string& neighborhood,
                                                                           const std::optional<domain::PropertyType>& propertyType) {
    auto observations = marketObservationRepository_->findByNeighborhood(neighborhood, city);

    if (propertyType) {
        std::vector<domain::MarketObservation> filtered;
        for (const auto& obs : observations) {
            if (obs.propertyType == *propertyType) {
                filtered.push_back(obs);
            }
        }
        observations = filtered;
    }

    NeighborhoodInsightResponse response;
    response.city = city;
    response.neighborhood = neighborhood;
    response.avgPricePerSqm = 0;
    response.medianPrice = 0;
    response.totalListings = 0;
    response.propertyTypeBreakdown.clear();
    response.priceTrends.clear();

    if (!observations.empty()) {
        int64_t totalPricePerSqm = 0;
        int64_t totalMedianPrice = 0;
        int count = 0;
        for (const auto& obs : observations) {
            totalPricePerSqm += obs.avgPricePerSqm;
            totalMedianPrice += obs.medianPrice;
            count++;
        }
        response.avgPricePerSqm = count > 0 ? totalPricePerSqm / count : 0;
        response.medianPrice = count > 0 ? totalMedianPrice / count : 0;
    }

    return response;
}

PriceTrendResponse MarketInsightService::getPriceTrends(const std::string& city,
                                                         const std::optional<std::string>& neighborhood,
                                                         const std::optional<domain::PropertyType>& propertyType,
                                                         int months) {
    auto observations = marketObservationRepository_->findRecent(months * 30, 50);

    PriceTrendResponse response;
    response.city = city;
    response.neighborhood = neighborhood.value_or("");
    response.propertyType = propertyType ? domain::toString(*propertyType) : "";
    response.dataPoints.clear();

    for (const auto& obs : observations) {
        if (obs.city != city) continue;
        if (neighborhood && obs.neighborhood != *neighborhood) continue;
        if (propertyType && obs.propertyType != *propertyType) continue;

        response.dataPoints.push_back(PriceTrendPoint{
            .period = obs.periodStart,
            .avgPricePerSqm = obs.avgPricePerSqm,
            .medianPrice = obs.medianPrice,
            .sampleSize = obs.sampleSize
        });
    }

    return response;
}

MarketObservationResponse MarketInsightService::createMarketObservation(const CreateMarketObservationRequest& request,
                                                                         const std::string& ipAddress, const std::string& userAgent) {
    domain::MarketObservation observation;
    observation.id = domain::UUID(boost::uuids::random_generator()());
    observation.propertyId = request.propertyId.empty() ? std::nullopt : std::optional<domain::UUID>(domain::UUID(request.propertyId));
    observation.city = request.city;
    observation.neighborhood = request.neighborhood.value_or("");
    observation.propertyType = request.propertyType;
    observation.avgPricePerSqm = request.avgPricePerSqm.cents();
    observation.medianPrice = request.medianPrice.cents();
    observation.sampleSize = request.sampleSize;
    observation.periodStart = request.periodStart;
    observation.periodEnd = request.periodEnd;
    observation.createdAt = std::chrono::system_clock::now();

    auto saved = marketObservationRepository_->save(observation);

    logAudit(std::nullopt, "MARKET_OBSERVATION_CREATED", "MarketObservation", saved.id, ipAddress, userAgent);

    MarketObservationResponse response;
    response.id = saved.id.toString();
    response.propertyId = saved.propertyId ? saved.propertyId->toString() : "";
    response.city = saved.city;
    response.neighborhood = saved.neighborhood;
    response.propertyType = domain::toString(saved.propertyType);
    response.avgPricePerSqm = domain::Money(saved.avgPricePerSqm, "ETB");
    response.medianPrice = domain::Money(saved.medianPrice, "ETB");
    response.sampleSize = saved.sampleSize;
    response.periodStart = saved.periodStart;
    response.periodEnd = saved.periodEnd;
    response.createdAt = saved.createdAt;
    return response;
}

void MarketInsightService::updateMarketObservation(const domain::UUID& id, const UpdateMarketObservationRequest& request,
                                                    const std::string& ipAddress, const std::string& userAgent) {
    auto obsOpt = marketObservationRepository_->findById(id);
    if (!obsOpt) {
        throw domain::NotFoundException("Market observation not found");
    }

    auto observation = *obsOpt;

    if (request.city) observation.city = *request.city;
    if (request.neighborhood) observation.neighborhood = *request.neighborhood;
    if (request.propertyType) observation.propertyType = *request.propertyType;
    if (request.avgPricePerSqm) observation.avgPricePerSqm = request.avgPricePerSqm->cents();
    if (request.medianPrice) observation.medianPrice = request.medianPrice->cents();
    if (request.sampleSize) observation.sampleSize = *request.sampleSize;
    if (request.periodStart) observation.periodStart = *request.periodStart;
    if (request.periodEnd) observation.periodEnd = *request.periodEnd;

    marketObservationRepository_->update(observation);

    logAudit(std::nullopt, "MARKET_OBSERVATION_UPDATED", "MarketObservation", id, ipAddress, userAgent);
}

} // namespace delala::application::services