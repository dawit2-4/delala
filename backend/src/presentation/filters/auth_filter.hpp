#pragma once

#include <drogon/HttpFilter.h>
#include <memory>
#include "../../application/services/auth_service.hpp"

namespace delala::presentation::filters {

class AuthFilter : public drogon::HttpFilter<AuthFilter> {
private:
    std::shared_ptr<application::services::AuthService> authService_;

public:
    explicit AuthFilter(std::shared_ptr<application::services::AuthService> authService)
        : authService_(authService) {}

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

class OptionalAuthFilter : public drogon::HttpFilter<OptionalAuthFilter> {
private:
    std::shared_ptr<application::services::AuthService> authService_;

public:
    explicit OptionalAuthFilter(std::shared_ptr<application::services::AuthService> authService)
        : authService_(authService) {}

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

} // namespace delala::presentation::filters