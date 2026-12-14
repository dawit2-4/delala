#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../../../application/repository_interfaces.hpp"
#include "../../../domain/entities.hpp"
#include "../../../domain/value_objects.hpp"
#include "../../../domain/enums.hpp"

namespace delala::infrastructure::repositories {

class GameRepository : public application::IGameRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::GameSession mapRowToGameSession(const pqxx::row& row);
    domain::GameLeaderboard mapRowToLeaderboard(const pqxx::row& row);

public:
    explicit GameRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::GameSession> findSessionById(const domain::UUID& id) override;
    std::vector<domain::GameSession> findSessionsByUserId(const domain::UUID& userId, int limit, int offset) override;
    std::optional<domain::GameSession> findActiveSessionByUserId(const domain::UUID& userId) override;
    domain::GameSession saveSession(const domain::GameSession& session) override;
    void updateSession(const domain::GameSession& session) override;
    std::vector<domain::GameLeaderboard> getLeaderboard(int limit) override;
    std::optional<domain::GameLeaderboard> getUserRank(const domain::UUID& userId) override;
    std::vector<domain::GameLeaderboard> getLeaderboardByDifficulty(domain::GameDifficulty difficulty, int limit) override;
};

} // namespace delala::infrastructure::repositories