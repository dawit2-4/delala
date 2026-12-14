#include "health_controller.hpp"
#include <drogon/HttpResponse.h>
#include <json/json.h>

namespace delala::presentation::controllers {

void HealthController::health(const drogon::HttpRequestPtr& req,
                              std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    Json::Value response;
    response["status"] = "healthy";
    response["service"] = "delala-backend";
    response["version"] = "1.0.0";
    response["timestamp"] = std::time(nullptr);

    auto resp = drogon::HttpResponse::newHttpJsonResponse(response);
    resp->setStatusCode(drogon::k200OK);
    callback(resp);
}

} // namespace delala::presentation::controllers