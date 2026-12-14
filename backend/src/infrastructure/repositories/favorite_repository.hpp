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

class FavoriteRepository : public application::IFavoriteRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::Favorite mapRowToFavorite(const pqxx::row& row);

public:
    explicit FavoriteRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::Favorite> findById(const domain::UUID& id) override;
    std::vector<domain::Favorite> findByUserId(const domain::UUID& userId, int limit, int offset) override;
    std::optional<domain::Favorite> findByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) override;
    int64_t countByUserId(const domain::UUID& userId) override;
    domain::Favorite save(const domain::Favorite& favorite) override;
    void deleteById(const domain::UUID& id) override;
    void deleteByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) override;
    bool existsByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) override;
};

} // namespace delala::infrastructure::repositories