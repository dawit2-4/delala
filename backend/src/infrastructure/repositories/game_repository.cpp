#include "game_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

GameRepository::GameRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::GameSession GameRepository::mapRowToGameSession(const pqxx::row& row) {
    domain::GameSession session;
    session.id = domain::UUID(row["id"].as<std::string>());
    session.userId = domain::UUID(row["user_id"].as<std::string>());
    session.targetPrice = row["target_price"].as<int64_t>();
    session.guessedPrice = row["guessed_price"].is_null() ? std::nullopt : std::optional<int64_t>(row["guessed_price"].as<int64_t>());
    session.difficulty = domain::gameDifficultyFromString(row["difficulty"].as<std::string>());
    session.status = domain::gameStatusFromString(row["status"].as<std::string>());
    session.attempts = row["attempts"].as<int>();
    session.maxAttempts = row["max_attempts"].as<int>();
    session.score = row["score"].is_null() ? 0 : row["score"].as<int>();
    session.completedAt = row["completed_at"].is_null() ? std::nullopt : std::optional<std::chrono::system_clock::time_point>(row["completed_at"].as<std::chrono::system_clock::time_point>());
    session.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    return session;
}

domain::GameLeaderboard GameRepository::mapRowToLeaderboard(const pqxx::row& row) {
    domain::GameLeaderboard entry;
    entry.id = domain::UUID(row["id"].as<std::string>());
    entry.userId = domain::UUID(row["user_id"].as<std::string>());
    entry.userName = row["user_name"].as<std::string>();
    entry.bestScore = row["best_score"].as<int>();
    entry.gamesPlayed = row["games_played"].as<int>();
    entry.gamesWon = row["games_won"].as<int>();
    entry.avgAttempts = row["avg_attempts"].as<double>();
    entry.lastPlayedAt = row["last_played_at"].as<std::chrono::system_clock::time_point>();
    return entry;
}

std::optional<domain::GameSession> GameRepository::findSessionById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM game_sessions WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToGameSession(result[0]);
}

std::vector<domain::GameSession> GameRepository::findSessionsByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM game_sessions WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::GameSession> sessions;
    for (const auto& row : result) {
        sessions.push_back(mapRowToGameSession(row));
    }
    return sessions;
}

std::optional<domain::GameSession> GameRepository::findActiveSessionByUserId(const domain::UUID& userId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM game_sessions WHERE user_id = $1 AND status = 'IN_PROGRESS' ORDER BY created_at DESC LIMIT 1", userId.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToGameSession(result[0]);
}

domain::GameSession GameRepository::saveSession(const domain::GameSession& session) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO game_sessions (id, user_id, target_price, guessed_price, difficulty, status, attempts, max_attempts, score, completed_at, created_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
           RETURNING *)",
        session.id.toString(),
        session.userId.toString(),
        session.targetPrice,
        session.guessedPrice.value_or(0),
        domain::toString(session.difficulty),
        domain::toString(session.status),
        session.attempts,
        session.maxAttempts,
        session.score,
        session.completedAt.has_value() ? pqxx::to_string(*session.completedAt) : "",
        pqxx::to_string(session.createdAt)
    );

    txn.commit();
    return mapRowToGameSession(result[0]);
}

void GameRepository::updateSession(const domain::GameSession& session) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE game_sessions SET guessed_price = $1, difficulty = $2, status = $3, attempts = $4,
              max_attempts = $5, score = $6, completed_at = $7 WHERE id = $8)",
        session.guessedPrice.value_or(0),
        domain::toString(session.difficulty),
        domain::toString(session.status),
        session.attempts,
        session.maxAttempts,
        session.score,
        session.completedAt.has_value() ? pqxx::to_string(*session.completedAt) : "",
        session.id.toString()
    );

    txn.commit();
}

std::vector<domain::GameLeaderboard> GameRepository::getLeaderboard(int limit) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM game_leaderboard ORDER BY best_score DESC, games_won DESC, avg_attempts ASC LIMIT $1", limit);
    std::vector<domain::GameLeaderboard> leaderboard;
    for (const auto& row : result) {
        leaderboard.push_back(mapRowToLeaderboard(row));
    }
    return leaderboard;
}

std::optional<domain::GameLeaderboard> GameRepository::getUserRank(const domain::UUID& userId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM game_leaderboard WHERE user_id = $1", userId.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToLeaderboard(result[0]);
}

std::vector<domain::GameLeaderboard> GameRepository::getLeaderboardByDifficulty(domain::GameDifficulty difficulty, int limit) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM game_leaderboard WHERE difficulty = $1 ORDER BY best_score DESC, games_won DESC, avg_attempts ASC LIMIT $2",
        domain::toString(difficulty), limit);
    std::vector<domain::GameLeaderboard> leaderboard;
    for (const auto& row : result) {
        leaderboard.push_back(mapRowToLeaderboard(row));
    }
    return leaderboard;
}

} // namespace delala::infrastructure::repositories