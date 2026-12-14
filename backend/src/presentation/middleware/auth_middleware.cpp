#include "auth_middleware.hpp"
#include <drogon/HttpResponse.h>
#include <json/json.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::middleware {

AuthMiddleware::AuthMiddleware(std::shared_ptr<application::services::AuthService> authService)
    : authService_(authService) {}

void AuthMiddleware::doFilter(const drogon::HttpRequestPtr& req,
                              drogon::FilterCallback&& fcb,
                              drogon::FilterChainCallback&& fccb) {
    // Extract Authorization header
    auto authHeader = req->getHeader("Authorization");
    if (authHeader.empty() || authHeader.substr(0, 7) != "Bearer ") {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Authorization header missing or invalid"}
        });
        resp->setStatusCode(drogon::k401Unauthorized);
        fcb(resp);
        return;
    }

    std::string token = authHeader.substr(7);

    // Validate token
    auto userOpt = authService_->validateToken(token);
    if (!userOpt) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Invalid or expired token"}
        });
        resp->setStatusCode(drogon::k401Unauthorized);
        fcb(resp);
        return;
    }

    // Attach user to request attributes
    req->setAttribute("current_user", *userOpt);
    req->setAttribute("current_user_id", userOpt->id.toString());

    // Continue to next filter/controller
    fccb();
}

OptionalAuthMiddleware::OptionalAuthMiddleware(std::shared_ptr<application::services::AuthService> authService)
    : authService_(authService) {}

void OptionalAuthMiddleware::doFilter(const drogon::HttpRequestPtr& req,
                                      drogon::FilterCallback&& fcb,
                                      drogon::FilterChainCallback&& fccb) {
    // Extract Authorization header
    auto authHeader = req->getHeader("Authorization");
    if (!authHeader.empty() && authHeader.substr(0, 7) == "Bearer ") {
        std::string token = authHeader.substr(7);

        // Validate token
        auto userOpt = authService_->validateToken(token);
        if (userOpt) {
            // Attach user to request attributes
            req->setAttribute("current_user", *userOpt);
            req->setAttribute("current_user_id", userOpt->id.toString());
        }
    }

    // Continue to next filter/controller regardless
    fccb();
}

} // namespace delala::presentation::middleware