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

class TransactionRepository : public application::ITransactionRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::Transaction mapRowToTransaction(const pqxx::row& row);

public:
    explicit TransactionRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::Transaction> findById(const domain::UUID& id) override;
    std::vector<domain::Transaction> findByUserId(const domain::UUID& userId, int limit, int offset) override;
    std::vector<domain::Transaction> findByPropertyId(const domain::UUID& propertyId) override;
    std::vector<domain::Transaction> findByBrokerId(const domain::UUID& brokerId, int limit, int offset) override;
    std::vector<domain::Transaction> findByStatus(domain::TransactionStatus status, int limit, int offset) override;
    int64_t countByUserId(const domain::UUID& userId) override;
    int64_t countByBrokerId(const domain::UUID& brokerId) override;
    domain::Transaction save(const domain::Transaction& transaction) override;
    void update(const domain::Transaction& transaction) override;
    void deleteById(const domain::UUID& id) override;
    std::vector<domain::Transaction> findByDateRange(const std::chrono::system_clock::time_point& start,
                                                      const std::chrono::system_clock::time_point& end) override;
};

} // namespace delala::infrastructure::repositories