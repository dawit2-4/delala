#include "contact_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>
#include <map>

namespace delala::application::services {

ContactService::ContactService(std::shared_ptr<IContactEventRepository> contactEventRepository,
                               std::shared_ptr<IDelalaContactRepository> delalaContactRepository,
                               std::shared_ptr<IPropertyRepository> propertyRepository,
                               std::shared_ptr<IUserRepository> userRepository,
                               std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : contactEventRepository_(contactEventRepository), delalaContactRepository_(delalaContactRepository),
      propertyRepository_(propertyRepository), userRepository_(userRepository), auditLogRepository_(auditLogRepository) {}

void ContactService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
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

ContactEventResponse ContactService::logContactEvent(const domain::UUID& userId, const LogContactEventRequest& request,
                                                      const std::string& ipAddress, const std::string& userAgent) {
    auto propertyOpt = propertyRepository_->findById(request.propertyId);
    if (!propertyOpt) {
        throw domain::NotFoundException("Property not found");
    }

    auto& property = *propertyOpt;
    auto brokerId = property.brokerId;

    domain::ContactEvent event;
    event.id = domain::UUID(boost::uuids::random_generator()());
    event.propertyId = request.propertyId;
    event.userId = userId;
    event.brokerId = brokerId;
    event.contactType = request.contactType;
    event.accessedAt = std::chrono::system_clock::now();

    auto savedEvent = contactEventRepository_->save(event);

    logAudit(userId, "CONTACT_LOGGED", "ContactEvent", savedEvent.id, ipAddress, userAgent);

    ContactEventResponse response;
    response.id = savedEvent.id.toString();
    response.propertyId = savedEvent.propertyId.toString();
    response.userId = savedEvent.userId.toString();
    response.brokerId = savedEvent.brokerId.toString();
    response.contactType = domain::toString(savedEvent.contactType);
    response.accessedAt = savedEvent.accessedAt;
    return response;
}

ContactInfoResponse ContactService::getContactInfo(const domain::UUID& userId, const domain::UUID& propertyId) {
    auto propertyOpt = propertyRepository_->findById(propertyId);
    if (!propertyOpt) {
        throw domain::NotFoundException("Property not found");
    }

    auto& property = *propertyOpt;
    auto brokerId = property.brokerId;

    // Log the contact view event
    logContactEvent(userId, LogContactEventRequest{.propertyId = propertyId, .contactType = domain::ContactType::VIEW_PHONE}, "", "");

    // Get broker's primary contact
    auto primaryContactOpt = delalaContactRepository_->findPrimaryByDelalaId(brokerId);

    ContactInfoResponse response;
    response.propertyId = propertyId.toString();
    response.brokerId = brokerId.toString();

    if (primaryContactOpt) {
        auto& contact = *primaryContactOpt;
        response.phoneNumber = contact.value;
        response.contactType = domain::toString(contact.contactType);
        response.isVerified = contact.isVerified;
    }

    // Get broker info
    auto brokerOpt = userRepository_->findById(brokerId);
    if (brokerOpt) {
        response.brokerName = brokerOpt->fullName;
    }

    return response;
}

PaginatedResponse<ContactEventResponse> ContactService::getBrokerContactEvents(const domain::UUID& brokerId, int page, int limit) {
    int offset = (page - 1) * limit;
    auto events = contactEventRepository_->findByBrokerId(brokerId, limit, offset);
    int64_t total = contactEventRepository_->countByBrokerId(brokerId);

    std::vector<ContactEventResponse> responses;
    for (const auto& event : events) {
        responses.push_back(ContactEventResponse{
            .id = event.id.toString(),
            .propertyId = event.propertyId.toString(),
            .userId = event.userId.toString(),
            .brokerId = event.brokerId.toString(),
            .contactType = domain::toString(event.contactType),
            .accessedAt = event.accessedAt
        });
    }

    PaginatedResponse<ContactEventResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

ContactAnalyticsResponse ContactService::getContactAnalytics(const domain::UUID& brokerId,
                                                              const std::chrono::system_clock::time_point& start,
                                                              const std::chrono::system_clock::time_point& end) {
    auto events = contactEventRepository_->findByBrokerAndDateRange(brokerId, start, end);

    ContactAnalyticsResponse response;
    response.totalContacts = events.size();
    response.byType.clear();

    for (const auto& event : events) {
        std::string typeStr = domain::toString(event.contactType);
        response.byType[typeStr]++;
    }

    // Get unique properties contacted
    std::map<std::string, int> propertyContacts;
    for (const auto& event : events) {
        propertyContacts[event.propertyId.toString()]++;
    }
    response.uniquePropertiesContacted = propertyContacts.size();

    // Get unique users
    std::map<std::string, int> userContacts;
    for (const auto& event : events) {
        userContacts[event.userId.toString()]++;
    }
    response.uniqueUsers = userContacts.size();

    response.periodStart = start;
    response.periodEnd = end;
    return response;
}

DelalaContactResponse ContactService::addDelalaContact(const domain::UUID& delalaId, const AddDelalaContactRequest& request,
                                                        const std::string& ipAddress, const std::string& userAgent) {
    // Verify user is a DELALA
    auto userOpt = userRepository_->findById(delalaId);
    if (!userOpt || userOpt->role != domain::UserRole::DELALA) {
        throw domain::AuthorizationException("Only brokers can add contacts");
    }

    // Check if this is the first contact (make it primary)
    auto existingContacts = delalaContactRepository_->findByDelalaId(delalaId);
    bool isPrimary = existingContacts.empty();

    domain::DelalaContact contact;
    contact.id = domain::UUID(boost::uuids::random_generator()());
    contact.delalaId = delalaId;
    contact.contactType = request.contactType;
    contact.value = request.value;
    contact.isPrimary = isPrimary;
    contact.isVerified = false;
    contact.createdAt = std::chrono::system_clock::now();
    contact.updatedAt = contact.createdAt;

    auto savedContact = delalaContactRepository_->save(contact);

    // If this is primary, ensure it's set as primary
    if (isPrimary) {
        delalaContactRepository_->setPrimary(delalaId, savedContact.id);
    }

    logAudit(delalaId, "CONTACT_ADDED", "DelalaContact", savedContact.id, ipAddress, userAgent);

    DelalaContactResponse response;
    response.id = savedContact.id.toString();
    response.delalaId = savedContact.delalaId.toString();
    response.contactType = domain::toString(savedContact.contactType);
    response.value = savedContact.value;
    response.isPrimary = savedContact.isPrimary;
    response.isVerified = savedContact.isVerified;
    response.createdAt = savedContact.createdAt;
    response.updatedAt = savedContact.updatedAt;
    return response;
}

DelalaContactResponse ContactService::updateDelalaContact(const domain::UUID& delalaId, const domain::UUID& contactId,
                                                           const UpdateDelalaContactRequest& request,
                                                           const std::string& ipAddress, const std::string& userAgent) {
    auto contactOpt = delalaContactRepository_->findById(contactId);
    if (!contactOpt || contactOpt->delalaId != delalaId) {
        throw domain::NotFoundException("Contact not found");
    }

    auto contact = *contactOpt;

    if (request.contactType) contact.contactType = *request.contactType;
    if (request.value) contact.value = *request.value;
    if (request.isVerified) contact.isVerified = *request.isVerified;
    if (request.isPrimary && *request.isPrimary) {
        delalaContactRepository_->setPrimary(delalaId, contactId);
        contact.isPrimary = true;
    }
    contact.updatedAt = std::chrono::system_clock::now();

    delalaContactRepository_->update(contact);

    logAudit(delalaId, "CONTACT_UPDATED", "DelalaContact", contactId, ipAddress, userAgent);

    DelalaContactResponse response;
    response.id = contact.id.toString();
    response.delalaId = contact.delalaId.toString();
    response.contactType = domain::toString(contact.contactType);
    response.value = contact.value;
    response.isPrimary = contact.isPrimary;
    response.isVerified = contact.isVerified;
    response.createdAt = contact.createdAt;
    response.updatedAt = contact.updatedAt;
    return response;
}

void ContactService::deleteDelalaContact(const domain::UUID& delalaId, const domain::UUID& contactId,
                                          const std::string& ipAddress, const std::string& userAgent) {
    auto contactOpt = delalaContactRepository_->findById(contactId);
    if (!contactOpt || contactOpt->delalaId != delalaId) {
        throw domain::NotFoundException("Contact not found");
    }

    delalaContactRepository_->deleteById(contactId);

    logAudit(delalaId, "CONTACT_DELETED", "DelalaContact", contactId, ipAddress, userAgent);
}

void ContactService::setPrimaryContact(const domain::UUID& delalaId, const domain::UUID& contactId,
                                        const std::string& ipAddress, const std::string& userAgent) {
    auto contactOpt = delalaContactRepository_->findById(contactId);
    if (!contactOpt || contactOpt->delalaId != delalaId) {
        throw domain::NotFoundException("Contact not found");
    }

    delalaContactRepository_->setPrimary(delalaId, contactId);

    logAudit(delalaId, "CONTACT_SET_PRIMARY", "DelalaContact", contactId, ipAddress, userAgent);
}

} // namespace delala::application::services