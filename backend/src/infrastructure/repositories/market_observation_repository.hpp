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

class MarketObservationRepository : public application::IMarketObservationRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::MarketObservation mapRowToObservation(const pqxx::row& row);

public:
    explicit MarketObservationRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::MarketObservation> findById(const domain::UUID& id) override;
    std::vector<domain::MarketObservation> findByPropertyId(const domain::UUID& propertyId) override;
    std::vector<domain::MarketObservation> findByCity(const std::string& city) override;
    std::vector<domain::MarketObservation> findByNeighborhood(const std::string& neighborhood, const std::string& city) override;
    std::vector<domain::MarketObservation> findByPropertyType(domain::PropertyType propertyType) override;
    std::vector<domain::MarketObservation> findRecent(int days, int limit) override;
    domain::MarketObservation save(const domain::MarketObservation& observation) override;
    void update(const domain::MarketObservation& observation) override;
    void deleteById(const domain::UUID& id) override;
    std::optional<domain::MarketObservation> findLatestByPropertyId(const domain::UUID& propertyId) override;
};

} // namespace delala::infrastructure::repositories