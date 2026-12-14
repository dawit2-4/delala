#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/favorite_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class FavoriteController : public drogon::HttpController<FavoriteController> {
private:
    std::shared_ptr<application::services::FavoriteService> favoriteService_;

public:
    explicit FavoriteController(std::shared_ptr<application::services::FavoriteService> favoriteService);

    METHOD_LIST_BEGIN
    // All favorite endpoints require authentication
    ADD_METHOD_TO(FavoriteController::addFavorite, "/api/favorites", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(FavoriteController::removeFavorite, "/api/favorites/{propertyId}", drogon::Delete, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(FavoriteController::getUserFavorites, "/api/favorites", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(FavoriteController::isFavorite, "/api/favorites/{propertyId}/check", drogon::Get, "delala::presentation::filters::AuthFilter");
    METHOD_LIST_END

    void addFavorite(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void removeFavorite(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId);
    void getUserFavorites(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void isFavorite(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId);
};

} // namespace delala::presentation::controllers