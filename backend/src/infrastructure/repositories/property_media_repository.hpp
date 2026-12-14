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

class PropertyMediaRepository : public application::IPropertyMediaRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::PropertyMedia mapRowToMedia(const pqxx::row& row);

public:
    explicit PropertyMediaRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::PropertyMedia> findById(const domain::UUID& id) override;
    std::vector<domain::PropertyMedia> findByPropertyId(const domain::UUID& propertyId) override;
    domain::PropertyMedia save(const domain::PropertyMedia& media) override;
    void update(const domain::PropertyMedia& media) override;
    void deleteById(const domain::UUID& id) override;
    void deleteByPropertyId(const domain::UUID& propertyId) override;
    void setPrimary(const domain::UUID& propertyId, const domain::UUID& mediaId) override;
    int countByPropertyId(const domain::UUID& propertyId) override;
};

} // namespace delala::infrastructure::repositories