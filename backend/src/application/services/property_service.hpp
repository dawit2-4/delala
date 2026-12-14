#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../dtos.hpp"
#include "../service_interfaces.hpp"
#include "../../domain/entities.hpp"
#include "../../domain/value_objects.hpp"
#include "../../domain/enums.hpp"

namespace delala::application::services {

class PropertyService : public IPropertyService {
private:
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IPropertyMediaRepository> mediaRepository_;
    std::shared_ptr<IUserRepository> userRepository_;
    std::shared_ptr<ICloudinaryService> cloudinaryService_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

    void validateBrokerAccess(const domain::UUID& brokerId, const domain::UUID& propertyId);

public:
    PropertyService(std::shared_ptr<IPropertyRepository> propertyRepository,
                    std::shared_ptr<IPropertyMediaRepository> mediaRepository,
                    std::shared_ptr<IUserRepository> userRepository,
                    std::shared_ptr<ICloudinaryService> cloudinaryService,
                    std::shared_ptr<IAuditLogRepository> auditLogRepository);

    PropertyResponse createProperty(const domain::UUID& brokerId, const CreatePropertyRequest& request,
                                     const std::string& ipAddress, const std::string& userAgent) override;
    PropertyResponse updateProperty(const domain::UUID& brokerId, const domain::UUID& propertyId,
                                     const UpdatePropertyRequest& request,
                                     const std::string& ipAddress, const std::string& userAgent) override;
    void deleteProperty(const domain::UUID& brokerId, const domain::UUID& propertyId,
                         const std::string& ipAddress, const std::string& userAgent) override;
    std::optional<PropertyResponse> getPropertyById(const domain::UUID& id) override;
    PaginatedResponse<PropertyResponse> getProperties(const PropertyFilters& filters, int page, int limit) override;
    PaginatedResponse<PropertyResponse> getBrokerProperties(const domain::UUID& brokerId,
                                                             const PropertyFilters& filters, int page, int limit) override;
    std::vector<PropertyResponse> getFeaturedProperties(int limit) override;
    std::vector<PropertyResponse> getSimilarProperties(const domain::UUID& propertyId, const domain::UUID& brokerId, int limit) override;
    PropertyResponse incrementViews(const domain::UUID& id) override;
    MediaResponse uploadMedia(const domain::UUID& propertyId, const UploadMediaRequest& request,
                               const std::string& ipAddress, const std::string& userAgent) override;
    void deleteMedia(const domain::UUID& propertyId, const domain::UUID& mediaId,
                      const std::string& ipAddress, const std::string& userAgent) override;
    void setPrimaryMedia(const domain::UUID& propertyId, const domain::UUID& mediaId,
                          const std::string& ipAddress, const std::string& userAgent) override;
};

} // namespace delala::application::services