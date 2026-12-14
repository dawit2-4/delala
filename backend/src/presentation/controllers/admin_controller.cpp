#include "admin_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

AdminController::AdminController(std::shared_ptr<application::services::AdminService> adminService)
    : adminService_(adminService) {}

void AdminController::getAllUsers(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        std::optional<delala::domain::UserRole> role;
        if (req->getParameter("role")) {
            role = delala::domain::userRoleFromString(req->getParameter("role"));
        }

        auto response = adminService_->getAllUsers(page, limit, role);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& user : response.data) {
            Json::Value userJson;
            userJson["id"] = user.id;
            userJson["fullName"] = user.fullName;
            userJson["phoneNumber"] = user.phoneNumber;
            userJson["email"] = user.email;
            userJson["role"] = user.role;
            userJson["isActive"] = user.isActive;
            dataArray.append(userJson);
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

void AdminController::updateUserRole(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        auto role = delala::domain::userRoleFromString((*json)["role"].asString());
        auto userId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = adminService_->updateUserRole(userId, role, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["user"]["id"] = response.id;
        result["user"]["fullName"] = response.fullName;
        result["user"]["phoneNumber"] = response.phoneNumber;
        result["user"]["email"] = response.email;
        result["user"]["role"] = response.role;
        result["user"]["isActive"] = response.isActive;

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

void AdminController::deactivateUser(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto userId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        adminService_->deactivateUser(userId, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "User deactivated successfully";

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

void AdminController::activateUser(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto userId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        adminService_->activateUser(userId, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "User activated successfully";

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

void AdminController::getAllProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        std::optional<delala::domain::PropertyStatus> status;
        if (req->getParameter("status")) {
            status = delala::domain::propertyStatusFromString(req->getParameter("status"));
        }

        auto response = adminService_->getAllProperties(page, limit, status);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& prop : response.data) {
            Json::Value propJson;
            propJson["id"] = prop.id;
            propJson["brokerId"] = prop.brokerId;
            propJson["title"] = prop.title;
            propJson["description"] = prop.description;
            propJson["propertyType"] = prop.propertyType;
            propJson["priceEtb"]["cents"] = static_cast<Json::Int64>(prop.priceEtb.cents());
            propJson["priceEtb"]["currency"] = prop.priceEtb.currency();
            propJson["location"] = prop.location;
            propJson["neighborhood"] = prop.neighborhood;
            propJson["city"] = prop.city;
            propJson["areaSqm"] = prop.areaSqm;
            propJson["bedrooms"] = prop.bedrooms;
            propJson["bathrooms"] = prop.bathrooms;
            propJson["parkingSpaces"] = prop.parkingSpaces;
            propJson["status"] = prop.status;
            propJson["isFeatured"] = prop.isFeatured;
            propJson["views"] = prop.views;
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

void AdminController::featureProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        bool featured = (*json)["featured"].asBool();
        auto propertyId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        adminService_->featureProperty(propertyId, featured, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = featured ? "Property featured successfully" : "Property unfeatured successfully";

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

void AdminController::deleteProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto propertyId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        adminService_->deleteProperty(propertyId, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Property deleted successfully";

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

void AdminController::getAllTransactions(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        std::optional<delala::domain::TransactionStatus> status;
        if (req->getParameter("status")) {
            status = delala::domain::transactionStatusFromString(req->getParameter("status"));
        }

        auto response = adminService_->getAllTransactions(page, limit, status);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& txn : response.data) {
            Json::Value txnJson;
            txnJson["id"] = txn.id;
            txnJson["propertyId"] = txn.propertyId;
            txnJson["buyerId"] = txn.buyerId;
            txnJson["sellerId"] = txn.sellerId;
            txnJson["brokerId"] = txn.brokerId;
            txnJson["amount"]["cents"] = static_cast<Json::Int64>(txn.amount.cents());
            txnJson["amount"]["currency"] = txn.amount.currency();
            txnJson["status"] = txn.status;
            txnJson["transactionType"] = txn.transactionType;
            txnJson["reference"] = txn.reference;
            txnJson["description"] = txn.description;
            dataArray.append(txnJson);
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

void AdminController::updateTransactionStatus(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        auto status = delala::domain::transactionStatusFromString((*json)["status"].asString());
        auto transactionId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = adminService_->updateTransactionStatus(transactionId, status, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["transaction"]["id"] = response.id;
        result["transaction"]["status"] = response.status;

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

void AdminController::getPlatformStats(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        auto response = adminService_->getPlatformStats();

        Json::Value result;
        result["success"] = true;
        result["stats"]["totalUsers"] = response.totalUsers;
        result["stats"]["totalBrokers"] = response.totalBrokers;
        result["stats"]["totalProperties"] = response.totalProperties;
        result["stats"]["totalTransactions"] = response.totalTransactions;
        result["stats"]["totalVolume"] = response.totalVolume;
        result["stats"]["activeUsers"] = response.activeUsers;
        result["stats"]["newUsersThisMonth"] = response.newUsersThisMonth;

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

void AdminController::getAuditLogs(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        std::optional<std::string> action;
        if (req->getParameter("action")) {
            action = req->getParameter("action");
        }

        std::optional<delala::domain::UUID> userId;
        if (req->getParameter("userId")) {
            userId = delala::domain::UUID(req->getParameter("userId"));
        }

        auto response = adminService_->getAuditLogs(page, limit, action, userId);

        Json::Value result;
        result["success"] = true;
        result["page"] = response.page;
        result["limit"] = response.limit;
        result["total"] = static_cast<Json::Int64>(response.total);
        result["totalPages"] = response.totalPages;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& log : response.data) {
            Json::Value logJson;
            logJson["id"] = log.id;
            logJson["userId"] = log.userId;
            logJson["action"] = log.action;
            logJson["entityType"] = log.entityType;
            logJson["entityId"] = log.entityId;
            logJson["oldValues"] = log.oldValues.value_or("");
            logJson["newValues"] = log.newValues.value_or("");
            logJson["ipAddress"] = log.ipAddress;
            logJson["userAgent"] = log.userAgent;
            dataArray.append(logJson);
        }
        result["data"] = dataArray.

        auto resp = drogon::HttpResponse::newHttpJsonResponse(result);
        callback(resp);
    } catch (const std::exception& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", "Internal server error"}
        });
        resp->setStatusCode(drogon::k500InternalServerError);
        callback(resp).
    }
}

} // namespace delala::presentation::controllers