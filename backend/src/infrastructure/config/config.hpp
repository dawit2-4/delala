#pragma once

#include <string>
#include <optional>
#include <chrono>

namespace delala::infrastructure {

struct DatabaseConfig {
    std::string host;
    std::string port;
    std::string user;
    std::string password;
    std::string name;
    std::string sslMode;

    std::string connectionString() const {
        return "host=" + host + " port=" + port + " user=" + user +
               " password=" + password + " dbname=" + name + " sslmode=" + sslMode;
    }
};

struct JWTConfig {
    std::string secret;
    std::chrono::hours accessTokenExpiry;
    std::chrono::hours refreshTokenExpiry;
};

struct CloudinaryConfig {
    std::string cloudName;
    std::string apiKey;
    std::string apiSecret;
};

struct BrokerConfig {
    std::string defaultPhone;
    std::string defaultWhatsApp;
    std::string defaultFullName;
};

struct ServerConfig {
    std::string host = "0.0.0.0";
    int port = 8080;
    int threads = 4;
};

struct AdminConfig {
    std::string phone;
    std::string password;
    std::string fullName;
    std::string email;
};

struct AppConfig {
    DatabaseConfig database;
    JWTConfig jwt;
    CloudinaryConfig cloudinary;
    BrokerConfig broker;
    ServerConfig server;
    AdminConfig admin;
    std::string frontendUrl = "http://localhost:3000";
};

class ConfigLoader {
public:
    static AppConfig loadFromEnv();
    static AppConfig loadFromFile(const std::string& path);
    static std::string getEnv(const std::string& key, const std::string& defaultValue = "");
    static int getEnvInt(const std::string& key, int defaultValue);
    static bool getEnvBool(const std::string& key, bool defaultValue);
};

} // namespace delala::infrastructure