#include "role_middleware.hpp"
#include <drogon/HttpResponse.h>
#include <json/json.h>

namespace delala::presentation::middleware {

RoleMiddleware::RoleMiddleware(const std::vector<std::string>& allowedRoles)
    : allowedRoles_(allowedRoles) {}

void RoleMiddleware::doFilter(const drogon::HttpRequestPtr& req,
                              drogon::FilterCallback&& fcb,
                              drogon::FilterChainCallback&& fccb) {
    // Get user from request attributes (set by AuthMiddleware)
    auto userOpt = req->getOptionalAttribute<delala::domain::User>("current_user");
    if (!userOpt) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Authentication required"}
        });
        resp->setStatusCode(drogon::k401Unauthorized);
        fcb(resp);
        return;
    }

    auto user = *userOpt;
    std::string userRole = delala::domain::toString(user.role);

    // Check if user role is allowed
    bool allowed = false;
    for (const auto& role : allowedRoles_) {
        if (role == userRole) {
            allowed = true;
            break;
        }
    }

    if (!allowed) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Insufficient permissions"}
        });
        resp->setStatusCode(drogon::k403Forbidden);
        fcb(resp);
        return;
    }

    // Continue to next filter/controller
    fccb();
}

} // namespace delala::presentation::middleware