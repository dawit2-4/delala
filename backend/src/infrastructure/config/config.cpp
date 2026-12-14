#include "config.hpp"
#include <cstdlib>
#include <fstream>
#include <sstream>
#include <chrono>

namespace delala::infrastructure {

AppConfig ConfigLoader::loadFromEnv() {
    AppConfig config;

    // Database
    config.database.host = getEnv("DB_HOST", "localhost");
    config.database.port = getEnv("DB_PORT", "5432");
    config.database.user = getEnv("DB_USER", "postgres");
    config.database.password = getEnv("DB_PASSWORD", "postgres");
    config.database.name = getEnv("DB_NAME", "delala");
    config.database.sslMode = getEnv("DB_SSLMODE", "disable");

    // JWT
    config.jwt.secret = getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production-min-32-chars");
    config.jwt.accessTokenExpiry = std::chrono::hours(getEnvInt("JWT_EXPIRY_HOURS", 24));
    config.jwt.refreshTokenExpiry = std::chrono::hours(getEnvInt("JWT_REFRESH_EXPIRY_HOURS", 168));

    // Cloudinary
    config.cloudinary.cloudName = getEnv("CLOUDINARY_CLOUD_NAME", "");
    config.cloudinary.apiKey = getEnv("CLOUDINARY_API_KEY", "");
    config.cloudinary.apiSecret = getEnv("CLOUDINARY_API_SECRET", "");

    // Broker
    config.broker.defaultPhone = getEnv("BROKER_PHONE", "+251911000111");
    config.broker.defaultWhatsApp = getEnv("BROKER_WHATSAPP", "251911000111");
    config.broker.defaultFullName = getEnv("BROKER_FULL_NAME", "Ato Samuel (Delala)");

    // Server
    config.server.host = getEnv("SERVER_HOST", "0.0.0.0");
    config.server.port = getEnvInt("SERVER_PORT", 8080);
    config.server.threads = getEnvInt("SERVER_THREADS", 4);

    // Admin
    config.admin.phone = getEnv("ADMIN_PHONE", "+251911000111");
    config.admin.password = getEnv("ADMIN_PASSWORD", "securepassword123");
    config.admin.fullName = getEnv("ADMIN_FULL_NAME", "Ato Samuel (Delala)");
    config.admin.email = getEnv("ADMIN_EMAIL", "admin@delala.et");

    // Frontend
    config.frontendUrl = getEnv("FRONTEND_URL", "http://localhost:3000");

    return config;
}

AppConfig ConfigLoader::loadFromFile(const std::string& path) {
    // For future implementation - load from JSON config file
    return loadFromEnv();
}

std::string ConfigLoader::getEnv(const std::string& key, const std::string& defaultValue) {
    const char* value = std::getenv(key.c_str());
    return value ? std::string(value) : defaultValue;
}

int ConfigLoader::getEnvInt(const std::string& key, int defaultValue) {
    const char* value = std::getenv(key.c_str());
    if (value) {
        try {
            return std::stoi(value);
        } catch (...) {
            return defaultValue;
        }
    }
    return defaultValue;
}

bool ConfigLoader::getEnvBool(const std::string& key, bool defaultValue) {
    const char* value = std::getenv(key.c_str());
    if (value) {
        std::string str(value);
        return str == "1" || str == "true" || str == "yes" || str == "on";
    }
    return defaultValue;
}

} // namespace delala::infrastructure