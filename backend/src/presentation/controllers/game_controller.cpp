#include "game_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

GameController::GameController(std::shared_ptr<application::services::GameService> gameService)
    : gameService_(gameService) {}

void GameController::startGame(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        // Get user from auth filter attributes (set by AuthFilter)
        auto userOpt = req->getAttribute<domain::User>("current_user");
        if (!userOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Authentication required"}
            });
            resp->setStatusCode(drogon::k401Unauthorized);
            callback(resp);
            return;
        }
        auto userId = userOpt->id;

        auto json = req->getJsonObject();
        // Difficulty is optional, default to EASY
        application::StartGameRequest request;
        if (json && !(*json)["difficulty"].isNull()) {
            request.difficulty = delala::domain::gameDifficultyFromString((*json)["difficulty"].asString());
        } else {
            request.difficulty = delala::domain::GameDifficulty::EASY;
        }

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = gameService_->startGame(userId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["session"]["id"] = response.id;
        result["session"]["userId"] = response.userId;
        result["session"]["targetPrice"]["cents"] = static_cast<Json::Int64>(response.targetPrice.cents());
        result["session"]["targetPrice"]["currency"] = response.targetPrice.currency();
        result["session"]["difficulty"] = response.difficulty;
        result["session"]["status"] = response.status;
        result["session"]["attempts"] = response.attempts;
        result["session"]["maxAttempts"] = response.maxAttempts;
        result["session"]["score"] = response.score;
        result["session"]["propertyHint"]["id"] = response.propertyHint.id;
        result["session"]["propertyHint"]["title"] = response.propertyHint.title;
        result["session"]["propertyHint"]["city"] = response.propertyHint.city;
        result["session"]["propertyHint"]["neighborhood"] = response.propertyHint.neighborhood;
        result["session"]["propertyHint"]["propertyType"] = response.propertyHint.propertyType;
        result["session"]["propertyHint"]["bedrooms"] = response.propertyHint.bedrooms;
        result["session"]["propertyHint"]["bathrooms"] = response.propertyHint.bathrooms;
        result["session"]["propertyHint"]["areaSqm"] = response.propertyHint.areaSqm;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        resp->setStatusCode(drogon::k201Created);
        callback(resp);
    } catch (const delala::domain::ValidationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k400BadRequest);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void GameController::makeGuess(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& sessionId) {
    try {
        // Get user from auth filter attributes (set by AuthFilter)
        auto userOpt = req->getAttribute<domain::User>("current_user");
        if (!userOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Authentication required"}
            });
            resp->setStatusCode(drogon::k401Unauthorized);
            callback(resp);
            return;
        }
        auto userId = userOpt->id;

        auto json = req->getJsonObject();
        if (!json) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Invalid JSON"}
            });
            resp->setStatusCode(drogon::k400BadRequest);
            callback(resp);
            return;
        }

        application::MakeGuessRequest request;
        request.guessedPrice = delala::domain::Money(
            (*json)["guessedPrice"]["cents"].asInt64(),
            (*json)["guessedPrice"]["currency"].asString()
        );

        auto sessionIdUuid = delala::domain::UUID(sessionId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = gameService_->makeGuess(userId, sessionIdUuid, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["session"]["id"] = response.id;
        result["session"]["targetPrice"]["cents"] = static_cast<Json::Int64>(response.targetPrice.cents());
        result["session"]["targetPrice"]["currency"] = response.targetPrice.currency();
        result["session"]["guessedPrice"]["cents"] = static_cast<Json::Int64>(response.guessedPrice->cents());
        result["session"]["guessedPrice"]["currency"] = response.guessedPrice->currency();
        result["session"]["difficulty"] = response.difficulty;
        result["session"]["status"] = response.status;
        result["session"]["attempts"] = response.attempts;
        result["session"]["maxAttempts"] = response.maxAttempts;
        result["session"]["score"] = response.score;
        result["session"]["correct"] = response.correct;
        result["session"]["close"] = response.close;
        if (response.completedAt) {
            result["session"]["completedAt"] = std::to_string(response.completedAt->time_since_epoch().count());
        }

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const delala::domain::AuthorizationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k403Forbidden);
        callback(resp);
    } catch (const delala::domain::NotFoundException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k404NotFound);
        callback(resp);
    } catch (const delala::domain::ValidationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k400BadRequest);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void GameController::getGameSession(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& sessionId) {
    try {
        auto sessionIdUuid = delala::domain::UUID(sessionId);
        auto responseOpt = gameService_->getGameSession(sessionIdUuid);

        if (!responseOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Game session not found"}
            });
            resp->setStatusCode(drogon::k404NotFound);
            callback(resp);
            return;
        }

        auto& response = *responseOpt;

        Json::Value result;
        result["success"] = true;
        result["session"]["id"] = response.id;
        result["session"]["userId"] = response.userId;
        result["session"]["targetPrice"]["cents"] = static_cast<Json::Int64>(response.targetPrice.cents());
        result["session"]["targetPrice"]["currency"] = response.targetPrice.currency();
        if (response.guessedPrice) {
            result["session"]["guessedPrice"]["cents"] = static_cast<Json::Int64>(response.guessedPrice->cents());
            result["session"]["guessedPrice"]["currency"] = response.guessedPrice->currency();
        }
        result["session"]["difficulty"] = response.difficulty;
        result["session"]["status"] = response.status;
        result["session"]["attempts"] = response.attempts;
        result["session"]["maxAttempts"] = response.maxAttempts;
        result["session"]["score"] = response.score;
        if (response.completedAt) {
            result["session"]["completedAt"] = std::to_string(response.completedAt->time_since_epoch().count());
        }

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void GameController::getUserGameHistory(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        // Get user from auth filter attributes (set by AuthFilter)
        auto userOpt = req->getAttribute<domain::User>("current_user");
        if (!userOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Authentication required"}
            });
            resp->setStatusCode(drogon::k401Unauthorized);
            callback(resp);
            return;
        }
        auto userId = userOpt->id;

        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        auto response = gameService_->getUserGameHistory(userId, page, limit);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& session : response.data) {
            Json::Value sessionJson;
            sessionJson["id"] = session.id;
            sessionJson["userId"] = session.userId;
            sessionJson["targetPrice"]["cents"] = static_cast<Json::Int64>(session.targetPrice.cents());
            sessionJson["targetPrice"]["currency"] = session.targetPrice.currency();
            if (session.guessedPrice) {
                sessionJson["guessedPrice"]["cents"] = static_cast<Json::Int64>(session.guessedPrice->cents());
                sessionJson["guessedPrice"]["currency"] = session.guessedPrice->currency();
            }
            sessionJson["difficulty"] = session.difficulty;
            sessionJson["status"] = session.status;
            sessionJson["attempts"] = session.attempts;
            sessionJson["maxAttempts"] = session.maxAttempts;
            sessionJson["score"] = session.score;
            if (session.completedAt) {
                sessionJson["completedAt"] = std::to_string(session.completedAt->time_since_epoch().count());
            }
            dataArray.append(sessionJson);
        }
        result["data"] = dataArray;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void GameController::getLeaderboard(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 10;

        auto response = gameService_->getLeaderboard(limit);

        Json::Value result;
        result["success"] = true;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& entry : response) {
            Json::Value entryJson;
            entryJson["rank"] = entry.rank;
            entryJson["userId"] = entry.userId;
            entryJson["userName"] = entry.userName;
            entryJson["bestScore"] = entry.bestScore;
            entryJson["gamesPlayed"] = entry.gamesPlayed;
            entryJson["gamesWon"] = entry.gamesWon;
            entryJson["avgAttempts"] = entry.avgAttempts;
            dataArray.append(entryJson);
        }
        result["data"] = dataArray;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void GameController::getUserRank(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        // Get user from auth filter attributes (set by AuthFilter)
        auto userOpt = req->getAttribute<domain::User>("current_user");
        if (!userOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Authentication required"}
            });
            resp->setStatusCode(drogon::k401Unauthorized);
            callback(resp);
            return;
        }
        auto userId = userOpt->id;

        auto responseOpt = gameService_->getUserRank(userId);

        Json::Value result;
        result["success"] = true;

        if (responseOpt) {
            auto& response = *responseOpt;
            result["rank"]["userId"] = response.userId;
            result["rank"]["userName"] = response.userName;
            result["rank"]["bestScore"] = response.bestScore;
            result["rank"]["gamesPlayed"] = response.gamesPlayed;
            result["rank"]["gamesWon"] = response.gamesWon;
            result["rank"]["avgAttempts"] = response.avgAttempts;
        } else {
            result["rank"] = Json::nullValue;
        }

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void GameController::getLeaderboardByDifficulty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        std::string difficultyStr = req->getParameter("difficulty");
        if (difficultyStr.empty()) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Difficulty parameter is required"}
            });
            resp->setStatusCode(drogon::k400BadRequest);
            callback(resp);
            return;
        }

        auto difficulty = delala::domain::gameDifficultyFromString(difficultyStr);
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 10;

        auto response = gameService_->getLeaderboardByDifficulty(difficulty, limit);

        Json::Value result;
        result["success"] = true;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& entry : response) {
            Json::Value entryJson;
            entryJson["rank"] = entry.rank;
            entryJson["userId"] = entry.userId;
            entryJson["userName"] = entry.userName;
            entryJson["bestScore"] = entry.bestScore;
            entryJson["gamesPlayed"] = entry.gamesPlayed;
            entryJson["gamesWon"] = entry.gamesWon;
            entryJson["avgAttempts"] = entry.avgAttempts;
            dataArray.append(entryJson);
        }
        result["data"] = dataArray;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

} // namespace delala::presentation::controllers