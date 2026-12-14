#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/inquiry_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class InquiryController : public drogon::HttpController<InquiryController> {
private:
    std::shared_ptr<application::services::InquiryService> inquiryService_;

public:
    explicit InquiryController(std::shared_ptr<application::services::InquiryService> inquiryService);

    METHOD_LIST_BEGIN
    // Protected endpoints (require auth)
    ADD_METHOD_TO(InquiryController::createInquiry, "/api/inquiries", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(InquiryController::getUserInquiries, "/api/inquiries/my", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(InquiryController::getBrokerInquiries, "/api/inquiries/broker/me", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(InquiryController::respondToInquiry, "/api/inquiries/{id}/respond", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(InquiryController::deleteInquiry, "/api/inquiries/{id}", drogon::Delete, "delala::presentation::filters::AuthFilter");

    // Public endpoints (property inquiries can be viewed by broker)
    ADD_METHOD_TO(InquiryController::getPropertyInquiries, "/api/properties/{propertyId}/inquiries", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(InquiryController::getInquiryById, "/api/inquiries/{id}", drogon::Get, "delala::presentation::filters::AuthFilter");
    METHOD_LIST_END

    void createInquiry(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void respondToInquiry(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void getUserInquiries(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getBrokerInquiries(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getPropertyInquiries(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& propertyId);
    void getInquiryById(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void deleteInquiry(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
};

} // namespace delala::presentation::controllers