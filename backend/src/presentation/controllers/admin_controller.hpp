#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/admin_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class AdminController : public drogon::HttpController<AdminController> {
private:
    std::shared_ptr<application::services::AdminService> adminService_;

public:
    explicit AdminController(std::shared_ptr<application::services::AdminService> adminService);

    METHOD_LIST_BEGIN
    // All admin endpoints require SUPER_ADMIN role
    ADD_METHOD_TO(AdminController::getAllUsers, "/api/admin/users", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::updateUserRole, "/api/admin/users/{id}/role", drogon::Put, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::deactivateUser, "/api/admin/users/{id}/deactivate", drogon::Post, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::activateUser, "/api/admin/users/{id}/activate", drogon::Post, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::getAllProperties, "/api/admin/properties", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::featureProperty, "/api/admin/properties/{id}/feature", drogon::Put, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::deleteProperty, "/api/admin/properties/{id}", drogon::Delete, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::getAllTransactions, "/api/admin/transactions", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::updateTransactionStatus, "/api/admin/transactions/{id}/status", drogon::Put, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::getPlatformStats, "/api/admin/stats", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(AdminController::getAuditLogs, "/api/admin/audit-logs", drogon::Get, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    METHOD_LIST_END

    void getAllUsers(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void updateUserRole(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void deactivateUser(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void activateUser(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void getAllProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void featureProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void deleteProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void getAllTransactions(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void updateTransactionStatus(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void getPlatformStats(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getAuditLogs(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
};

} // namespace delala::presentation::controllers