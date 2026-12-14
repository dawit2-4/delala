#pragma once

#include <string>
#include <optional>
#include <chrono>
#include <jwt-cpp/jwt.h>
#include "../../application/service_interfaces.hpp"
#include "../../domain/value_objects.hpp"
#include "../../domain/enums.hpp"

namespace delala::infrastructure::security {

class JWTService : public application::IJWTService {
private:
    std::string secret_;
    std::chrono::hours accessTokenExpiry_;
    std::chrono::hours refreshTokenExpiry_;

public:
    JWTService(const std::string& secret,
               std::chrono::hours accessTokenExpiry,
               std::chrono::hours refreshTokenExpiry);

    std::string generateAccessToken(const domain::UUID& userId, const std::string& role) override;
    std::string generateRefreshToken(const domain::UUID& userId) override;
    std::optional<std::pair<domain::UUID, std::string>> validateAccessToken(const std::string& token) override;
    std::optional<domain::UUID> validateRefreshToken(const std::string& token) override;

private:
    std::string createToken(const domain::UUID& userId, const std::string& role,
                           std::chrono::hours expiry, const std::string& type);
    std::optional<jwt::decoded_jwt<>> decodeToken(const std::string& token);
};

} // namespace delala::infrastructure::security