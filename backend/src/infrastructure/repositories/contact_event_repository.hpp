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

class ContactEventRepository : public application::IContactEventRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::ContactEvent mapRowToContactEvent(const pqxx::row& row);

public:
    explicit ContactEventRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::ContactEvent> findById(const domain::UUID& id) override;
    std::vector<domain::ContactEvent> findByPropertyId(const domain::UUID& propertyId, int limit, int offset) override;
    std::vector<domain::ContactEvent> findByUserId(const domain::UUID& userId, int limit, int offset) override;
    std::vector<domain::ContactEvent> findByBrokerId(const domain::UUID& brokerId, int limit, int offset) override;
    int64_t countByPropertyId(const domain::UUID& propertyId) override;
    int64_t countByBrokerId(const domain::UUID& brokerId) override;
    domain::ContactEvent save(const domain::ContactEvent& event) override;
    std::vector<domain::ContactEvent> findByPropertyAndType(const domain::UUID& propertyId, domain::ContactType type) override;
    std::vector<domain::ContactEvent> findByBrokerAndDateRange(const domain::UUID& brokerId,
                                                                const std::chrono::system_clock::time_point& start,
                                                                const std::chrono::system_clock::time_point& end) override;
};

} // namespace delala::infrastructure::repositories