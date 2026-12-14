#pragma once

#include <string>
#include <vector>
#include "../config/config.hpp"

namespace delala::infrastructure::database {

class MigrationManager {
public:
    struct Migration {
        int version;
        std::string name;
        std::string sql;
    };

    static std::vector<Migration> getMigrations();
    static void runMigrations(const DatabaseConfig& config);
    static int getCurrentVersion(pqxx::connection& conn);
    static void setVersion(pqxx::connection& conn, int version);
    static bool isMigrationApplied(pqxx::connection& conn, int version);
    static void markMigrationApplied(pqxx::connection& conn, int version, const std::string& name);
};

} // namespace delala::infrastructure::database