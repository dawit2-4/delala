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

class ContactService : public IContactService {
private:
    std::shared_ptr<IContactEventRepository> contactEventRepository_;
    std::shared_ptr<IDelalaContactRepository> delalaContactRepository_;
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<IUserRepository> userRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

public:
    ContactService(std::shared_ptr<IContactEventRepository> contactEventRepository,
                   std::shared_ptr<IDelalaContactRepository> delalaContactRepository,
                   std::shared_ptr<IPropertyRepository> propertyRepository,
                   std::shared_ptr<IUserRepository> userRepository,
                   std::shared_ptr<IAuditLogRepository> auditLogRepository);

    ContactEventResponse logContactEvent(const domain::UUID& userId, const LogContactEventRequest& request,
                                          const std::string& ipAddress, const std::string& userAgent) override;
    ContactInfoResponse getContactInfo(const domain::UUID& userId, const domain::UUID& propertyId) override;
    PaginatedResponse<ContactEventResponse> getBrokerContactEvents(const domain::UUID& brokerId, int page, int limit) override;
    ContactAnalyticsResponse getContactAnalytics(const domain::UUID& brokerId,
                                                  const std::chrono::system_clock::time_point& start,
                                                  const std::chrono::system_clock::time_point& end) override;
    DelalaContactResponse addDelalaContact(const domain::UUID& delalaId, const AddDelalaContactRequest& request,
                                            const std::string& ipAddress, const std::string& userAgent) override;
    DelalaContactResponse updateDelalaContact(const domain::UUID& delalaId, const domain::UUID& contactId,
                                               const UpdateDelalaContactRequest& request,
                                               const std::string& ipAddress, const std::string& userAgent) override;
    void deleteDelalaContact(const domain::UUID& delalaId, const domain::UUID& contactId,
                              const std::string& ipAddress, const std::string& userAgent) override;
    void setPrimaryContact(const domain::UUID& delalaId, const domain::UUID& contactId,
                            const std::string& ipAddress, const std::string& userAgent) override;
};

} // namespace delala::application::services