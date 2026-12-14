#include "jwt_service.hpp"
#include <jwt-cpp/jwt.h>
#include <chrono>
#include <iostream>

namespace delala::infrastructure::security {

using namespace jwt::params;

JWTService::JWTService(const std::string& secret,
                       std::chrono::hours accessTokenExpiry,
                       std::chrono::hours refreshTokenExpiry)
    : secret_(secret),
      accessTokenExpiry_(accessTokenExpiry),
      refreshTokenExpiry_(refreshTokenExpiry) {}

std::string JWTService::generateAccessToken(const domain::UUID& userId, const std::string& role) {
    return createToken(userId, role, accessTokenExpiry_, "access");
}

std::string JWTService::generateRefreshToken(const domain::UUID& userId) {
    return createToken(userId, "", refreshTokenExpiry_, "refresh");
}

std::string JWTService::createToken(const domain::UUID& userId, const std::string& role,
                                   std::chrono::hours expiry, const std::string& type) {
    auto now = std::chrono::system_clock::now();
    auto exp = now + expiry;

    jwt::jwt_object obj = jwt::create()
        .set_issuer("delala")
        .set_type(type)
        .set_subject(userId.toString())
        .set_payload_claim("role", jwt::claim(role))
        .set_issued_at(now)
        .set_expires_at(exp)
        .sign(jwt::algorithm::hs256{secret_});

    return obj.signature();
}

std::optional<std::pair<domain::UUID, std::string>> JWTService::validateAccessToken(const std::string& token) {
    auto decoded = decodeToken(token);
    if (!decoded) return std::nullopt;

    auto& jwt = *decoded;
    if (jwt.get_type() != "access") return std::nullopt;

    try {
        std::string sub = jwt.get_subject();
        std::string role = jwt.get_payload_claim("role").as_string();

        domain::UUID userId(sub);
        return std::make_pair(userId, role);
    } catch (...) {
        return std::nullopt;
    }
}

std::optional<domain::UUID> JWTService::validateRefreshToken(const std::string& token) {
    auto decoded = decodeToken(token);
    if (!decoded) return std::nullopt;

    auto& jwt = *decoded;
    if (jwt.get_type() != "refresh") return std::nullopt;

    try {
        std::string sub = jwt.get_subject();
        return domain::UUID(sub);
    } catch (...) {
        return std::nullopt;
    }
}

std::optional<jwt::decoded_jwt<>> JWTService::decodeToken(const std::string& token) {
    try {
        auto verifier = jwt::verify()
            .allow_algorithm(jwt::algorithm::hs256{secret_})
            .with_issuer("delala");

        auto decoded = jwt::decode(token);
        verifier.verify(decoded);
        return decoded;
    } catch (...) {
        return std::nullopt;
    }
}

} // namespace delala::infrastructure::security