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

class InquiryService : public IInquiryService {
private:
    std::shared_ptr<IInquiryRepository> inquiryRepository_;
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IUserRepository> userRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

public:
    InquiryService(std::shared_ptr<IInquiryRepository> inquiryRepository,
                   std::shared_ptr<IPropertyRepository> propertyRepository,
                   std::shared_ptr<IUserRepository> userRepository,
                   std::shared_ptr<IAuditLogRepository> auditLogRepository);

    InquiryResponse createInquiry(const domain::UUID& userId, const CreateInquiryRequest& request,
                                   const std::string& ipAddress, const std::string& userAgent) override;
    InquiryResponse respondToInquiry(const domain::UUID& brokerId, const domain::UUID& inquiryId,
                                      const RespondInquiryRequest& request,
                                      const std::string& ipAddress, const std::string& userAgent) override;
    PaginatedResponse<InquiryResponse> getUserInquiries(const domain::UUID& userId, int page, int limit) override;
    PaginatedResponse<InquiryResponse> getPropertyInquiries(const domain::UUID& propertyId, int page, int limit) override;
    PaginatedResponse<InquiryResponse> getBrokerInquiries(const domain::UUID& brokerId, int page, int limit) override;
    std::optional<InquiryResponse> getInquiryById(const domain::UUID& id) override;
    void deleteInquiry(const domain::UUID& userId, const domain::UUID& inquiryId,
                        const std::string& ipAddress, const std::string& userAgent) override;
};

} // namespace delala::application::services