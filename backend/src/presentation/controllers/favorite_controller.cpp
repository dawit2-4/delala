#include "favorite_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

FavoriteController::FavoriteController(std::shared_ptr<application::services::FavoriteService> favoriteService)
    : favoriteService_(favoriteService) {}

void FavoriteController::addFavorite(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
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

        application::AddFavoriteRequest request;
        request.propertyId = delala::domain::UUID((*json)["propertyId"].asString());

        // Get user ID from auth filter attributes (set by AuthFilter)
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

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = favoriteService_->addFavorite(userId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["favorite"]["id"] = response.id;
        result["favorite"]["userId"] = response.userId;
        result["favorite"]["propertyId"] = response.propertyId;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        resp->setStatusCode(drogon::k201Created);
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

void FavoriteController::removeFavorite(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId) {
    try {
        // Get user ID from auth filter attributes (set by AuthFilter)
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
        auto propertyIdUuid = delala::domain::UUID(propertyId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        favoriteService_->removeFavorite(userId, propertyIdUuid, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Favorite removed successfully";

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const delala::domain::NotFoundException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k404NotFound);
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

void FavoriteController::getUserFavorites(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        // Get user ID from auth filter attributes (set by AuthFilter)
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

        auto response = favoriteService_->getUserFavorites(userId, page, limit);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& fav : response.data) {
            Json::Value favJson;
            favJson["id"] = fav.id;
            favJson["userId"] = fav.userId;
            favJson["propertyId"] = fav.propertyId;
            if (fav.property.id.has_value()) {
                favJson["property"]["id"] = *fav.property.id;
                favJson["property"]["title"] = fav.property.title;
                favJson["property"]["priceEtb"]["cents"] = static_cast<Json::Int64>(fav.property.priceEtb.cents());
                favJson["property"]["priceEtb"]["currency"] = fav.property.priceEtb.currency();
                favJson["property"]["city"] = fav.property.city;
                favJson["property"]["neighborhood"] = fav.property.neighborhood;
                favJson["property"]["propertyType"] = fav.property.propertyType;
                favJson["property"]["status"] = fav.property.status;
            }
            dataArray.append(favJson);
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

void FavoriteController::isFavorite(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId) {
    try {
        // Get user ID from auth filter attributes (set by AuthFilter)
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
        auto propertyIdUuid = delala::domain::UUID(propertyId);

        bool isFav = favoriteService_->isFavorite(userId, propertyIdUuid);

        Json::Value result;
        result["success"] = true;
        result["isFavorite"] = isFav;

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