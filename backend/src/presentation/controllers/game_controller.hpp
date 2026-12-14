#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/game_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class GameController : public drogon::HttpController<GameController> {
private:
    std::shared_ptr<application::services::GameService> gameService_;

public:
    explicit GameController(std::shared_ptr<application::services::GameService> gameService);

    METHOD_LIST_BEGIN
    // Public endpoints (no auth required)
    ADD_METHOD_TO(GameController::getLeaderboard, "/api/game/leaderboard", drogon::Get);
    ADD_METHOD_TO(GameController::getLeaderboardByDifficulty, "/api/game/leaderboard/difficulty", drogon::Get);

    // Protected endpoints (require auth)
    ADD_METHOD_TO(GameController::startGame, "/api/game/start", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(GameController::makeGuess, "/api/game/sessions/{sessionId}/guess", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(GameController::getGameSession, "/api/game/sessions/{sessionId}", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(GameController::getUserGameHistory, "/api/game/history", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(GameController::getUserRank, "/api/game/rank", drogon::Get, "delala::presentation::filters::AuthFilter");
    METHOD_LIST_END

    void startGame(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void makeGuess(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& sessionId);
    void getGameSession(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& sessionId);
    void getUserGameHistory(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getLeaderboard(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getUserRank(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getLeaderboardByDifficulty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
};

} // namespace delala::presentation::controllers