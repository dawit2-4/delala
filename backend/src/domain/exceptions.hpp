#pragma once

#include <stdexcept>
#include <string>
#include <optional>

namespace delala::domain {

class DomainException : public std::runtime_error {
public:
    using std::runtime_error::runtime_error;
};

class ValidationException : public DomainException {
public:
    explicit ValidationException(const std::string& message) : DomainException(message) {}
};

class NotFoundException : public DomainException {
public:
    explicit NotFoundException(const std::string& message) : DomainException(message) {}
};

class UnauthorizedException : public DomainException {
public:
    explicit UnauthorizedException(const std::string& message) : DomainException(message) {}
};

class ForbiddenException : public DomainException {
public:
    explicit ForbiddenException(const std::string& message) : DomainException(message) {}
};

class ConflictException : public DomainException {
public:
    explicit ConflictException(const std::string& message) : DomainException(message) {}
};

class BusinessRuleException : public DomainException {
public:
    explicit BusinessRuleException(const std::string& message) : DomainException(message) {}
};

class DatabaseException : public DomainException {
public:
    explicit DatabaseException(const std::string& message) : DomainException(message) {}
};

class ExternalServiceException : public DomainException {
public:
    explicit ExternalServiceException(const std::string& message) : DomainException(message) {}
};

} // namespace delala::domain