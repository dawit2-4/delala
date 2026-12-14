#include "analytics_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

AnalyticsController::AnalyticsController(std::shared_ptr<application::services::AnalyticsService> analyticsService)
    : analyticsService_(analyticsService) {}

void AnalyticsController::getBrokerAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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
        auto brokerId = userOpt->id;

        std::chrono::system_clock::time_point start, end;
        if (req->getParameter("start")) {
            start = std::chrono::system_clock::time_point(std::chrono::milliseconds(std::stoll(req->getParameter("start"))));
        } else {
            start = std::chrono::system_clock::now() - std::chrono::hours(24 * 30);
        }
        if (req->getParameter("end")) {
            end = std::chrono::system_clock::time_point(std::chrono::milliseconds(std::stoll(req->getParameter("end"))));
        } else {
            end = std::chrono::system_clock::now();
        }

        auto response = analyticsService_->getBrokerAnalytics(brokerId, start, end);

        Json::Value result;
        result["success"] = true;
        result["analytics"]["brokerId"] = response.brokerId;
        result["analytics"]["totalProperties"] = response.totalProperties;
        result["analytics"]["activeProperties"] = response.activeProperties;
        result["analytics"]["totalViews"] = response.totalViews;
        result["analytics"]["totalInquiries"] = response.totalInquiries;
        result["analytics"]["totalContacts"] = response.totalContacts;
        result["analytics"]["totalFavorites"] = response.totalFavorites;

        Json::Value viewsByProperty(Json::objectValue);
        for (const auto& [propId, count] : response.viewsByProperty) {
            viewsByProperty[propId] = count;
        }
        result["analytics"]["viewsByProperty"] = viewsByProperty;

        Json::Value inquiriesByProperty(Json::objectValue);
        for (const auto& [propId, count] : response.inquiriesByProperty) {
            inquiriesByProperty[propId] = count;
        }
        result["analytics"]["inquiriesByProperty"] = inquiriesByProperty;

        Json::Value contactsByProperty(Json::objectValue);
        for (const auto& [propId, count] : response.contactsByProperty) {
            contactsByProperty[propId] = count;
        }
        result["analytics"]["contactsByProperty"] = contactsByProperty;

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

void AnalyticsController::getPropertyAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId) {
    try {
        auto propertyIdUuid = delala::domain::UUID(propertyId);

        std::chrono::system_clock::time_point start, end;
        if (req->getParameter("start")) {
            start = std::chrono::system_clock::time_point(std::chrono::milliseconds(std::stoll(req->getParameter("start"))));
        } else {
            start = std::chrono::system_clock::now() - std::chrono::hours(24 * 30);
        }
        if (req->getParameter("end")) {
            end = std::chrono::system_clock::time_point(std::chrono::milliseconds(std::stoll(req->getParameter("end"))));
        } else {
            end = std::chrono::system_clock::now();
        }

        auto response = analyticsService_->getPropertyAnalytics(propertyIdUuid, start, end);

        Json::Value result;
        result["success"] = true;
        result["analytics"]["propertyId"] = response.propertyId;
        result["analytics"]["title"] = response.title;
        result["analytics"]["totalViews"] = response.totalViews;
        result["analytics"]["uniqueViewers"] = response.uniqueViewers;
        result["analytics"]["totalInquiries"] = response.totalInquiries;
        result["analytics"]["totalContacts"] = response.totalContacts;

        Json::Value contactsByType(Json::objectValue);
        for (const auto& [type, count] : response.contactsByType) {
            contactsByType[type] = count;
        }
        result["analytics"]["contactsByType"] = contactsByType;

        Json::Value viewsOverTime(Json::objectValue);
        for (const auto& [date, count] : response.viewsOverTime) {
            viewsOverTime[date] = count;
        }
        result["analytics"]["viewsOverTime"] = viewsOverTime;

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

void AnalyticsController::getPlatformAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        // Admin only endpoint - role check done by RoleFilter

        std::chrono::system_clock::time_point start, end;
        if (req->getParameter("start")) {
            start = std::chrono::system_clock::time_point(std::chrono::milliseconds(std::stoll(req->getParameter("start"))));
        } else {
            start = std::chrono::system_clock::now() - std::chrono::hours(24 * 30);
        }
        if (req->getParameter("end")) {
            end = std::chrono::system_clock::time_point(std::chrono::milliseconds(std::stoll(req->getParameter("end"))));
        } else {
            end = std::chrono::system_clock::now();
        }

        auto response = analyticsService_->getPlatformAnalytics(start, end);

        Json::Value result;
        result["success"] = true;
        result["analytics"]["totalUsers"] = response.totalUsers;
        result["analytics"]["totalProperties"] = response.totalProperties;
        result["analytics"]["totalBrokers"] = response.totalBrokers;
        result["analytics"]["totalViews"] = response.totalViews;
        result["analytics"]["totalInquiries"] = response.totalInquiries;
        result["analytics"]["totalTransactions"] = response.totalTransactions;
        result["analytics"]["totalVolume"] = response.totalVolume;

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

void AnalyticsController::getTopProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 10;
        std::string metric = req->getParameter("metric") ? req->getParameter("metric") : "views";

        auto response = analyticsService_->getTopProperties(limit, metric);

        Json::Value result;
        result["success"] = true;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& prop : response) {
            Json::Value propJson;
            propJson["id"] = prop.id;
            propJson["title"] = prop.title;
            propJson["metricValue"] = prop.metricValue;
            dataArray.append(propJson);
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