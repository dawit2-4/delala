#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/market_insight_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class MarketInsightController : public drogon::HttpController<MarketInsightController> {
private:
    std::shared_ptr<application::services::MarketInsightService> marketInsightService_;

public:
    explicit MarketInsightController(std::shared_ptr<application::services::MarketInsightService> marketInsightService);

    METHOD_LIST_BEGIN
    // Public endpoints (no auth required)
    ADD_METHOD_TO(MarketInsightController::getMarketInsights, "/api/market-insights", drogon::Get);
    ADD_METHOD_TO(MarketInsightController::getNeighborhoodInsights, "/api/market-insights/neighborhood", drogon::Get);
    ADD_METHOD_TO(MarketInsightController::getPriceTrends, "/api/market-insights/price-trends", drogon::Get);

    // Admin only endpoints (require SUPER_ADMIN role)
    ADD_METHOD_TO(MarketInsightController::createMarketObservation, "/api/market-insights/observations", drogon::Post, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(MarketInsightController::updateMarketObservation, "/api/market-insights/observations/{id}", drogon::Put, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    METHOD_LIST_END

    void getMarketInsights(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getNeighborhoodInsights(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getPriceTrends(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void createMarketObservation(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void updateMarketObservation(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
};

} // namespace delala::presentation::controllers