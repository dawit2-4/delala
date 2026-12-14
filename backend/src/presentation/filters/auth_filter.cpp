#include "auth_filter.hpp"
#include <drogon/HttpResponse.h>
#include <json/json.h>

namespace delala::presentation::filters {

void AuthFilter::doFilter(const drogon::HttpRequestPtr& req,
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

void OptionalAuthFilter::doFilter(const drogon::HttpRequestPtr& req,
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

} // namespace delala::presentation::filters