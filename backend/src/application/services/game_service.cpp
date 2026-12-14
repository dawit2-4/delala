#include "game_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>
#include <random>
#include <algorithm>
#include <cmath>

namespace delala::application::services {

GameService::GameService(std::shared_ptr<IGameRepository> gameRepository,
                         std::shared_ptr<IPropertyRepository> propertyRepository,
                         std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : gameRepository_(gameRepository), propertyRepository_(propertyRepository), auditLogRepository_(auditLogRepository) {}

int GameService::calculateScore(int64_t targetPrice, int64_t guessedPrice, int attempts, int maxAttempts, domain::GameDifficulty difficulty) {
    double diff = std::abs(static_cast<double>(targetPrice - guessedPrice)) / targetPrice;
    double accuracy = 1.0 - std::min(diff, 1.0); // 0 to 1
    double attemptBonus = 1.0 - (static_cast<double>(attempts - 1) / maxAttempts) * 0.3; // Up to 30% bonus for fewer attempts

    int baseScore = 1000;
    int difficultyMultiplier = 1;
    switch (difficulty) {
        case domain::GameDifficulty::EASY: difficultyMultiplier = 1; break;
        case domain::GameDifficulty::MEDIUM: difficultyMultiplier = 2; break;
        case domain::GameDifficulty::HARD: difficultyMultiplier = 3; break;
    }

    return static_cast<int>(baseScore * accuracy * attemptBonus * difficultyMultiplier);
}

GameSessionResponse GameService::startGame(const domain::UUID& userId, const StartGameRequest& request,
                                            const std::string& ipAddress, const std::string& userAgent) {
    // Check for active session
    auto activeSession = gameRepository_->findActiveSessionByUserId(userId);
    if (activeSession) {
        throw domain::ValidationException("You already have an active game session");
    }

    // Get a random property for the game
    application::PropertyFilters filters;
    filters.status = domain::PropertyStatus::AVAILABLE;
    auto properties = propertyRepository_->findAll(filters, 100, 0);

    if (properties.empty()) {
        throw domain::ValidationException("No properties available for game");
    }

    // Select random property
    std::random_device rd;
    std::mt19937 gen(rd());
    std::uniform_int_distribution<> dis(0, properties.size() - 1);
    auto targetProperty = properties[dis(gen)];

    int maxAttempts = 5;
    switch (request.difficulty) {
        case domain::GameDifficulty::EASY: maxAttempts = 7; break;
        case domain::GameDifficulty::MEDIUM: maxAttempts = 5; break;
        case domain::GameDifficulty::HARD: maxAttempts = 3; break;
    }

    domain::GameSession session;
    session.id = domain::UUID(boost::uuids::random_generator()());
    session.userId = userId;
    session.targetPrice = targetProperty.priceEtb;
    session.difficulty = request.difficulty;
    session.status = domain::GameStatus::IN_PROGRESS;
    session.attempts = 0;
    session.maxAttempts = maxAttempts;
    session.score = 0;
    session.createdAt = std::chrono::system_clock::now();

    auto savedSession = gameRepository_->saveSession(session);

    GameSessionResponse response;
    response.id = savedSession.id.toString();
    response.userId = savedSession.userId.toString();
    response.targetPrice = domain::Money(savedSession.targetPrice, "ETB");
    response.guessedPrice = std::nullopt;
    response.difficulty = domain::toString(savedSession.difficulty);
    response.status = domain::toString(savedSession.status);
    response.attempts = savedSession.attempts;
    response.maxAttempts = savedSession.maxAttempts;
    response.score = savedSession.score;
    response.propertyHint = PropertySummaryResponse{
        .id = targetProperty.id.toString(),
        .title = targetProperty.title,
        .city = targetProperty.city,
        .neighborhood = targetProperty.neighborhood,
        .propertyType = domain::toString(targetProperty.propertyType),
        .bedrooms = targetProperty.bedrooms,
        .bathrooms = targetProperty.bathrooms,
        .areaSqm = targetProperty.areaSqm
    };
    response.createdAt = savedSession.createdAt;
    return response;
}

GameSessionResponse GameService::makeGuess(const domain::UUID& userId, const domain::UUID& sessionId,
                                            const MakeGuessRequest& request,
                                            const std::string& ipAddress, const std::string& userAgent) {
    auto sessionOpt = gameRepository_->findSessionById(sessionId);
    if (!sessionOpt) {
        throw domain::NotFoundException("Game session not found");
    }

    auto session = *sessionOpt;

    if (session.userId != userId) {
        throw domain::AuthorizationException("Not authorized to play this game");
    }

    if (session.status != domain::GameStatus::IN_PROGRESS) {
        throw domain::ValidationException("Game is not in progress");
    }

    if (session.attempts >= session.maxAttempts) {
        throw domain::ValidationException("Maximum attempts reached");
    }

    session.attempts++;
    session.guessedPrice = request.guessedPrice.cents();

    bool correct = request.guessedPrice.cents() == session.targetPrice;
    bool close = std::abs(static_cast<double>(request.guessedPrice.cents() - session.targetPrice)) / session.targetPrice <= 0.05; // Within 5%

    if (correct || session.attempts >= session.maxAttempts) {
        session.status = domain::GameStatus::COMPLETED;
        session.completedAt = std::chrono::system_clock::now();
        session.score = calculateScore(session.targetPrice, session.guessedPrice.value(), session.attempts, session.maxAttempts, session.difficulty);
    }

    gameRepository_->updateSession(session);

    GameSessionResponse response;
    response.id = session.id.toString();
    response.userId = session.userId.toString();
    response.targetPrice = domain::Money(session.targetPrice, "ETB");
    response.guessedPrice = domain::Money(session.guessedPrice.value(), "ETB");
    response.difficulty = domain::toString(session.difficulty);
    response.status = domain::toString(session.status);
    response.attempts = session.attempts;
    response.maxAttempts = session.maxAttempts;
    response.score = session.score;
    response.correct = correct;
    response.close = close;
    response.completedAt = session.completedAt;
    return response;
}

GameSessionResponse GameService::getGameSession(const domain::UUID& sessionId) {
    auto sessionOpt = gameRepository_->findSessionById(sessionId);
    if (!sessionOpt) return std::nullopt;

    auto& session = *sessionOpt;
    GameSessionResponse response;
    response.id = session.id.toString();
    response.userId = session.userId.toString();
    response.targetPrice = domain::Money(session.targetPrice, "ETB");
    response.guessedPrice = session.guessedPrice ? std::optional<domain::Money>(domain::Money(session.guessedPrice.value(), "ETB")) : std::nullopt;
    response.difficulty = domain::toString(session.difficulty);
    response.status = domain::toString(session.status);
    response.attempts = session.attempts;
    response.maxAttempts = session.maxAttempts;
    response.score = session.score;
    response.completedAt = session.completedAt;
    return response;
}

PaginatedResponse<GameSessionResponse> GameService::getUserGameHistory(const domain::UUID& userId, int page, int limit) {
    int offset = (page - 1) * limit;
    auto sessions = gameRepository_->findSessionsByUserId(userId, limit, offset);

    std::vector<GameSessionResponse> responses;
    for (const auto& session : sessions) {
        GameSessionResponse resp;
        resp.id = session.id.toString();
        resp.userId = session.userId.toString();
        resp.targetPrice = domain::Money(session.targetPrice, "ETB");
        resp.guessedPrice = session.guessedPrice ? std::optional<domain::Money>(domain::Money(session.guessedPrice.value(), "ETB")) : std::nullopt;
        resp.difficulty = domain::toString(session.difficulty);
        resp.status = domain::toString(session.status);
        resp.attempts = session.attempts;
        resp.maxAttempts = session.maxAttempts;
        resp.score = session.score;
        resp.completedAt = session.completedAt;
        responses.push_back(resp);
    }

    // Note: total count would need a new repository method
    PaginatedResponse<GameSessionResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = responses.size(); // Approximate
    paginated.totalPages = 1;
    return paginated;
}

std::vector<LeaderboardResponse> GameService::getLeaderboard(int limit) {
    auto entries = gameRepository_->getLeaderboard(limit);

    std::vector<LeaderboardResponse> responses;
    int rank = 1;
    for (const auto& entry : entries) {
        responses.push_back(LeaderboardResponse{
            .rank = rank++,
            .userId = entry.userId.toString(),
            .userName = entry.userName,
            .bestScore = entry.bestScore,
            .gamesPlayed = entry.gamesPlayed,
            .gamesWon = entry.gamesWon,
            .avgAttempts = entry.avgAttempts
        });
    }
    return responses;
}

std::optional<LeaderboardResponse> GameService::getUserRank(const domain::UUID& userId) {
    auto entryOpt = gameRepository_->getUserRank(userId);
    if (!entryOpt) return std::nullopt;

    auto& entry = *entryOpt;
    LeaderboardResponse response;
    response.userId = entry.userId.toString();
    response.userName = entry.userName;
    response.bestScore = entry.bestScore;
    response.gamesPlayed = entry.gamesPlayed;
    response.gamesWon = entry.gamesWon;
    response.avgAttempts = entry.avgAttempts;
    return response;
}

std::vector<LeaderboardResponse> GameService::getLeaderboardByDifficulty(domain::GameDifficulty difficulty, int limit) {
    auto entries = gameRepository_->getLeaderboardByDifficulty(difficulty, limit);

    std::vector<LeaderboardResponse> responses;
    int rank = 1;
    for (const auto& entry : entries) {
        responses.push_back(LeaderboardResponse{
            .rank = rank++,
            .userId = entry.userId.toString(),
            .userName = entry.userName,
            .bestScore = entry.bestScore,
            .gamesPlayed = entry.gamesPlayed,
            .gamesWon = entry.gamesWon,
            .avgAttempts = entry.avgAttempts
        });
    }
    return responses;
}

} // namespace delala::application::services