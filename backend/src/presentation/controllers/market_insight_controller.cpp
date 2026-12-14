#include "market_insight_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

MarketInsightController::MarketInsightController(std::shared_ptr<application::services::MarketInsightService> marketInsightService)
    : marketInsightService_(marketInsightService) {}

void MarketInsightController::getMarketInsights(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        std::string city = req->getParameter("city");
        if (city.empty()) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "City parameter is required"}
            });
            resp->setStatusCode(drogon::k400BadRequest);
            callback(resp);
            return;
        }

        std::optional<std::string> neighborhood;
        if (req->getParameter("neighborhood")) {
            neighborhood = req->getParameter("neighborhood");
        }

        std::optional<delala::domain::PropertyType> propertyType;
        if (req->getParameter("propertyType")) {
            propertyType = delala::domain::propertyTypeFromString(req->getParameter("propertyType"));
        }

        auto response = marketInsightService_->getMarketInsights(city, neighborhood, propertyType);

        Json::Value result;
        result["success"] = true;
        result["insights"]["city"] = response.city;
        result["insights"]["neighborhood"] = response.neighborhood;
        result["insights"]["propertyType"] = response.propertyType;
        result["insights"]["avgPricePerSqm"]["cents"] = static_cast<Json::Int64>(response.avgPricePerSqm.cents());
        result["insights"]["avgPricePerSqm"]["currency"] = response.avgPricePerSqm.currency();
        result["insights"]["medianPrice"]["cents"] = static_cast<Json::Int64>(response.medianPrice.cents());
        result["insights"]["medianPrice"]["currency"] = response.medianPrice.currency();
        result["insights"]["totalListings"] = response.totalListings;
        result["insights"]["sampleSize"] = response.sampleSize;

        Json::Value priceTrends(Json::arrayValue);
        for (const auto& trend : response.priceTrends) {
            Json::Value trendJson;
            trendJson["period"] = std::to_string(trend.period.time_since_epoch().count());
            trendJson["avgPricePerSqm"]["cents"] = static_cast<Json::Int64>(trend.avgPricePerSqm.cents());
            trendJson["avgPricePerSqm"]["currency"] = trend.avgPricePerSqm.currency();
            trendJson["medianPrice"]["cents"] = static_cast<Json::Int64>(trend.medianPrice.cents());
            trendJson["medianPrice"]["currency"] = trend.medianPrice.currency();
            trendJson["sampleSize"] = trend.sampleSize;
            priceTrends.append(trendJson);
        }
        result["insights"]["priceTrends"] = priceTrends;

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

void MarketInsightController::getNeighborhoodInsights(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        std::string city = req->getParameter("city");
        std::string neighborhood = req->getParameter("neighborhood");

        if (city.empty() || neighborhood.empty()) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "City and neighborhood parameters are required"}
            });
            resp->setStatusCode(drogon::k400BadRequest);
            callback(resp);
            return;
        }

        std::optional<delala::domain::PropertyType> propertyType;
        if (req->getParameter("propertyType")) {
            propertyType = delala::domain::propertyTypeFromString(req->getParameter("propertyType"));
        }

        auto response = marketInsightService_->getNeighborhoodInsights(city, neighborhood, propertyType);

        Json::Value result;
        result["success"] = true;
        result["insights"]["city"] = response.city;
        result["insights"]["neighborhood"] = response.neighborhood;
        result["insights"]["avgPricePerSqm"]["cents"] = static_cast<Json::Int64>(response.avgPricePerSqm.cents());
        result["insights"]["avgPricePerSqm"]["currency"] = response.avgPricePerSqm.currency();
        result["insights"]["medianPrice"]["cents"] = static_cast<Json::Int64>(response.medianPrice.cents());
        result["insights"]["medianPrice"]["currency"] = response.medianPrice.currency();
        result["insights"]["totalListings"] = response.totalListings;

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

