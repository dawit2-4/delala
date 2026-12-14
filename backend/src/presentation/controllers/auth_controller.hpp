#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/auth_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class AuthController : public drogon::HttpController<AuthController> {
private:
    std::shared_ptr<application::services::AuthService> authService_;

public:
    explicit AuthController(std::shared_ptr<application::services::AuthService> authService);

    METHOD_LIST_BEGIN
    // Public endpoints (no auth required)
    ADD_METHOD_TO(AuthController::login, "/api/auth/login", drogon::Post);
    ADD_METHOD_TO(AuthController::refreshToken, "/api/auth/refresh", drogon::Post);
    ADD_METHOD_TO(AuthController::registerUser, "/api/auth/register", drogon::Post);
    ADD_METHOD_TO(AuthController::forgotPassword, "/api/auth/forgot-password", drogon::Post);
    ADD_METHOD_TO(AuthController::resetPassword, "/api/auth/reset-password", drogon::Post);
    ADD_METHOD_TO(AuthController::verifyEmail, "/api/auth/verify-email", drogon::Post);
    ADD_METHOD_TO(AuthController::resendVerification, "/api/auth/resend-verification", drogon::Post);

    // Protected endpoints (require auth)
    ADD_METHOD_TO(AuthController::getCurrentUser, "/api/auth/me", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(AuthController::changePassword, "/api/auth/change-password", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(AuthController::logout, "/api/auth/logout", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(AuthController::deleteAccount, "/api/auth/delete-account", drogon::Delete, "delala::presentation::filters::AuthFilter");
    METHOD_LIST_END

    // Public endpoints
    void login(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void refreshToken(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void registerUser(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void forgotPassword(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void resetPassword(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void verifyEmail(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void resendVerification(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);

    // Protected endpoints
    void getCurrentUser(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void changePassword(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void logout(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void deleteAccount(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
};

} // namespace delala::presentation::controllers