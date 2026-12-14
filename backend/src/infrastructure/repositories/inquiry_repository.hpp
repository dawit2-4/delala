#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../../../application/repository_interfaces.hpp"
#include "../../../domain/entities.hpp"
#include "../../../domain/value_objects.hpp"
#include "../../../domain/enums.hpp"

namespace delala::infrastructure::repositories {

class InquiryRepository : public application::IInquiryRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::Inquiry mapRowToInquiry(const pqxx::row& row);

public:
    explicit InquiryRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::Inquiry> findById(const domain::UUID& id) override;
    std::vector<domain::Inquiry> findByUserId(const domain::UUID& userId, int limit, int offset) override;
    std::vector<domain::Inquiry> findByPropertyId(const domain::UUID& propertyId, int limit, int offset) override;
    std::vector<domain::Inquiry> findByBrokerId(const domain::UUID& brokerId, int limit, int offset) override;
    int64_t countByUserId(const domain::UUID& userId) override;
    int64_t countByPropertyId(const domain::UUID& propertyId) override;
    int64_t countByBrokerId(const domain::UUID& brokerId) override;
    domain::Inquiry save(const domain::Inquiry& inquiry) override;
    void update(const domain::Inquiry& inquiry) override;
    void deleteById(const domain::UUID& id) override;
};

} // namespace delala::infrastructure::repositories