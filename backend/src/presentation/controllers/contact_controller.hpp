#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/contact_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class ContactController : public drogon::HttpController<ContactController> {
private:
    std::shared_ptr<application::services::ContactService> contactService_;

public:
    explicit ContactController(std::shared_ptr<application::services::ContactService> contactService);

    METHOD_LIST_BEGIN
    // Protected endpoints (require auth)
    ADD_METHOD_TO(ContactController::logContactEvent, "/api/contacts/events", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(ContactController::getContactInfo, "/api/properties/{propertyId}/contact", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(ContactController::getBrokerContactEvents, "/api/contacts/events/broker/me", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(ContactController::getContactAnalytics, "/api/contacts/analytics", drogon::Get, "delala::presentation::filters::AuthFilter");

    // DELALA contact management (require DELALA role)
    ADD_METHOD_TO(ContactController::addDelalaContact, "/api/delala/contacts", drogon::Post, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(ContactController::updateDelalaContact, "/api/delala/contacts/{contactId}", drogon::Put, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(ContactController::deleteDelalaContact, "/api/delala/contacts/{contactId}", drogon::Delete, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    ADD_METHOD_TO(ContactController::setPrimaryContact, "/api/delala/contacts/{contactId}/primary", drogon::Put, "delala::presentation::filters::AuthFilter", "delala::presentation::filters::RoleFilter");
    METHOD_LIST_END

    void logContactEvent(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getContactInfo(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId);
    void getBrokerContactEvents(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getContactAnalytics(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void addDelalaContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void updateDelalaContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& contactId);
    void deleteDelalaContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& contactId);
    void setPrimaryContact(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& contactId);
};

} // namespace delala::presentation::controllers