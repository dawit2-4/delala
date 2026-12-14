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

class PropertyViewRepository : public application::IPropertyViewRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::PropertyView mapRowToView(const pqxx::row& row);

public:
    explicit PropertyViewRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::PropertyView> findById(const domain::UUID& id) override;
    std::vector<domain::PropertyView> findByPropertyId(const domain::UUID& propertyId, int limit, int offset) override;
    std::vector<domain::PropertyView> findByUserId(const domain::UUID& userId, int limit, int offset) override;
    int64_t countByPropertyId(const domain::UUID& propertyId) override;
    int64_t countUniqueViewersByPropertyId(const domain::UUID& propertyId) override;
    domain::PropertyView save(const domain::PropertyView& view) override;
    std::vector<domain::PropertyView> findByPropertyAndDateRange(const domain::UUID& propertyId,
                                                                  const std::chrono::system_clock::time_point& start,
                                                                  const std::chrono::system_clock::time_point& end) override;
    std::vector<domain::PropertyView> findByBrokerAndDateRange(const domain::UUID& brokerId,
                                                                const std::chrono::system_clock::time_point& start,
                                                                const std::chrono::system_clock::time_point& end) override;
};

} // namespace delala::infrastructure::repositories