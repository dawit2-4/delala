#include "property_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>
#include <algorithm>

namespace delala::application::services {

PropertyService::PropertyService(std::shared_ptr<IPropertyRepository> propertyRepository,
                                 std::shared_ptr<IPropertyMediaRepository> mediaRepository,
                                 std::shared_ptr<IUserRepository> userRepository,
                                 std::shared_ptr<ICloudinaryService> cloudinaryService,
                                 std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : propertyRepository_(propertyRepository), mediaRepository_(mediaRepository), userRepository_(userRepository),
      cloudinaryService_(cloudinaryService), auditLogRepository_(auditLogRepository) {}

void PropertyService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                               const std::string& entityType, const std::optional<domain::UUID>& entityId,
                               const std::string& ipAddress, const std::string& userAgent) {
    domain::AuditLog log;
    log.id = domain::UUID(boost::uuids::random_generator()());
    log.userId = userId;
    log.action = action;
    log.entityType = entityType;
    log.entityId = entityId;
    log.ipAddress = ipAddress;
    log.userAgent = userAgent;
    log.createdAt = std::chrono::system_clock::now();
    auditLogRepository_->save(log);
}

void PropertyService::validateBrokerAccess(const domain::UUID& brokerId, const domain::UUID& propertyId) {
    auto propOpt = propertyRepository_->findById(propertyId);
    if (!propOpt) {
        throw domain::NotFoundException("Property not found");
    }
    if (propOpt->brokerId != brokerId) {
        throw domain::AuthorizationException("Not authorized to access this property");
    }
}

PropertyResponse PropertyService::createProperty(const domain::UUID& brokerId, const CreatePropertyRequest& request,
                                                  const std::string& ipAddress, const std::string& userAgent) {
    // Verify broker exists and is a DELALA
    auto brokerOpt = userRepository_->findById(brokerId);
    if (!brokerOpt || brokerOpt->role != domain::UserRole::DELALA) {
        throw domain::AuthorizationException("Only brokers can create properties");
    }

    domain::Property property;
    property.id = domain::UUID(boost::uuids::random_generator()());
    property.brokerId = brokerId;
    property.title = request.title;
    property.description = request.description.value_or("");
    property.propertyType = request.propertyType;
    property.priceEtb = request.priceEtb.cents();
    property.currency = request.priceEtb.currency();
    property.location = request.location.value_or("");
    property.neighborhood = request.neighborhood.value_or("");
    property.city = request.city;
    property.areaSqm = request.areaSqm.value_or(0);
    property.bedrooms = request.bedrooms;
    property.bathrooms = request.bathrooms;
    property.parkingSpaces = request.parkingSpaces.value_or(0);
    property.status = domain::PropertyStatus::AVAILABLE;
    property.isFeatured = false;
    property.createdAt = std::chrono::system_clock::now();
    property.updatedAt = property.createdAt;

    auto savedProperty = propertyRepository_->save(property);

    // Upload media if provided
    if (request.media && !request.media->empty()) {
        for (size_t i = 0; i < request.media->size(); ++i) {
            const auto& mediaReq = (*request.media)[i];
            domain::PropertyMedia media;
            media.id = domain::UUID(boost::uuids::random_generator()());
            media.propertyId = savedProperty.id;
            media.url = mediaReq.url;
            media.mediaType = mediaReq.mediaType;
            media.isPrimary = (i == 0); // First media is primary
            media.displayOrder = static_cast<int>(i);
            media.cloudinaryPublicId = mediaReq.cloudinaryPublicId.value_or("");
            media.createdAt = std::chrono::system_clock::now();
            mediaRepository_->save(media);
        }
    }

    logAudit(brokerId, "PROPERTY_CREATED", "Property", savedProperty.id, ipAddress, userAgent);

    // Build response with media
    PropertyResponse response;
    response.id = savedProperty.id.toString();
    response.brokerId = savedProperty.brokerId.toString();
    response.title = savedProperty.title;
    response.description = savedProperty.description;
    response.propertyType = domain::toString(savedProperty.propertyType);
    response.priceEtb = domain::Money(savedProperty.priceEtb, savedProperty.currency);
    response.location = savedProperty.location;
    response.neighborhood = savedProperty.neighborhood;
    response.city = savedProperty.city;
    response.areaSqm = savedProperty.areaSqm;
    response.bedrooms = savedProperty.bedrooms;
    response.bathrooms = savedProperty.bathrooms;
    response.parkingSpaces = savedProperty.parkingSpaces;
    response.status = domain::toString(savedProperty.status);
    response.isFeatured = savedProperty.isFeatured;
    response.views = 0;
    response.createdAt = savedProperty.createdAt;
    response.updatedAt = savedProperty.updatedAt;

    auto mediaList = mediaRepository_->findByPropertyId(savedProperty.id);
    for (const auto& m : mediaList) {
        response.media.push_back(MediaResponse{
            .id = m.id.toString(),
            .url = m.url,
            .mediaType = domain::toString(m.mediaType),
            .isPrimary = m.isPrimary,
            .displayOrder = m.displayOrder
        });
    }

    return response;
}

PropertyResponse PropertyService::updateProperty(const domain::UUID& brokerId, const domain::UUID& propertyId,
                                                  const UpdatePropertyRequest& request,
                                                  const std::string& ipAddress, const std::string& userAgent) {
    validateBrokerAccess(brokerId, propertyId);

    auto propOpt = propertyRepository_->findById(propertyId);
    if (!propOpt) {
        throw domain::NotFoundException("Property not found");
    }

    auto property = *propOpt;

    // Store old values for audit
    std::string oldValues = "title:" + property.title + ",price:" + std::to_string(property.priceEtb) +
                           ",status:" + domain::toString(property.status);

    if (request.title) property.title = *request.title;
    if (request.description) property.description = *request.description;
    if (request.propertyType) property.propertyType = *request.propertyType;
    if (request.priceEtb) {
        property.priceEtb = request.priceEtb->cents();
        property.currency = request.priceEtb->currency();
    }
    if (request.location) property.location = *request.location;
    if (request.neighborhood) property.neighborhood = *request.neighborhood;
    if (request.city) property.city = *request.city;
    if (request.areaSqm) property.areaSqm = *request.areaSqm;
    if (request.bedrooms) property.bedrooms = *request.bedrooms;
    if (request.bathrooms) property.bathrooms = *request.bathrooms;
    if (request.parkingSpaces) property.parkingSpaces = *request.parkingSpaces;
    if (request.status) property.status = *request.status;
    if (request.isFeatured) property.isFeatured = *request.isFeatured;

    property.updatedAt = std::chrono::system_clock::now();
    propertyRepository_->update(property);

    std::string newValues = "title:" + property.title + ",price:" + std::to_string(property.priceEtb) +
                           ",status:" + domain::toString(property.status);

    logAudit(brokerId, "PROPERTY_UPDATED", "Property", propertyId, ipAddress, userAgent);

    // Build response
    PropertyResponse response;
    response.id = property.id.toString();
    response.brokerId = property.brokerId.toString();
    response.title = property.title;
    response.description = property.description;
    response.propertyType = domain::toString(property.propertyType);
    response.priceEtb = domain::Money(property.priceEtb, property.currency);
    response.location = property.location;
    response.neighborhood = property.neighborhood;
    response.city = property.city;
    response.areaSqm = property.areaSqm;
    response.bedrooms = property.bedrooms;
    response.bathrooms = property.bathrooms;
    response.parkingSpaces = property.parkingSpaces;
    response.status = domain::toString(property.status);
    response.isFeatured = property.isFeatured;
    response.views = 0; // Would need to fetch actual views
    response.createdAt = property.createdAt;
    response.updatedAt = property.updatedAt;

    auto mediaList = mediaRepository_->findByPropertyId(property.id);
    for (const auto& m : mediaList) {
        response.media.push_back(MediaResponse{
            .id = m.id.toString(),
            .url = m.url,
            .mediaType = domain::toString(m.mediaType),
            .isPrimary = m.isPrimary,
            .displayOrder = m.displayOrder
        });
    }

    return response;
}

void PropertyService::deleteProperty(const domain::UUID& brokerId, const domain::UUID& propertyId,
                                      const std::string& ipAddress, const std::string& userAgent) {
    validateBrokerAccess(brokerId, propertyId);

    // Delete media first (and from Cloudinary)
    auto mediaList = mediaRepository_->findByPropertyId(propertyId);
    for (const auto& media : mediaList) {
        if (!media.cloudinaryPublicId.empty()) {
            cloudinaryService_->deleteResource(media.cloudinaryPublicId, domain::toString(media.mediaType));
        }
    }
    mediaRepository_->deleteByPropertyId(propertyId);

    propertyRepository_->deleteById(propertyId);

    logAudit(brokerId, "PROPERTY_DELETED", "Property", propertyId, ipAddress, userAgent);
}

std::optional<PropertyResponse> PropertyService::getPropertyById(const domain::UUID& id) {
    auto propOpt = propertyRepository_->findById(id);
    if (!propOpt) return std::nullopt;

    auto& property = *propOpt;
    propertyRepository_->incrementViews(id);

    PropertyResponse response;
    response.id = property.id.toString();
    response.brokerId = property.brokerId.toString();
    response.title = property.title;
    response.description = property.description;
    response.propertyType = domain::toString(property.propertyType);
    response.priceEtb = domain::Money(property.priceEtb, property.currency);
    response.location = property.location;
    response.neighborhood = property.neighborhood;
    response.city = property.city;
    response.areaSqm = property.areaSqm;
    response.bedrooms = property.bedrooms;
    response.bathrooms = property.bathrooms;
    response.parkingSpaces = property.parkingSpaces;
    response.status = domain::toString(property.status);
    response.isFeatured = property.isFeatured;
    response.views = 0; // Would need to add views field to entity
    response.createdAt = property.createdAt;
    response.updatedAt = property.updatedAt;

    auto mediaList = mediaRepository_->findByPropertyId(property.id);
    for (const auto& m : mediaList) {
        response.media.push_back(MediaResponse{
            .id = m.id.toString(),
            .url = m.url,
            .mediaType = domain::toString(m.mediaType),
            .isPrimary = m.isPrimary,
            .displayOrder = m.displayOrder
        });
    }

    return response;
}

PaginatedResponse<PropertyResponse> PropertyService::getProperties(const PropertyFilters& filters, int page, int limit) {
    int offset = (page - 1) * limit;
    auto properties = propertyRepository_->findAll(filters, limit, offset);
    int64_t total = propertyRepository_->count(filters);

    std::vector<PropertyResponse> responses;
    for (const auto& property : properties) {
        PropertyResponse resp;
        resp.id = property.id.toString();
        resp.brokerId = property.brokerId.toString();
        resp.title = property.title;
        resp.description = property.description;
        resp.propertyType = domain::toString(property.propertyType);
        resp.priceEtb = domain::Money(property.priceEtb, property.currency);
        resp.location = property.location;
        resp.neighborhood = property.neighborhood;
        resp.city = property.city;
        resp.areaSqm = property.areaSqm;
        resp.bedrooms = property.bedrooms;
        resp.bathrooms = property.bathrooms;
        resp.parkingSpaces = property.parkingSpaces;
        resp.status = domain::toString(property.status);
        resp.isFeatured = property.isFeatured;
        resp.views = 0;
        resp.createdAt = property.createdAt;
        resp.updatedAt = property.updatedAt;

        auto mediaList = mediaRepository_->findByPropertyId(property.id);
        for (const auto& m : mediaList) {
            resp.media.push_back(MediaResponse{
                .id = m.id.toString(),
                .url = m.url,
                .mediaType = domain::toString(m.mediaType),
                .isPrimary = m.isPrimary,
                .displayOrder = m.displayOrder
            });
        }
        responses.push_back(resp);
    }

    PaginatedResponse<PropertyResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

PaginatedResponse<PropertyResponse> PropertyService::getBrokerProperties(const domain::UUID& brokerId,
                                                                          const PropertyFilters& filters, int page, int limit) {
    int offset = (page - 1) * limit;
    auto properties = propertyRepository_->findByBrokerId(brokerId, filters, limit, offset);
    int64_t total = propertyRepository_->countByBrokerId(brokerId, filters);

    std::vector<PropertyResponse> responses;
    for (const auto& property : properties) {
        PropertyResponse resp;
        resp.id = property.id.toString();
        resp.brokerId = property.brokerId.toString();
        resp.title = property.title;
        resp.description = property.description;
        resp.propertyType = domain::toString(property.propertyType);
        resp.priceEtb = domain::Money(property.priceEtb, property.currency);
        resp.location = property.location;
        resp.neighborhood = property.neighborhood;
        resp.city = property.city;
        resp.areaSqm = property.areaSqm;
        resp.bedrooms = property.bedrooms;
        resp.bathrooms = property.bathrooms;
        resp.parkingSpaces = property.parkingSpaces;
        resp.status = domain::toString(property.status);
        resp.isFeatured = property.isFeatured;
        resp.views = 0;
        resp.createdAt = property.createdAt;
        resp.updatedAt = property.updatedAt;

        auto mediaList = mediaRepository_->findByPropertyId(property.id);
        for (const auto& m : mediaList) {
            resp.media.push_back(MediaResponse{
                .id = m.id.toString(),
                .url = m.url,
                .mediaType = domain::toString(m.mediaType),
                .isPrimary = m.isPrimary,
                .displayOrder = m.displayOrder
            });
        }
        responses.push_back(resp);
    }

    PaginatedResponse<PropertyResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

std::vector<PropertyResponse> PropertyService::getFeaturedProperties(int limit) {
    auto properties = propertyRepository_->findFeatured(limit);

    std::vector<PropertyResponse> responses;
    for (const auto& property : properties) {
        PropertyResponse resp;
        resp.id = property.id.toString();
        resp.brokerId = property.brokerId.toString();
        resp.title = property.title;
        resp.description = property.description;
        resp.propertyType = domain::toString(property.propertyType);
        resp.priceEtb = domain::Money(property.priceEtb, property.currency);
        resp.location = property.location;
        resp.neighborhood = property.neighborhood;
        resp.city = property.city;
        resp.areaSqm = property.areaSqm;
        resp.bedrooms = property.bedrooms;
        resp.bathrooms = property.bathrooms;
        resp.parkingSpaces = property.parkingSpaces;
        resp.status = domain::toString(property.status);
        resp.isFeatured = property.isFeatured;
        resp.views = 0;
        resp.createdAt = property.createdAt;
        resp.updatedAt = property.updatedAt;

        auto mediaList = mediaRepository_->findByPropertyId(property.id);
        for (const auto& m : mediaList) {
            resp.media.push_back(MediaResponse{
                .id = m.id.toString(),
                .url = m.url,
                .mediaType = domain::toString(m.mediaType),
                .isPrimary = m.isPrimary,
                .displayOrder = m.displayOrder
            });
        }
        responses.push_back(resp);
    }

    return responses;
}

std::vector<PropertyResponse> PropertyService::getSimilarProperties(const domain::UUID& propertyId, const domain::UUID& brokerId, int limit) {
    auto properties = propertyRepository_->findSimilar(propertyId, brokerId, limit);

    std::vector<PropertyResponse> responses;
    for (const auto& property : properties) {
        PropertyResponse resp;
        resp.id = property.id.toString();
        resp.brokerId = property.brokerId.toString();
        resp.title = property.title;
        resp.description = property.description;
        resp.propertyType = domain::toString(property.propertyType);
        resp.priceEtb = domain::Money(property.priceEtb, property.currency);
        resp.location = property.location;
        resp.neighborhood = property.neighborhood;
        resp.city = property.city;
        resp.areaSqm = property.areaSqm;
        resp.bedrooms = property.bedrooms;
        resp.bathrooms = property.bathrooms;
        resp.parkingSpaces = property.parkingSpaces;
        resp.status = domain::toString(property.status);
        resp.isFeatured = property.isFeatured;
        resp.views = 0;
        resp.createdAt = property.createdAt;
        resp.updatedAt = property.updatedAt;

        auto mediaList = mediaRepository_->findByPropertyId(property.id);
        for (const auto& m : mediaList) {
            resp.media.push_back(MediaResponse{
                .id = m.id.toString(),
                .url = m.url,
                .mediaType = domain::toString(m.mediaType),
                .isPrimary = m.isPrimary,
                .displayOrder = m.displayOrder
            });
        }
        responses.push_back(resp);
    }

    return responses;
}

PropertyResponse PropertyService::incrementViews(const domain::UUID& id) {
    propertyRepository_->incrementViews(id);
    return getPropertyById(id).value();
}

MediaResponse PropertyService::uploadMedia(const domain::UUID& propertyId, const UploadMediaRequest& request,
                                            const std::string& ipAddress, const std::string& userAgent) {
    auto propOpt = propertyRepository_->findById(propertyId);
    if (!propOpt) {
        throw domain::NotFoundException("Property not found");
    }

    // Check media count limit
    int currentCount = mediaRepository_->countByPropertyId(propertyId);
    if (currentCount >= 20) {
        throw domain::ValidationException("Maximum 20 media items per property");
    }

    domain::PropertyMedia media;
    media.id = domain::UUID(boost::uuids::random_generator()());
    media.propertyId = propertyId;
    media.url = request.url;
    media.mediaType = request.mediaType;
    media.isPrimary = false;
    media.displayOrder = currentCount;
    media.cloudinaryPublicId = request.cloudinaryPublicId.value_or("");
    media.createdAt = std::chrono::system_clock::now();

    auto savedMedia = mediaRepository_->save(media);

    logAudit(std::nullopt, "MEDIA_UPLOADED", "PropertyMedia", savedMedia.id, ipAddress, userAgent);

    MediaResponse response;
    response.id = savedMedia.id.toString();
    response.url = savedMedia.url;
    response.mediaType = domain::toString(savedMedia.mediaType);
    response.isPrimary = savedMedia.isPrimary;
    response.displayOrder = savedMedia.displayOrder;
    return response;
}

void PropertyService::deleteMedia(const domain::UUID& propertyId, const domain::UUID& mediaId,
                                   const std::string& ipAddress, const std::string& userAgent) {
    auto mediaOpt = mediaRepository_->findById(mediaId);
    if (!mediaOpt || mediaOpt->propertyId != propertyId) {
        throw domain::NotFoundException("Media not found");
    }

    if (!mediaOpt->cloudinaryPublicId.empty()) {
        cloudinaryService_->deleteResource(mediaOpt->cloudinaryPublicId, domain::toString(mediaOpt->mediaType));
    }

    mediaRepository_->deleteById(mediaId);

    logAudit(std::nullopt, "MEDIA_DELETED", "PropertyMedia", mediaId, ipAddress, userAgent);
}

void PropertyService::setPrimaryMedia(const domain::UUID& propertyId, const domain::UUID& mediaId,
                                       const std::string& ipAddress, const std::string& userAgent) {
    auto mediaOpt = mediaRepository_->findById(mediaId);
    if (!mediaOpt || mediaOpt->propertyId != propertyId) {
        throw domain::NotFoundException("Media not found");
    }

    mediaRepository_->setPrimary(propertyId, mediaId);

    logAudit(std::nullopt, "MEDIA_SET_PRIMARY", "PropertyMedia", mediaId, ipAddress, userAgent);
}

} // namespace delala::application::services