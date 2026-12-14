#include "inquiry_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>

namespace delala::application::services {

InquiryService::InquiryService(std::shared_ptr<IInquiryRepository> inquiryRepository,
                               std::shared_ptr<IPropertyRepository> propertyRepository,
                               std::shared_ptr<IUserRepository> userRepository,
                               std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : inquiryRepository_(inquiryRepository), propertyRepository_(propertyRepository), userRepository_(userRepository), auditLogRepository_(auditLogRepository) {}

void InquiryService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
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

InquiryResponse InquiryService::createInquiry(const domain::UUID& userId, const CreateInquiryRequest& request,
                                               const std::string& ipAddress, const std::string& userAgent) {
    auto propertyOpt = propertyRepository_->findById(request.propertyId);
    if (!propertyOpt) {
        throw domain::NotFoundException("Property not found");
    }

    auto& property = *propertyOpt;
    auto brokerId = property.brokerId;

    domain::Inquiry inquiry;
    inquiry.id = domain::UUID(boost::uuids::random_generator()());
    inquiry.userId = userId;
    inquiry.propertyId = request.propertyId;
    inquiry.brokerId = brokerId;
    inquiry.message = request.message;
    inquiry.inquiryType = request.inquiryType;
    inquiry.status = domain::InquiryStatus::PENDING;
    inquiry.createdAt = std::chrono::system_clock::now();
    inquiry.updatedAt = inquiry.createdAt;

    auto savedInquiry = inquiryRepository_->save(inquiry);

    // Log contact event
    logAudit(userId, "INQUIRY_CREATED", "Inquiry", savedInquiry.id, ipAddress, userAgent);

    // Also log contact event for broker contact tracking
    domain::ContactEvent contactEvent;
    contactEvent.id = domain::UUID(boost::uuids::random_generator()());
    contactEvent.propertyId = request.propertyId;
    contactEvent.userId = userId;
    contactEvent.brokerId = brokerId;
    contactEvent.contactType = domain::ContactType::INQUIRY;
    contactEvent.accessedAt = std::chrono::system_clock::now();
    // Contact event repository would be needed here

    InquiryResponse response;
    response.id = savedInquiry.id.toString();
    response.userId = savedInquiry.userId.toString();
    response.propertyId = savedInquiry.propertyId.toString();
    response.brokerId = savedInquiry.brokerId.toString();
    response.message = savedInquiry.message;
    response.inquiryType = domain::toString(savedInquiry.inquiryType);
    response.status = domain::toString(savedInquiry.status);
    response.response = savedInquiry.response;
    response.respondedAt = savedInquiry.respondedAt;
    response.createdAt = savedInquiry.createdAt;
    response.updatedAt = savedInquiry.updatedAt;
    return response;
}

InquiryResponse InquiryService::respondToInquiry(const domain::UUID& brokerId, const domain::UUID& inquiryId,
                                                  const RespondInquiryRequest& request,
                                                  const std::string& ipAddress, const std::string& userAgent) {
    auto inquiryOpt = inquiryRepository_->findById(inquiryId);
    if (!inquiryOpt) {
        throw domain::NotFoundException("Inquiry not found");
    }

    auto& inquiry = *inquiryOpt;

    if (inquiry.brokerId != brokerId) {
        throw domain::AuthorizationException("Not authorized to respond to this inquiry");
    }

    inquiry.status = domain::InquiryStatus::RESPONDED;
    inquiry.response = request.response;
    inquiry.respondedAt = std::chrono::system_clock::now();
    inquiry.updatedAt = inquiry.respondedAt.value();

    inquiryRepository_->update(inquiry);

    logAudit(brokerId, "INQUIRY_RESPONDED", "Inquiry", inquiryId, ipAddress, userAgent);

    InquiryResponse response;
    response.id = inquiry.id.toString();
    response.userId = inquiry.userId.toString();
    response.propertyId = inquiry.propertyId.toString();
    response.brokerId = inquiry.brokerId.toString();
    response.message = inquiry.message;
    response.inquiryType = domain::toString(inquiry.inquiryType);
    response.status = domain::toString(inquiry.status);
    response.response = inquiry.response;
    response.respondedAt = inquiry.respondedAt;
    response.createdAt = inquiry.createdAt;
    response.updatedAt = inquiry.updatedAt;
    return response;
}

PaginatedResponse<InquiryResponse> InquiryService::getUserInquiries(const domain::UUID& userId, int page, int limit) {
    int offset = (page - 1) * limit;
    auto inquiries = inquiryRepository_->findByUserId(userId, limit, offset);
    int64_t total = inquiryRepository_->countByUserId(userId);

    std::vector<InquiryResponse> responses;
    for (const auto& inquiry : inquiries) {
        InquiryResponse resp;
        resp.id = inquiry.id.toString();
        resp.userId = inquiry.userId.toString();
        resp.propertyId = inquiry.propertyId.toString();
        resp.brokerId = inquiry.brokerId.toString();
        resp.message = inquiry.message;
        resp.inquiryType = domain::toString(inquiry.inquiryType);
        resp.status = domain::toString(inquiry.status);
        resp.response = inquiry.response;
        resp.respondedAt = inquiry.respondedAt;
        resp.createdAt = inquiry.createdAt;
        resp.updatedAt = inquiry.updatedAt;
        responses.push_back(resp);
    }

    PaginatedResponse<InquiryResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

PaginatedResponse<InquiryResponse> InquiryService::getPropertyInquiries(const domain::UUID& propertyId, int page, int limit) {
    int offset = (page - 1) * limit;
    auto inquiries = inquiryRepository_->findByPropertyId(propertyId, limit, offset);
    int64_t total = inquiryRepository_->countByPropertyId(propertyId);

    std::vector<InquiryResponse> responses;
    for (const auto& inquiry : inquiries) {
        InquiryResponse resp;
        resp.id = inquiry.id.toString();
        resp.userId = inquiry.userId.toString();
        resp.propertyId = inquiry.propertyId.toString();
        resp.brokerId = inquiry.brokerId.toString();
        resp.message = inquiry.message;
        resp.inquiryType = domain::toString(inquiry.inquiryType);
        resp.status = domain::toString(inquiry.status);
        resp.response = inquiry.response;
        resp.respondedAt = inquiry.respondedAt;
        resp.createdAt = inquiry.createdAt;
        resp.updatedAt = inquiry.updatedAt;
        responses.push_back(resp);
    }

    PaginatedResponse<InquiryResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

PaginatedResponse<InquiryResponse> InquiryService::getBrokerInquiries(const domain::UUID& brokerId, int page, int limit) {
    int offset = (page - 1) * limit;
    auto inquiries = inquiryRepository_->findByBrokerId(brokerId, limit, offset);
    int64_t total = inquiryRepository_->countByBrokerId(brokerId);

    std::vector<InquiryResponse> responses;
    for (const auto& inquiry : inquiries) {
        InquiryResponse resp;
        resp.id = inquiry.id.toString();
        resp.userId = inquiry.userId.toString();
        resp.propertyId = inquiry.propertyId.toString();
        resp.brokerId = inquiry.brokerId.toString();
        resp.message = inquiry.message;
        resp.inquiryType = domain::toString(inquiry.inquiryType);
        resp.status = domain::toString(inquiry.status);
        resp.response = inquiry.response;
        resp.respondedAt = inquiry.respondedAt;
        resp.createdAt = inquiry.createdAt;
        resp.updatedAt = inquiry.updatedAt;
        responses.push_back(resp);
    }

    PaginatedResponse<InquiryResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

std::optional<InquiryResponse> InquiryService::getInquiryById(const domain::UUID& id) {
    auto inquiryOpt = inquiryRepository_->findById(id);
    if (!inquiryOpt) return std::nullopt;

    auto& inquiry = *inquiryOpt;
    InquiryResponse resp;
    resp.id = inquiry.id.toString();
    resp.userId = inquiry.userId.toString();
    resp.propertyId = inquiry.propertyId.toString();
    resp.brokerId = inquiry.brokerId.toString();
    resp.message = inquiry.message;
    resp.inquiryType = domain::toString(inquiry.inquiryType);
    resp.status = domain::toString(inquiry.status);
    resp.response = inquiry.response;
    resp.respondedAt = inquiry.respondedAt;
    resp.createdAt = inquiry.createdAt;
    resp.updatedAt = inquiry.updatedAt;
    return resp;
}

void InquiryService::deleteInquiry(const domain::UUID& userId, const domain::UUID& inquiryId,
                                    const std::string& ipAddress, const std::string& userAgent) {
    auto inquiryOpt = inquiryRepository_->findById(inquiryId);
    if (!inquiryOpt) {
        throw domain::NotFoundException("Inquiry not found");
    }

    if (inquiryOpt->userId != userId) {
        throw domain::AuthorizationException("Not authorized to delete this inquiry");
    }

    inquiryRepository_->deleteById(inquiryId);

    logAudit(userId, "INQUIRY_DELETED", "Inquiry", inquiryId, ipAddress, userAgent);
}

} // namespace delala::application::services