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

class PropertyRepository : public application::IPropertyRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::Property mapRowToProperty(const pqxx::row& row);
    std::string buildWhereClause(const application::PropertyFilters& filters, std::vector<std::string>& params);

public:
    explicit PropertyRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::Property> findById(const domain::UUID& id) override;
    std::vector<domain::Property> findAll(const application::PropertyFilters& filters, int limit, int offset) override;
    int64_t count(const application::PropertyFilters& filters) override;
    std::vector<domain::Property> findByBrokerId(const domain::UUID& brokerId, const application::PropertyFilters& filters, int limit, int offset) override;
    int64_t countByBrokerId(const domain::UUID& brokerId, const application::PropertyFilters& filters) override;
    std::vector<domain::Property> findFeatured(int limit) override;
    domain::Property save(const domain::Property& property) override;
    void update(const domain::Property& property) override;
    void deleteById(const domain::UUID& id) override;
    void incrementViews(const domain::UUID& id) override;
    std::vector<domain::Property> findSimilar(const domain::UUID& propertyId, const domain::UUID& brokerId, int limit) override;
};

} // namespace delala::infrastructure::repositories