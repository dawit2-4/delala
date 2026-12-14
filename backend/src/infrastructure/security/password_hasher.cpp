#include "password_hasher.hpp"
#include <stdexcept>
#include <cstring>

namespace delala::infrastructure::security {

Argon2PasswordHasher::Argon2PasswordHasher() {
    if (sodium_init() < 0) {
        throw std::runtime_error("Failed to initialize libsodium");
    }
}

std::string Argon2PasswordHasher::hash(const std::string& password) {
    char hash[HASH_LENGTH];
    int result = crypto_pwhash_str(
        hash,
        password.c_str(),
        password.length(),
        OPS_LIMIT,
        MEM_LIMIT
    );

    if (result != 0) {
        throw std::runtime_error("Failed to hash password");
    }

    return std::string(hash);
}

bool Argon2PasswordHasher::verify(const std::string& password, const std::string& hash) {
    if (!isValidHash(hash)) {
        return false;
    }

    int result = crypto_pwhash_str_verify(
        hash.c_str(),
        password.c_str(),
        password.length()
    );

    return result == 0;
}

bool Argon2PasswordHasher::isValidHash(const std::string& hash) const {
    return hash.length() == HASH_LENGTH - 1 && hash.starts_with("$argon2");
}

} // namespace delala::infrastructure::security