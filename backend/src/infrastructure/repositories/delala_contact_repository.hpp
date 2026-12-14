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

class DelalaContactRepository : public application::IDelalaContactRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::DelalaContact mapRowToDelalaContact(const pqxx::row& row);

public:
    explicit DelalaContactRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::DelalaContact> findById(const domain::UUID& id) override;
    std::vector<domain::DelalaContact> findByDelalaId(const domain::UUID& delalaId) override;
    std::optional<domain::DelalaContact> findPrimaryByDelalaId(const domain::UUID& delalaId) override;
    domain::DelalaContact save(const domain::DelalaContact& contact) override;
    void update(const domain::DelalaContact& contact) override;
    void deleteById(const domain::UUID& id) override;
    void setPrimary(const domain::UUID& delalaId, const domain::UUID& contactId) override;
};

} // namespace delala::infrastructure::repositories