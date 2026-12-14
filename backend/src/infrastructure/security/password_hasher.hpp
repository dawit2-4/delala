#pragma once

#include <string>
#include <string_view>
#include <array>
#include <sodium.h>
#include "../../application/service_interfaces.hpp"

namespace delala::infrastructure::security {

class Argon2PasswordHasher : public application::IPasswordHasher {
public:
    Argon2PasswordHasher();

    std::string hash(const std::string& password) override;
    bool verify(const std::string& password, const std::string& hash) override;

private:
    static constexpr size_t HASH_LENGTH = crypto_pwhash_STRBYTES;
    static constexpr unsigned long long OPS_LIMIT = crypto_pwhash_OPSLIMIT_INTERACTIVE;
    static constexpr size_t MEM_LIMIT = crypto_pwhash_MEMLIMIT_INTERACTIVE;

    bool isValidHash(const std::string& hash) const;
};

} // namespace delala::infrastructure::security