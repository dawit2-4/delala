#pragma once

#include <drogon/HttpFilter.h>
#include <memory>
#include "../../application/services/auth_service.hpp"

namespace delala::presentation::middleware {

class AuthMiddleware : public drogon::HttpFilter<AuthMiddleware> {
private:
    std::shared_ptr<application::services::AuthService> authService_;

public:
    explicit AuthMiddleware(std::shared_ptr<application::services::AuthService> authService);

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

class OptionalAuthMiddleware : public drogon::HttpFilter<OptionalAuthMiddleware> {
private:
    std::shared_ptr<application::services::AuthService> authService_;

public:
    explicit OptionalAuthMiddleware(std::shared_ptr<application::services::AuthService> authService);

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

} // namespace delala::presentation::middleware