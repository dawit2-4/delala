#include "property_controller.hpp"
#include <json/json.h>
#include <drogon/HttpResponse.h>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <boost/uuid/string_generator.hpp>

namespace delala::presentation::controllers {

PropertyController::PropertyController(std::shared_ptr<application::services::PropertyService> propertyService)
    : propertyService_(propertyService) {}

void PropertyController::createProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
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

        application::CreatePropertyRequest request;
        request.title = (*json)["title"].asString();
        if (!(*json)["description"].isNull()) request.description = (*json)["description"].asString();
        request.propertyType = delala::domain::propertyTypeFromString((*json)["propertyType"].asString());
        request.priceEtb = delala::domain::Money(
            (*json)["priceEtb"]["cents"].asInt64(),
            (*json)["priceEtb"]["currency"].asString()
        );
        if (!(*json)["location"].isNull()) request.location = (*json)["location"].asString();
        if (!(*json)["neighborhood"].isNull()) request.neighborhood = (*json)["neighborhood"].asString();
        request.city = (*json)["city"].asString();
        if (!(*json)["areaSqm"].isNull()) request.areaSqm = (*json)["areaSqm"].asInt();
        request.bedrooms = (*json)["bedrooms"].asInt();
        request.bathrooms = (*json)["bathrooms"].asInt();
        if (!(*json)["parkingSpaces"].isNull()) request.parkingSpaces = (*json)["parkingSpaces"].asInt();
        if (!(*json)["media"].isNull()) {
            request.media = std::vector<application::UploadMediaRequest>();
            for (const auto& m : (*json)["media"]) {
                application::UploadMediaRequest mediaReq;
                mediaReq.url = m["url"].asString();
                mediaReq.mediaType = delala::domain::mediaTypeFromString(m["mediaType"].asString());
                if (!m["cloudinaryPublicId"].isNull()) mediaReq.cloudinaryPublicId = m["cloudinaryPublicId"].asString();
                request.media->push_back(mediaReq);
            }
        }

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

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = propertyService_->createProperty(brokerId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["property"]["id"] = response.id;
        result["property"]["brokerId"] = response.brokerId;
        result["property"]["title"] = response.title;
        result["property"]["description"] = response.description;
        result["property"]["propertyType"] = response.propertyType;
        result["property"]["priceEtb"]["cents"] = static_cast<Json::Int64>(response.priceEtb.cents());
        result["property"]["priceEtb"]["currency"] = response.priceEtb.currency();
        result["property"]["location"] = response.location;
        result["property"]["neighborhood"] = response.neighborhood;
        result["property"]["city"] = response.city;
        result["property"]["areaSqm"] = response.areaSqm;
        result["property"]["bedrooms"] = response.bedrooms;
        result["property"]["bathrooms"] = response.bathrooms;
        result["property"]["parkingSpaces"] = response.parkingSpaces;
        result["property"]["status"] = response.status;
        result["property"]["isFeatured"] = response.isFeatured;
        result["property"]["views"] = response.views;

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
    } catch (const delala::domain::ValidationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k400BadRequest);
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

void PropertyController::updateProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        application::UpdatePropertyRequest request;
        if (!(*json)["title"].isNull()) request.title = (*json)["title"].asString();
        if (!(*json)["description"].isNull()) request.description = (*json)["description"].asString();
        if (!(*json)["propertyType"].isNull()) request.propertyType = delala::domain::propertyTypeFromString((*json)["propertyType"].asString());
        if (!(*json)["priceEtb"].isNull()) {
            request.priceEtb = delala::domain::Money(
                (*json)["priceEtb"]["cents"].asInt64(),
                (*json)["priceEtb"]["currency"].asString()
            );
        }
        if (!(*json)["location"].isNull()) request.location = (*json)["location"].asString();
        if (!(*json)["neighborhood"].isNull()) request.neighborhood = (*json)["neighborhood"].asString();
        if (!(*json)["city"].isNull()) request.city = (*json)["city"].asString();
        if (!(*json)["areaSqm"].isNull()) request.areaSqm = (*json)["areaSqm"].asInt();
        if (!(*json)["bedrooms"].isNull()) request.bedrooms = (*json)["bedrooms"].asInt();
        if (!(*json)["bathrooms"].isNull()) request.bathrooms = (*json)["bathrooms"].asInt();
        if (!(*json)["parkingSpaces"].isNull()) request.parkingSpaces = (*json)["parkingSpaces"].asInt();
        if (!(*json)["status"].isNull()) request.status = delala::domain::propertyStatusFromString((*json)["status"].asString());
        if (!(*json)["isFeatured"].isNull()) request.isFeatured = (*json)["isFeatured"].asBool();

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
        auto propertyId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = propertyService_->updateProperty(brokerId, propertyId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["property"]["id"] = response.id;
        result["property"]["brokerId"] = response.brokerId;
        result["property"]["title"] = response.title;
        result["property"]["description"] = response.description;
        result["property"]["propertyType"] = response.propertyType;
        result["property"]["priceEtb"]["cents"] = static_cast<Json::Int64>(response.priceEtb.cents());
        result["property"]["priceEtb"]["currency"] = response.priceEtb.currency();
        result["property"]["location"] = response.location;
        result["property"]["neighborhood"] = response.neighborhood;
        result["property"]["city"] = response.city;
        result["property"]["areaSqm"] = response.areaSqm;
        result["property"]["bedrooms"] = response.bedrooms;
        result["property"]["bathrooms"] = response.bathrooms;
        result["property"]["parkingSpaces"] = response.parkingSpaces;
        result["property"]["status"] = response.status;
        result["property"]["isFeatured"] = response.isFeatured;
        result["property"]["views"] = response.views;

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
    } catch (const delala::domain::ValidationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k400BadRequest);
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

void PropertyController::deleteProperty(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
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
        auto propertyId = delala::domain::UUID(id);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        propertyService_->deleteProperty(brokerId, propertyId, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Property deleted successfully";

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

void PropertyController::getPropertyById(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto propertyId = delala::domain::UUID(id);
        auto responseOpt = propertyService_->getPropertyById(propertyId);

        if (!responseOpt) {
            auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
                {"success", false},
                {"error", "Property not found"}
            });
            resp->setStatusCode(drogon::k404NotFound);
            callback(resp);
            return;
        }

        auto& response = *responseOpt;

        Json::Value result;
        result["success"] = true;
        result["property"]["id"] = response.id;
        result["property"]["brokerId"] = response.brokerId;
        result["property"]["title"] = response.title;
        result["property"]["description"] = response.description;
        result["property"]["propertyType"] = response.propertyType;
        result["property"]["priceEtb"]["cents"] = static_cast<Json::Int64>(response.priceEtb.cents());
        result["property"]["priceEtb"]["currency"] = response.priceEtb.currency();
        result["property"]["location"] = response.location;
        result["property"]["neighborhood"] = response.neighborhood;
        result["property"]["city"] = response.city;
        result["property"]["areaSqm"] = response.areaSqm;
        result["property"]["bedrooms"] = response.bedrooms;
        result["property"]["bathrooms"] = response.bathrooms;
        result["property"]["parkingSpaces"] = response.parkingSpaces;
        result["property"]["status"] = response.status;
        result["property"]["isFeatured"] = response.isFeatured;
        result["property"]["views"] = response.views;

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

void PropertyController::getProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        application::PropertyFilters filters;

        if (req->getParameter("q")) filters.q = req->getParameter("q");
        if (req->getParameter("propertyType")) filters.propertyType = delala::domain::propertyTypeFromString(req->getParameter("propertyType"));
        if (req->getParameter("minPrice")) filters.minPrice = delala::domain::Money(std::stoll(req->getParameter("minPrice")), "ETB");
        if (req->getParameter("maxPrice")) filters.maxPrice = delala::domain::Money(std::stoll(req->getParameter("maxPrice")), "ETB");
        if (req->getParameter("minBedrooms")) filters.minBedrooms = std::stoi(req->getParameter("minBedrooms"));
        if (req->getParameter("minBathrooms")) filters.minBathrooms = std::stoi(req->getParameter("minBathrooms"));
        if (req->getParameter("neighborhood")) filters.neighborhood = req->getParameter("neighborhood");
        if (req->getParameter("city")) filters.city = req->getParameter("city");
        if (req->getParameter("status")) filters.status = delala::domain::propertyStatusFromString(req->getParameter("status"));
        if (req->getParameter("featured")) filters.featured = req->getParameter("featured") == "true";
        if (req->getParameter("sort")) filters.sort = req->getParameter("sort");

        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

        auto response = propertyService_->getProperties(filters, page, limit);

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

void PropertyController::getBrokerProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr<>&)>&& callback) {
    try {
        application::PropertyFilters filters;

        if (req->getParameter("q")) filters.q = req->getParameter("q");
        if (req->getParameter("propertyType")) filters.propertyType = delala::domain::propertyTypeFromString(req->getParameter("propertyType"));
        if (req->getParameter("minPrice")) filters.minPrice = delala::domain::Money(std::stoll(req->getParameter("minPrice")), "ETB");
        if (req->getParameter("maxPrice")) filters.maxPrice = delala::domain::Money(std::stoll(req->getParameter("maxPrice")), "ETB");
        if (req->getParameter("minBedrooms")) filters.minBedrooms = std::stoi(req->getParameter("minBedrooms"));
        if (req->getParameter("minBathrooms")) filters.minBathrooms = std::stoi(req->getParameter("minBathrooms"));
        if (req->getParameter("neighborhood")) filters.neighborhood = req->getParameter("neighborhood");
        if (req->getParameter("city")) filters.city = req->getParameter("city");
        if (req->getParameter("status")) filters.status = delala::domain::propertyStatusFromString(req->getParameter("status"));
        if (req->getParameter("featured")) filters.featured = req->getParameter("featured") == "true";
        if (req->getParameter("sort")) filters.sort = req->getParameter("sort");

        int page = req->getParameter("page") ? std::stoi(req->getParameter("page")) : 1;
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 20;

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

        auto response = propertyService_->getBrokerProperties(brokerId, filters, page, limit);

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

void PropertyController::getFeaturedProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback) {
    try {
        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 10;

        auto response = propertyService_->getFeaturedProperties(limit);

        Json::Value result;
        result["success"] = true;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& prop : response) {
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

void PropertyController::getSimilarProperties(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto propertyId = delala::domain::UUID(id);

        // Get broker ID from auth filter attributes (set by AuthFilter) - optional for this endpoint
        auto userOpt = req->getAttribute<domain::User>("current_user");
        delala::domain::UUID brokerId;
        if (userOpt) {
            brokerId = userOpt->id;
        } else {
            // If no auth, try to get from JSON body
            auto json = req->getJsonObject();
            if (json && !(*json)["brokerId"].isNull()) {
                brokerId = delala::domain::UUID((*json)["brokerId"].asString());
            } else {
                // Generate a nil UUID or handle appropriately
                brokerId = delala::domain::UUID();
            }
        }

        int limit = req->getParameter("limit") ? std::stoi(req->getParameter("limit")) : 5;

        auto response = propertyService_->getSimilarProperties(propertyId, brokerId, limit);

        Json::Value result;
        result["success"] = true;

        Json::Value dataArray(Json::arrayValue);
        for (const auto& prop : response) {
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

void PropertyController::incrementViews(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
    try {
        auto propertyId = delala::domain::UUID(id);
        auto response = propertyService_->incrementViews(propertyId);

        Json::Value result;
        result["success"] = true;
        result["property"]["id"] = response.id;
        result["property"]["views"] = response.views;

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

void PropertyController::uploadMedia(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id) {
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

        application::UploadMediaRequest request;
        request.url = (*json)["url"].asString();
        request.mediaType = delala::domain::mediaTypeFromString((*json)["mediaType"].asString());
        if (!(*json)["cloudinaryPublicId"].isNull()) request.cloudinaryPublicId = (*json)["cloudinaryPublicId"].asString();

        auto propertyId = delala::domain::UUID(id);
        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        auto response = propertyService_->uploadMedia(propertyId, request, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["media"]["id"] = response.id;
        result["media"]["url"] = response.url;
        result["media"]["mediaType"] = response.mediaType;
        result["media"]["isPrimary"] = response.isPrimary;
        result["media"]["displayOrder"] = response.displayOrder;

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
    } catch (const delala::domain::ValidationException& e) {
        auto resp = drogon::HttpResponse::newHttpJsonResponse(Json::Value{
            {"success", false},
            {"error", e.what()}
        });
        resp->setStatusCode(drogon::k400BadRequest);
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

void PropertyController::deleteMedia(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id, const std::string& mediaId) {
    try {
        auto propertyId = delala::domain::UUID(id);
        auto mediaIdUuid = delala::domain::UUID(mediaId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        propertyService_->deleteMedia(propertyId, mediaIdUuid, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Media deleted successfully";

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

void PropertyController::setPrimaryMedia(const drogon::HttpRequestPtr& req, std::function<void(const drogon::HttpResponsePtr&)>&& callback, const std::string& id, const std::string& mediaId) {
    try {
        auto propertyId = delala::domain::UUID(id);
        auto mediaIdUuid = delala::domain::UUID(mediaId);

        std::string ipAddress = req->getPeerAddr().toIp();
        std::string userAgent = req->getHeader("User-Agent");

        propertyService_->setPrimaryMedia(propertyId, mediaIdUuid, ipAddress, userAgent);

        Json::Value result;
        result["success"] = true;
        result["message"] = "Primary media updated successfully";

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