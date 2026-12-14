#include "inquiry_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

InquiryRepository::InquiryRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::Inquiry InquiryRepository::mapRowToInquiry(const pqxx::row& row) {
    domain::Inquiry inquiry;
    inquiry.id = domain::UUID(row["id"].as<std::string>());
    inquiry.userId = domain::UUID(row["user_id"].as<std::string>());
    inquiry.propertyId = domain::UUID(row["property_id"].as<std::string>());
    inquiry.brokerId = domain::UUID(row["broker_id"].as<std::string>());
    inquiry.message = row["message"].as<std::string>();
    inquiry.inquiryType = domain::inquiryTypeFromString(row["inquiry_type"].as<std::string>());
    inquiry.status = domain::inquiryStatusFromString(row["status"].as<std::string>());
    inquiry.response = row["response"].is_null() ? std::nullopt : std::optional<std::string>(row["response"].as<std::string>());
    inquiry.respondedAt = row["responded_at"].is_null() ? std::nullopt : std::optional<std::chrono::system_clock::time_point>(row["responded_at"].as<std::chrono::system_clock::time_point>());
    inquiry.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    inquiry.updatedAt = row["updated_at"].as<std::chrono::system_clock::time_point>();
    return inquiry;
}

std::optional<domain::Inquiry> InquiryRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM inquiries WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToInquiry(result[0]);
}

std::vector<domain::Inquiry> InquiryRepository::findByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM inquiries WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::Inquiry> inquiries;
    for (const auto& row : result) {
        inquiries.push_back(mapRowToInquiry(row));
    }
    return inquiries;
}

std::vector<domain::Inquiry> InquiryRepository::findByPropertyId(const domain::UUID& propertyId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM inquiries WHERE property_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        propertyId.toString(), limit, offset);
    std::vector<domain::Inquiry> inquiries;
    for (const auto& row : result) {
        inquiries.push_back(mapRowToInquiry(row));
    }
    return inquiries;
}

std::vector<domain::Inquiry> InquiryRepository::findByBrokerId(const domain::UUID& brokerId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM inquiries WHERE broker_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        brokerId.toString(), limit, offset);
    std::vector<domain::Inquiry> inquiries;
    for (const auto& row : result) {
        inquiries.push_back(mapRowToInquiry(row));
    }
    return inquiries;
}

int64_t InquiryRepository::countByUserId(const domain::UUID& userId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM inquiries WHERE user_id = $1", userId.toString());
    return result[0][0].as<int64_t>();
}

int64_t InquiryRepository::countByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM inquiries WHERE property_id = $1", propertyId.toString());
    return result[0][0].as<int64_t>();
}

int64_t InquiryRepository::countByBrokerId(const domain::UUID& brokerId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM inquiries WHERE broker_id = $1", brokerId.toString());
    return result[0][0].as<int64_t>();
}

domain::Inquiry InquiryRepository::save(const domain::Inquiry& inquiry) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO inquiries (id, user_id, property_id, broker_id, message, inquiry_type, status, response, responded_at, created_at, updated_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
           RETURNING *)",
        inquiry.id.toString(),
        inquiry.userId.toString(),
        inquiry.propertyId.toString(),
        inquiry.brokerId.toString(),
        inquiry.message,
        domain::toString(inquiry.inquiryType),
        domain::toString(inquiry.status),
        inquiry.response.value_or(""),
        inquiry.respondedAt.has_value() ? pqxx::to_string(*inquiry.respondedAt) : "",
        pqxx::to_string(inquiry.createdAt),
        pqxx::to_string(inquiry.updatedAt)
    );

    txn.commit();
    return mapRowToInquiry(result[0]);
}

void InquiryRepository::update(const domain::Inquiry& inquiry) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE inquiries SET message = $1, inquiry_type = $2, status = $3, response = $4,
              responded_at = $5, updated_at = $6 WHERE id = $7)",
        inquiry.message,
        domain::toString(inquiry.inquiryType),
        domain::toString(inquiry.status),
        inquiry.response.value_or(""),
        inquiry.respondedAt.has_value() ? pqxx::to_string(*inquiry.respondedAt) : "",
        pqxx::to_string(std::chrono::system_clock::now()),
        inquiry.id.toString()
    );

    txn.commit();
}

void InquiryRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM inquiries WHERE id = $1", id.toString());
    txn.commit();
}

} // namespace delala::infrastructure::repositories