#pragma once

#include <drogon/HttpController.h>
#include <drogon/HttpTypes.h>
#include <json/json.h>
#include "../../application/services/property_service.hpp"
#include "../../application/dtos.hpp"

namespace delala::presentation::controllers {

class PropertyController : public drogon::HttpController<PropertyController> {
private:
    std::shared_ptr<application::services::PropertyService> propertyService_;

public:
    explicit PropertyController(std::shared_ptr<application::services::PropertyService> propertyService);

    METHOD_LIST_BEGIN
    // Public endpoints (no auth required)
    ADD_METHOD_TO(PropertyController::getProperties, "/api/properties", drogon::Get);
    ADD_METHOD_TO(PropertyController::getPropertyById, "/api/properties/{id}", drogon::Get);
    ADD_METHOD_TO(PropertyController::getFeaturedProperties, "/api/properties/featured", drogon::Get);
    ADD_METHOD_TO(PropertyController::getSimilarProperties, "/api/properties/{id}/similar", drogon::Get);
    ADD_METHOD_TO(PropertyController::incrementViews, "/api/properties/{id}/view", drogon::Post);

    // Protected endpoints (require auth)
    ADD_METHOD_TO(PropertyController::createProperty, "/api/properties", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(PropertyController::updateProperty, "/api/properties/{id}", drogon::Put, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(PropertyController::deleteProperty, "/api/properties/{id}", drogon::Delete, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(PropertyController::getBrokerProperties, "/api/properties/broker/me", drogon::Get, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(PropertyController::uploadMedia, "/api/properties/{id}/media", drogon::Post, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(PropertyController::deleteMedia, "/api/properties/{id}/media/{mediaId}", drogon::Delete, "delala::presentation::filters::AuthFilter");
    ADD_METHOD_TO(PropertyController::setPrimaryMedia, "/api/properties/{id}/media/{mediaId}/primary", drogon::Put, "delala::presentation::filters::AuthFilter");
    METHOD_LIST_END

    void createProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void updateProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void deleteProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void getPropertyById(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void getProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getBrokerProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getFeaturedProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback);
    void getSimilarProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void incrementViews(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void uploadMedia(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id);
    void deleteMedia(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id, const std::string& mediaId);
    void setPrimaryMedia(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id, const std::string& mediaId);
};

} // namespace delala::presentation::controllers