#pragma once

#include <pqxx/pqxx>
#include <memory>
#include <mutex>
#include <queue>
#include <condition_variable>
#include <atomic>
#include <chrono>
#include "../config/config.hpp"

namespace delala::infrastructure::database {

class ConnectionPool {
private:
    struct PooledConnection {
        std::unique_ptr<pqxx::connection> conn;
        std::chrono::steady_clock::time_point lastUsed;
        bool inUse = false;
    };

    std::string connectionString_;
    size_t maxSize_;
    std::vector<PooledConnection> connections_;
    std::queue<size_t> available_;
    std::mutex mutex_;
    std::condition_variable cv_;
    std::atomic<bool> shutdown_{false};

    std::unique_ptr<pqxx::connection> createConnection() {
        auto conn = std::make_unique<pqxx::connection>(connectionString_);
        if (!conn->is_open()) {
            throw std::runtime_error("Failed to open database connection");
        }
        return conn;
    }

public:
    explicit ConnectionPool(const DatabaseConfig& config, size_t maxSize = 10)
        : connectionString_(config.connectionString()), maxSize_(maxSize) {
        // Pre-create minimum connections
        for (size_t i = 0; i < std::min<size_t>(2, maxSize); ++i) {
            connections_.push_back({createConnection(), std::chrono::steady_clock::now(), false});
            available_.push(connections_.size() - 1);
        }
    }

    ~ConnectionPool() {
        shutdown();
    }

    class ConnectionGuard {
    private:
        ConnectionPool* pool_;
        size_t index_;

    public:
        ConnectionGuard(ConnectionPool* pool, size_t index) : pool_(pool), index_(index) {}
        ~ConnectionGuard() {
            if (pool_ && index_ < pool_->connections_.size()) {
                pool_->release(index_);
            }
        }

        ConnectionGuard(const ConnectionGuard&) = delete;
        ConnectionGuard& operator=(const ConnectionGuard&) = delete;

        ConnectionGuard(ConnectionGuard&& other) noexcept
            : pool_(other.pool_), index_(other.index_) {
            other.pool_ = nullptr;
        }

        ConnectionGuard& operator=(ConnectionGuard&& other) noexcept {
            if (this != &other) {
                if (pool_ && index_ < pool_->connections_.size()) {
                    pool_->release(index_);
                }
                pool_ = other.pool_;
                index_ = other.index_;
                other.pool_ = nullptr;
            }
            return *this;
        }

        pqxx::connection* operator->() {
            return pool_->connections_[index_].conn.get();
        }

        pqxx::connection& operator*() {
            return *pool_->connections_[index_].conn;
        }
    };

    ConnectionGuard acquire() {
        std::unique_lock<std::mutex> lock(mutex_);

        cv_.wait(lock, [this] {
            return shutdown_ || !available_.empty() || connections_.size() < maxSize_;
        });

        if (shutdown_) {
            throw std::runtime_error("Connection pool is shut down");
        }

        size_t index;
        if (!available_.empty()) {
            index = available_.front();
            available_.pop();
        } else {
            // Create new connection
            connections_.push_back({createConnection(), std::chrono::steady_clock::now(), true});
            index = connections_.size() - 1;
        }

        connections_[index].inUse = true;
        connections_[index].lastUsed = std::chrono::steady_clock::now();

        return ConnectionGuard(this, index);
    }

    void release(size_t index) {
        std::lock_guard<std::mutex> lock(mutex_);
        if (index < connections_.size()) {
            connections_[index].inUse = false;
            connections_[index].lastUsed = std::chrono::steady_clock::now();
            available_.push(index);
            cv_.notify_one();
        }
    }

    void shutdown() {
        std::lock_guard<std::mutex> lock(mutex_);
        shutdown_ = true;
        cv_.notify_all();
        connections_.clear();
    }

    size_t size() const {
        std::lock_guard<std::mutex> lock(mutex_);
        return connections_.size();
    }

    size_t available() const {
        std::lock_guard<std::mutex> lock(mutex_);
        return available_.size();
    }
};

// Global connection pool instance
class DatabaseManager {
private:
    static std::unique_ptr<ConnectionPool> pool_;
    static std::once_flag initFlag_;

public:
    static void initialize(const DatabaseConfig& config, size_t maxSize = 20) {
        std::call_once(initFlag_, [&config, maxSize]() {
            pool_ = std::make_unique<ConnectionPool>(config, maxSize);
        });
    }

    static ConnectionPool& instance() {
        if (!pool_) {
            throw std::runtime_error("DatabaseManager not initialized. Call initialize() first.");
        }
        return *pool_;
    }

    static void shutdown() {
        if (pool_) {
            pool_->shutdown();
            pool_.reset();
        }
    }
};

} // namespace delala::infrastructure::database