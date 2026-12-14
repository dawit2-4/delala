#include "contact_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

ContactController::ContactController(std::shared_ptr<application::services::ContactService> contactService)
    : contactService_(contactService) {}

void ContactController::logContactEvent(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        application::LogContactEventRequest request;
        request.propertyId = delala::domain::UUID((*json)["propertyId"].asString());
        request.contactType = delala::domain::contactTypeFromString((*json)["contactType"].asString());

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = contactService_->logContactEvent(userId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["contactEvent"]["id"] = response.id;
        result["contactEvent"]["propertyId"] = response.propertyId;
        result["contactEvent"]["userId"] = response.userId;
        result["contactEvent"]["brokerId"] = response.brokerId;
        result["contactEvent"]["contactType"] = response.contactType;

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

void ContactController::getContactInfo(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId) {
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
        auto propertyIdUuid = delala::domain::UUID(propertyId);

        auto response = contactService_->getContactInfo(userId, propertyIdUuid);

        Json::Value result;
        result["success"] = true;
        result["contactInfo"]["propertyId"] = response.propertyId;
        result["contactInfo"]["brokerId"] = response.brokerId;
        result["contactInfo"]["brokerName"] = response.brokerName;
        result["contactInfo"]["phoneNumber"] = response.phoneNumber;
        result["contactInfo"]["contactType"] = response.contactType;
        result["contactInfo"]["isVerified"] = response.isVerified;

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

void ContactController::getBrokerContactEvents(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        auto response = contactService_->getBrokerContactEvents(brokerId, page, limit);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& event : response.data) {
            Json::Value eventJson;
            eventJson["id"] = event.id;
            eventJson["propertyId"] = event.propertyId;
            eventJson["userId"] = event.userId;
            eventJson["brokerId"] = event.brokerId;
            eventJson["contactType"] = event.contactType;
            dataArray.append(eventJson);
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

void ContactController::getContactAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        auto response = contactService_->getContactAnalytics(brokerId, start, end);

        Json::Value result;
        result["success"] = true;
        result["analytics"]["totalContacts"] = response.totalContacts;
        result["analytics"]["uniquePropertiesContacted"] = response.uniquePropertiesContacted;
        result["analytics"]["uniqueUsers"] = response.uniqueUsers;

        Json::Value byType(Json::objectValue);
        for (const auto& [type, count] : response.byType) {
            byType[type] = count;
        }
        result["analytics"]["byType"] = byType;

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

void ContactController::addDelalaContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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
        auto delalaId = userOpt->id;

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

        application::AddDelalaContactRequest request;
        request.contactType = delala::domain::contactTypeFromString((*json)["contactType"].asString());
        request.value = (*json)["value"].asString();

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = contactService_->addDelalaContact(delalaId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["contact"]["id"] = response.id;
        result["contact"]["delalaId"] = response.delalaId;
        result["contact"]["contactType"] = response.contactType;
        result["contact"]["value"] = response.value;
        result["contact"]["isPrimary"] = response.isPrimary;
        result["contact"]["isVerified"] = response.isVerified;

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        resp->setStatusCode(drogon::k201Created);
        callback(resp);
    } catch (const delala::domain::AuthorizationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k403Forbidden);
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

void ContactController::updateDelalaContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& contactId) {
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

        application::UpdateDelalaContactRequest request;
        if (!(*json)["contactType"].isNull()) request.contactType = delala::domain::contactTypeFromString((*json)["contactType"].asString());
        if (!(*json)["value"].isNull()) request.value = (*json)["value"].asString();
        if (!(*json)["isVerified"].isNull()) request.isVerified = (*json)["isVerified"].asBool();
        if (!(*json)["isPrimary"].isNull()) request.isPrimary = (*json)["isPrimary"].asBool();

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
        auto delalaId = userOpt->id;
        auto contactIdUuid = delala::domain::UUID(contactId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = contactService_->updateDelalaContact(delalaId, contactIdUuid, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["contact"]["id"] = response.id;
        result["contact"]["delalaId"] = response.delalaId;
        result["contact"]["contactType"] = response.contactType;
        result["contact"]["value"] = response.value;
        result["contact"]["isPrimary"] = response.isPrimary;
        result["contact"]["isVerified"] = response.isVerified;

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

void ContactController::deleteDelalaContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& contactId) {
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
        auto delalaId = userOpt->id;
        auto contactIdUuid = delala::domain::UUID(contactId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        contactService_->deleteDelalaContact(delalaId, contactIdUuid, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Contact deleted successfully";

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

void ContactController::setPrimaryContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& contactId) {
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
        auto delalaId = userOpt->id;
        auto contactIdUuid = delala::domain::UUID(contactId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        contactService_->setPrimaryContact(delalaId, contactIdUuid, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Primary contact updated successfully";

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