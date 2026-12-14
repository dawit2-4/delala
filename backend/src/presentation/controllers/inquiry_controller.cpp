#include "inquiry_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

InquiryController::InquiryController(std::shared_ptr<application::services::InquiryService> inquiryService)
    : inquiryService_(inquiryService) {}

void InquiryController::createInquiry(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        application::CreateInquiryRequest request;
        request.propertyId = delala::domain::UUID((*json)["propertyId"].asString());
        request.message = (*json)["message"].asString();
        request.inquiryType = delala::domain::inquiryTypeFromString((*json)["inquiryType"].asString());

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

        auto response = inquiryService_->createInquiry(userId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["inquiry"]["id"] = response.id;
        result["inquiry"]["userId"] = response.userId;
        result["inquiry"]["propertyId"] = response.propertyId;
        result["inquiry"]["brokerId"] = response.brokerId;
        result["inquiry"]["message"] = response.message;
        result["inquiry"]["inquiryType"] = response.inquiryType;
        result["inquiry"]["status"] = response.status;
        result["inquiry"]["response"] = response.response.value_or("");
        result["inquiry"]["respondedAt"] = response.respondedAt ? std::to_string(response.respondedAt->time_since_epoch().count()) : "";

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
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void InquiryController::respondToInquiry(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        application::RespondInquiryRequest request;
        request.response = (*json)["response"].asString();

        // Get broker ID from auth filter attributes (set by AuthFilter)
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
        auto inquiryId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = inquiryService_->respondToInquiry(brokerId, inquiryId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["inquiry"]["id"] = response.id;
        result["inquiry"]["status"] = response.status;
        result["inquiry"]["response"] = response.response.value_or("");
        result["inquiry"]["respondedAt"] = response.respondedAt ? std::to_string(response.respondedAt->time_since_epoch().count()) : "";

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
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp);
    }
}

void InquiryController::getUserInquiries(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        auto response = inquiryService_->getUserInquiries(userId, page, limit);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& inquiry : response.data) {
            Json::Value inquiryJson;
            inquiryJson["id"] = inquiry.id;
            inquiryJson["userId"] = inquiry.userId;
            inquiryJson["propertyId"] = inquiry.propertyId;
            inquiryJson["brokerId"] = inquiry.brokerId;
            inquiryJson["message"] = inquiry.message;
            inquiryJson["inquiryType"] = inquiry.inquiryType;
            inquiryJson["status"] = inquiry.status;
            inquiryJson["response"] = inquiry.response.value_or("");
            inquiryJson["respondedAt"] = inquiry.respondedAt ? std::to_string(inquiry.respondedAt->time_since_epoch().count()) : "";
            dataArray.append(inquiryJson);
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

void InquiryController::getBrokerInquiries(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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
        auto brokerId = userOpt->id;

        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        auto response = inquiryService_->getBrokerInquiries(brokerId, page, limit);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& inquiry : response.data) {
            Json::Value inquiryJson;
            inquiryJson["id"] = inquiry.id;
            inquiryJson["userId"] = inquiry.userId;
            inquiryJson["propertyId"] = inquiry.propertyId;
            inquiryJson["brokerId"] = inquiry.brokerId;
            inquiryJson["message"] = inquiry.message;
            inquiryJson["inquiryType"] = inquiry.inquiryType;
            inquiryJson["status"] = inquiry.status;
            inquiryJson["response"] = inquiry.response.value_or("");
            inquiryJson["respondedAt"] = inquiry.respondedAt ? std::to_string(inquiry.respondedAt->time_since_epoch().count()) : "";
            dataArray.append(inquiryJson);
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

void InquiryController::getPropertyInquiries(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId) {
    try {
        auto propertyIdUuid = delala::domain::UUID(propertyId);

        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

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

        auto response = inquiryService_->getPropertyInquiries(propertyIdUuid, page, limit);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& inquiry : response.data) {
            Json::Value inquiryJson;
            inquiryJson["id"] = inquiry.id;
            inquiryJson["userId"] = inquiry.userId;
            inquiryJson["propertyId"] = inquiry.propertyId;
            inquiryJson["brokerId"] = inquiry.brokerId;
            inquiryJson["message"] = inquiry.message;
            inquiryJson["inquiryType"] = inquiry.inquiryType;
            inquiryJson["status"] = inquiry.status;
            inquiryJson["response"] = inquiry.response.value_or("");
            inquiryJson["respondedAt"] = inquiry.respondedAt ? std::to_string(inquiry.respondedAt->time_since_epoch().count()) : "";
            dataArray.append(inquiryJson);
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

void InquiryController::getInquiryById(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto inquiryId = delala::domain::UUID(id);
        auto responseOpt = inquiryService_->getInquiryById(inquiryId);

        if (!responseOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Inquiry not found"}
            });
            resp->setStatusCode(drogon::k404NotFound);
            callback(resp);
            return;
        }

        auto& response = *responseOpt;

        Json::Value result;
        result["success"] = true;
        result["inquiry"]["id"] = response.id;
        result["inquiry"]["userId"] = response.userId;
        result["inquiry"]["propertyId"] = response.propertyId;
        result["inquiry"]["brokerId"] = response.brokerId;
        result["inquiry"]["message"] = response.message;
        result["inquiry"]["inquiryType"] = response.inquiryType;
        result["inquiry"]["status"] = response.status;
        result["inquiry"]["response"] = response.response.value_or("");
        result["inquiry"]["respondedAt"] = response.respondedAt ? std::to_string(response.respondedAt->time_since_epoch().count()) : "";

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

void InquiryController::deleteInquiry(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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
        auto inquiryId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        inquiryService_->deleteInquiry(userId, inquiryId, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Inquiry deleted successfully";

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