#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/analytics_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class AnalyticsController : public drogon::HttpController<AnalyticsController> {
private:
    std::shared_ptr<application::services::AnalyticsService> analyticsService_;

public:
    explicit AnalyticsController(std::shared_ptr<application::services::AnalyticsService> analyticsService);

    METHOD_LIST_BEGIN
    // Protected endpoints (require auth)
    ADD_METHOD_TO(AnalyticsController::getBrokerAnalytics, "/api/analytics/broker/me", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(AnalyticsController::getPropertyAnalytics, "/api/analytics/properties/{propertyId}", drogon::Get, "delala::presentation::filters::AuthFilter");

    // Admin only endpoints
    ADD_METHOD_TO(AnalyticsController::getPlatformAnalytics, "/api/analytics/platform", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AnalyticsController::getTopProperties, "/api/analytics/top-properties", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    METHOD_LIST_END

    void getBrokerAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getPropertyAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId);
    void getPlatformAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getTopProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
};

} // namespace delala::presentation::controllers