#pragma once

#include <string>
#include <string_view>
#include <regex>
#include <stdexcept>
#include <boost/uuid/uuid.hpp>
#include <boost/uuid/uuid_generators.hpp>
#include <boost/uuid/uuid_io.hpp>
#include "entities.hpp"

namespace delala::domain {

class PhoneNumber {
private:
    std::string value_;

    static bool isValidEthiopianFormat(std::string_view phone) {
        // Support formats: +2519XXXXXXXX, 09XXXXXXXX, 2519XXXXXXXX
        static const std::regex pattern(R"(^(\+?251|0)9\d{8}$)");
        return std::regex_match(phone.begin(), phone.end(), pattern);
    }

    static std::string normalize(std::string_view phone) {
        std::string normalized(phone);
        // Remove spaces and dashes
        normalized.erase(std::remove_if(normalized.begin(), normalized.end(),
            [](char c) { return c == ' ' || c == '-'; }), normalized.end());

        // Convert 09... to +2519...
        if (normalized.starts_with("09")) {
            normalized = "+251" + normalized.substr(1);
        } else if (normalized.starts_with("2519")) {
            normalized = "+" + normalized;
        } else if (!normalized.starts_with("+251")) {
            // If already has + but different format, keep as is
        }
        return normalized;
    }

public:
    explicit PhoneNumber(std::string_view phone) {
        std::string normalized = normalize(phone);
        if (!isValidEthiopianFormat(normalized)) {
            throw std::invalid_argument("Invalid Ethiopian phone number format. Use +2519XXXXXXXX or 09XXXXXXXX");
        }
        value_ = normalized;
    }

    const std::string& value() const { return value_; }
    operator std::string_view() const { return value_; }
    bool operator==(const PhoneNumber& other) const { return value_ == other.value_; }
    bool operator!=(const PhoneNumber& other) const { return !(*this == other); }
};

class Email {
private:
    std::string value_;

    static bool isValidFormat(std::string_view email) {
        static const std::regex pattern(R"(^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$)");
        return std::regex_match(email.begin(), email.end(), pattern);
    }

public:
    explicit Email(std::string_view email) {
        if (!isValidFormat(email)) {
            throw std::invalid_argument("Invalid email format");
        }
        value_ = std::string(email);
    }

    const std::string& value() const { return value_; }
    operator std::string_view() const { return value_; }
    bool operator==(const Email& other) const { return value_ == other.value_; }
};

class Password {
private:
    std::string hash_;

public:
    // Create from plain text (will hash)
    explicit Password(std::string_view plainText) {
        if (plainText.length() < 8) {
            throw std::invalid_argument("Password must be at least 8 characters");
        }
        // Hashing is done in infrastructure layer
        hash_ = std::string(plainText); // Placeholder, actual hashing in infrastructure
    }

    // Create from existing hash
    static Password fromHash(std::string_view hash) {
        Password p("");
        p.hash_ = std::string(hash);
        return p;
    }

    const std::string& hash() const { return hash_; }
    void setHash(std::string_view hash) { hash_ = std::string(hash); }
};

class UUID {
private:
    boost::uuids::uuid value_;

public:
    UUID() : value_(boost::uuids::nil_uuid()) {}
    explicit UUID(const boost::uuids::uuid& uuid) : value_(uuid) {}
    explicit UUID(std::string_view str) : value_(boost::uuids::string_generator()(str)) {}

    static UUID generate() {
        return UUID(boost::uuids::random_generator()());
    }

    static UUID nil() {
        return UUID(boost::uuids::nil_uuid());
    }

    const boost::uuids::uuid& value() const { return value_; }
    std::string toString() const { return boost::uuids::to_string(value_); }
    operator std::string() const { return toString(); }
    operator const boost::uuids::uuid&() const { return value_; }

    bool operator==(const UUID& other) const { return value_ == other.value_; }
    bool operator!=(const UUID& other) const { return !(*this == other); }
    bool isNil() const { return value_ == boost::uuids::nil_uuid(); }
};

class Money {
private:
    long long cents_; // ETB * 100

public:
    Money() : cents_(0) {}
    explicit Money(long long cents) : cents_(cents) {}
    static Money fromETB(double etb) {
        return Money(static_cast<long long>(std::round(etb * 100)));
    }
    static Money fromCents(long long cents) {
        return Money(cents);
    }

    long long cents() const { return cents_; }
    double etb() const { return cents_ / 100.0; }

    std::string toString() const {
        long long whole = cents_ / 100;
        long long frac = std::llabs(cents_ % 100);
        return "ETB " + std::to_string(whole) + "." + (frac < 10 ? "0" : "") + std::to_string(frac);
    }

    Money operator+(const Money& other) const { return Money(cents_ + other.cents_); }
    Money operator-(const Money& other) const { return Money(cents_ - other.cents_); }
    Money operator*(double factor) const { return Money(static_cast<long long>(std::round(cents_ * factor))); }
    Money operator/(double divisor) const { return Money(static_cast<long long>(std::round(cents_ / divisor))); }
    Money& operator+=(const Money& other) { cents_ += other.cents_; return *this; }
    Money& operator-=(const Money& other) { cents_ -= other.cents_; return *this; }

    bool operator==(const Money& other) const { return cents_ == other.cents_; }
    bool operator!=(const Money& other) const { return !(*this == other); }
    bool operator<(const Money& other) const { return cents_ < other.cents_; }
    bool operator<=(const Money& other) const { return cents_ <= other.cents_; }
    bool operator>(const Money& other) const { return cents_ > other.cents_; }
    bool operator>=(const Money& other) const { return cents_ >= other.cents_; }
};

} // namespace delala::domain