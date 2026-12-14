#pragma once

#include <drogon/HttpFilter.h>
#include <vector>
#include <string>

namespace delala::presentation::middleware {

class RoleMiddleware : public drogon::HttpFilter<RoleMiddleware> {
private:
    std::vector<std::string> allowedRoles_;

public:
    explicit RoleMiddleware(const std::vector<std::string>& allowedRoles);

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

} // namespace delala::presentation::middleware