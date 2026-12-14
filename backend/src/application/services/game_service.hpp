#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../dtos.hpp"
#include "../service_interfaces.hpp"
#include "../../domain/entities.hpp"
#include "../../domain/value_objects.hpp"
#include "../../domain/enums.hpp"

namespace delala::application::services {

class GameService : public IGameService {
private:
    std::shared_ptr<IGameRepository> gameRepository_;
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    int calculateScore(int64_t targetPrice, int64_t guessedPrice, int attempts, int maxAttempts, domain::GameDifficulty difficulty);

public:
    GameService(std::shared_ptr<IGameRepository> gameRepository,
                std::shared_ptr<IPropertyRepository> propertyRepository,
                std::shared_ptr<IAuditLogRepository> auditLogRepository);

    GameSessionResponse startGame(const domain::UUID& userId, const StartGameRequest& request,
                                   const std::string& ipAddress, const std::string& userAgent) override;
    GameSessionResponse makeGuess(const domain::UUID& userId, const domain::UUID& sessionId,
                                   const MakeGuessRequest& request,
                                   const std::string& ipAddress, const std::string& userAgent) override;
    GameSessionResponse getGameSession(const domain::UUID& sessionId) override;
    PaginatedResponse<GameSessionResponse> getUserGameHistory(const domain::UUID& userId, int page, int limit) override;
    std::vector<LeaderboardResponse> getLeaderboard(int limit) override;
    std::optional<LeaderboardResponse> getUserRank(const domain::UUID& userId) override;
    std::vector<LeaderboardResponse> getLeaderboardByDifficulty(domain::GameDifficulty difficulty, int limit) override;
};

} // namespace delala::application::services