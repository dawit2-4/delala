#pragma once

#include <drogon/HttpFilter.h>
#include <vector>
#include <string>

namespace delala::presentation::filters {

class RoleFilter : public drogon::HttpFilter<RoleFilter> {
private:
    std::vector<std::string> allowedRoles_;

public:
    explicit RoleFilter(const std::vector<std::string>& allowedRoles)
        : allowedRoles_(allowedRoles) {}

    void doFilter(const drogon::HttpRequestPtr& req,
                  drogon::FilterCallback&& fcb,
                  drogon::FilterChainCallback&& fccb) override;
};

} // namespace delala::presentation::filters