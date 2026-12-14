#include "transaction_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

TransactionRepository::TransactionRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::Transaction TransactionRepository::mapRowToTransaction(const pqxx::row& row) {
    domain::Transaction txn;
    txn.id = domain::UUID(row["id"].as<std::string>());
    txn.propertyId = domain::UUID(row["property_id"].as<std::string>());
    txn.buyerId = domain::UUID(row["buyer_id"].as<std::string>());
    txn.sellerId = domain::UUID(row["seller_id"].as<std::string>());
    txn.brokerId = domain::UUID(row["broker_id"].as<std::string>());
    txn.amount = row["amount"].as<int64_t>();
    txn.currency = row["currency"].as<std::string>();
    txn.status = domain::transactionStatusFromString(row["status"].as<std::string>());
    txn.transactionType = domain::transactionTypeFromString(row["transaction_type"].as<std::string>());
    txn.reference = row["reference"].is_null() ? "" : row["reference"].as<std::string>();
    txn.description = row["description"].is_null() ? "" : row["description"].as<std::string>();
    txn.completedAt = row["completed_at"].is_null() ? std::nullopt : std::optional<std::chrono::system_clock::time_point>(row["completed_at"].as<std::chrono::system_clock::time_point>());
    txn.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    txn.updatedAt = row["updated_at"].as<std::chrono::system_clock::time_point>();
    return txn;
}

std::optional<domain::Transaction> TransactionRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM transactions WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToTransaction(result[0]);
}

std::vector<domain::Transaction> TransactionRepository::findByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM transactions WHERE buyer_id = $1 OR seller_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::Transaction> transactions;
    for (const auto& row : result) {
        transactions.push_back(mapRowToTransaction(row));
    }
    return transactions;
}

std::vector<domain::Transaction> TransactionRepository::findByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM transactions WHERE property_id = $1 ORDER BY created_at DESC", propertyId.toString());
    std::vector<domain::Transaction> transactions;
    for (const auto& row : result) {
        transactions.push_back(mapRowToTransaction(row));
    }
    return transactions;
}

std::vector<domain::Transaction> TransactionRepository::findByBrokerId(const domain::UUID& brokerId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM transactions WHERE broker_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        brokerId.toString(), limit, offset);
    std::vector<domain::Transaction> transactions;
    for (const auto& row : result) {
        transactions.push_back(mapRowToTransaction(row));
    }
    return transactions;
}

std::vector<domain::Transaction> TransactionRepository::findByStatus(domain::TransactionStatus status, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM transactions WHERE status = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        domain::toString(status), limit, offset);
    std::vector<domain::Transaction> transactions;
    for (const auto& row : result) {
        transactions.push_back(mapRowToTransaction(row));
    }
    return transactions;
}

int64_t TransactionRepository::countByUserId(const domain::UUID& userId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM transactions WHERE buyer_id = $1 OR seller_id = $1", userId.toString());
    return result[0][0].as<int64_t>();
}

int64_t TransactionRepository::countByBrokerId(const domain::UUID& brokerId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM transactions WHERE broker_id = $1", brokerId.toString());
    return result[0][0].as<int64_t>();
}

domain::Transaction TransactionRepository::save(const domain::Transaction& transaction) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO transactions (id, property_id, buyer_id, seller_id, broker_id, amount, currency, status, transaction_type, reference, description, completed_at, created_at, updated_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
           RETURNING *)",
        transaction.id.toString(),
        transaction.propertyId.toString(),
        transaction.buyerId.toString(),
        transaction.sellerId.toString(),
        transaction.brokerId.toString(),
        transaction.amount,
        transaction.currency,
        domain::toString(transaction.status),
        domain::toString(transaction.transactionType),
        transaction.reference,
        transaction.description,
        transaction.completedAt.has_value() ? pqxx::to_string(*transaction.completedAt) : "",
        pqxx::to_string(transaction.createdAt),
        pqxx::to_string(transaction.updatedAt)
    );

    txn.commit();
    return mapRowToTransaction(result[0]);
}

void TransactionRepository::update(const domain::Transaction& transaction) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE transactions SET property_id = $1, buyer_id = $2, seller_id = $3, broker_id = $4,
              amount = $5, currency = $6, status = $7, transaction_type = $8, reference = $9,
              description = $10, completed_at = $11, updated_at = $12 WHERE id = $13)",
        transaction.propertyId.toString(),
        transaction.buyerId.toString(),
        transaction.sellerId.toString(),
        transaction.brokerId.toString(),
        transaction.amount,
        transaction.currency,
        domain::toString(transaction.status),
        domain::toString(transaction.transactionType),
        transaction.reference,
        transaction.description,
        transaction.completedAt.has_value() ? pqxx::to_string(*transaction.completedAt) : "",
        pqxx::to_string(std::chrono::system_clock::now()),
        transaction.id.toString()
    );

    txn.commit();
}

void TransactionRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM transactions WHERE id = $1", id.toString());
    txn.commit();
}

std::vector<domain::Transaction> TransactionRepository::findByDateRange(const std::chrono::system_clock::time_point& start,
                                                                         const std::chrono::system_clock::time_point& end) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM transactions WHERE created_at >= $1 AND created_at <= $2 ORDER BY created_at ASC",
        pqxx::to_string(start), pqxx::to_string(end));
    std::vector<domain::Transaction> transactions;
    for (const auto& row : result) {
        transactions.push_back(mapRowToTransaction(row));
    }
    return transactions;
}

} // namespace delala::infrastructure::repositories