void MarketInsightController::getPriceTrends(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        std::string city = req->getParameter("city");
        if (city.empty()) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "City parameter is required"}
            });
            resp->setStatusCode(drogon::k400BadRequest);
            callback(resp);
            return;
        }

        std::optional<std::string> neighborhood;
        if (req->getParameter("neighborhood")) {
            neighborhood = req->getParameter("neighborhood");
        }

        std::optional<delala::domain::PropertyType> propertyType;
        if (req->getParameter("propertyType")) {
            propertyType = delala::domain::propertyTypeFromString(req->getParameter("propertyType"));
        }

        int months = req->getParameter("months") ? std::stoi(req->getParameter("months")) : 12;

        auto response = marketInsightService_->getPriceTrends(city, neighborhood, propertyType, months);

        Json::Value result;
        result["success"] = true;
        result["trends"]["city"] = response.city;
        result["trends"]["neighborhood"] = response.neighborhood;
        result["trends"]["propertyType"] = response.propertyType;

        Json::Value dataPoints(Json::arrayValue);
        for (const auto& point : response.dataPoints) {
            Json::Value pointJson;
            pointJson["period"] = std::to_string(point.period.time_since_epoch().count());
            pointJson["avgPricePerSqm"]["cents"] = static_cast<Json::Int64>(point.avgPricePerSqm.cents());
            pointJson["avgPricePerSqm"]["currency"] = point.avgPricePerSqm.currency();
            pointJson["medianPrice"]["cents"] = static_cast<Json::Int64>(point.medianPrice.cents());
            pointJson["medianPrice"]["currency"] = point.medianPrice.currency();
            pointJson["sampleSize"] = point.sampleSize;
            dataPoints.append(pointJson);
        }
        result["trends"]["dataPoints"] = dataPoints;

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

void MarketInsightController::createMarketObservation(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        application::CreateMarketObservationRequest request;
        if (!(*json)["propertyId"].isNull()) request.propertyId = (*json)["propertyId"].asString();
        request.city = (*json)["city"].asString();
        if (!(*json)["neighborhood"].isNull()) request.neighborhood = (*json)["neighborhood"].asString();
        request.propertyType = delala::domain::propertyTypeFromString((*json)["propertyType"].asString());
        request.avgPricePerSqm = delala::domain::Money(
            (*json)["avgPricePerSqm"]["cents"].asInt64(),
            (*json)["avgPricePerSqm"]["currency"].asString()
        );
        request.medianPrice = delala::domain::Money(
            (*json)["medianPrice"]["cents"].asInt64(),
            (*json)["medianPrice"]["currency"].asString()
        );
        request.sampleSize = (*json)["sampleSize"].asInt();
        request.periodStart = std::chrono::system_clock::time_point(std::chrono::milliseconds((*json)["periodStart"].asInt64()));
        request.periodEnd = std::chrono::system_clock::time_point(std::chrono::milliseconds((*json)["periodEnd"].asInt64()));

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = marketInsightService_->createMarketObservation(request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["observation"]["id"] = response.id;
        result["observation"]["propertyId"] = response.propertyId;
        result["observation"]["city"] = response.city;
        result["observation"]["neighborhood"] = response.neighborhood;
        result["observation"]["propertyType"] = response.propertyType;
        result["observation"]["avgPricePerSqm"]["cents"] = static_cast<Json::Int64>(response.avgPricePerSqm.cents());
        result["observation"]["avgPricePerSqm"]["currency"] = response.avgPricePerSqm.currency();
        result["observation"]["medianPrice"]["cents"] = static_cast<Json::Int64>(response.medianPrice.cents());
        result["observation"]["medianPrice"]["currency"] = response.medianPrice.currency();
        result["observation"]["sampleSize"] = response.sampleSize;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        resp->setStatusCode(drogon::k201Created);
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

void MarketInsightController::updateMarketObservation(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        application::UpdateMarketObservationRequest request;
        if (!(*json)["city"].isNull()) request.city = (*json)["city"].asString();
        if (!(*json)["neighborhood"].isNull()) request.neighborhood = (*json)["neighborhood"].asString();
        if (!(*json)["propertyType"].isNull()) request.propertyType = delala::domain::propertyTypeFromString((*json)["propertyType"].asString());
        if (!(*json)["avgPricePerSqm"].isNull()) {
            request.avgPricePerSqm = delala::domain::Money(
                (*json)["avgPricePerSqm"]["cents"].asInt64(),
                (*json)["avgPricePerSqm"]["currency"].asString()
            );
        }
        if (!(*json)["medianPrice"].isNull()) {
            request.medianPrice = delala::domain::Money(
                (*json)["medianPrice"]["cents"].asInt64(),
                (*json)["medianPrice"]["currency"].asString()
            );
        }
        if (!(*json)["sampleSize"].isNull()) request.sampleSize = (*json)["sampleSize"].asInt();
        if (!(*json)["periodStart"].isNull()) request.periodStart = std::chrono::system_clock::time_point(std::chrono::milliseconds((*json)["periodStart"].asInt64()));
        if (!(*json)["periodEnd"].isNull()) request.periodEnd = std::chrono::system_clock::time_point(std::chrono::milliseconds((*json)["periodEnd"].asInt64()));

        auto observationId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        marketInsightService_->updateMarketObservation(observationId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Market observation updated successfully";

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

} // namespace delala::presentation::controllers