#pragma once

#include <drogon/HttpFilter.h>
#include <string>
#include "../../infrastructure/config/config.hpp"

namespace delala::presentation::middleware {

class CorsMiddleware : public drogon::HttpFilter<CorsMiddleware> {
private:
    std::string frontendUrl_;

public:
    explicit CorsMiddleware(const std::string& frontendUrl);

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

} // namespace delala::presentation::middleware