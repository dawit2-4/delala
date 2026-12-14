#include "auth_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>
#include <algorithm>

namespace delala::application::services {

AuthService::AuthService(std::shared_ptr<IUserRepository> userRepository,
                         std::shared_ptr<IPasswordHasher> passwordHasher,
                         std::shared_ptr<IJwtService> jwtService,
                         std::shared_ptr<IAuditLogRepository> auditLogRepository)
    : userRepository_(userRepository), passwordHasher_(passwordHasher), jwtService_(jwtService), auditLogRepository_(auditLogRepository) {}

void AuthService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                           const std::string& entityType, const std::optional<domain::UUID>& entityId,
                           const std::string& ipAddress, const std::string& userAgent) {
    domain::AuditLog log;
    log.id = domain::UUID(boost::uuids::random_generator()());
    log.userId = userId;
    log.action = action;
    log.entityType = entityType;
    log.entityId = entityId;
    log.ipAddress = ipAddress;
    log.userAgent = userAgent;
    log.createdAt = std::chrono::system_clock::now();
    auditLogRepository_->save(log);
}

LoginResponse AuthService::login(const LoginRequest& request, const std::string& ipAddress, const std::string& userAgent) {
    // Find user by phone number
    domain::PhoneNumber phone(request.phoneNumber);
    auto userOpt = userRepository_->findByPhoneNumber(phone);

    if (!userOpt) {
        logAudit(std::nullopt, "LOGIN_FAILED", "User", std::nullopt, ipAddress, userAgent);
        throw domain::AuthenticationException("Invalid phone number or password");
    }

    auto& user = *userOpt;

    if (!user.isActive) {
        logAudit(user.id, "LOGIN_FAILED_INACTIVE", "User", user.id, ipAddress, userAgent);
        throw domain::AuthenticationException("Account is deactivated");
    }

    // Verify password
    if (!passwordHasher_->verify(user.passwordHash, request.password)) {
        logAudit(user.id, "LOGIN_FAILED", "User", user.id, ipAddress, userAgent);
        throw domain::AuthenticationException("Invalid phone number or password");
    }

    // Generate tokens
    std::string accessToken = jwtService_->generateAccessToken(user.id, user.role);
    std::string refreshToken = jwtService_->generateRefreshToken(user.id);

    // Update last login (could add last_login_at field to user)
    logAudit(user.id, "LOGIN_SUCCESS", "User", user.id, ipAddress, userAgent);

    LoginResponse response;
    response.accessToken = accessToken;
    response.refreshToken = refreshToken;
    response.user = UserDto{
        .id = user.id.toString(),
        .fullName = user.fullName,
        .phoneNumber = user.phoneNumber,
        .email = user.email.value_or(""),
        .role = domain::toString(user.role),
        .isActive = user.isActive,
        .createdAt = user.createdAt
    };

    return response;
}

RefreshTokenResponse AuthService::refreshToken(const RefreshTokenRequest& request) {
    auto claimsOpt = jwtService_->validateRefreshToken(request.refreshToken);
    if (!claimsOpt) {
        throw domain::AuthenticationException("Invalid refresh token");
    }

    auto userId = domain::UUID(claimsOpt->sub);
    auto userOpt = userRepository_->findById(userId);
    if (!userOpt || !userOpt->isActive) {
        throw domain::AuthenticationException("User not found or inactive");
    }

    std::string accessToken = jwtService_->generateAccessToken(userId, userOpt->role);
    std::string newRefreshToken = jwtService_->generateRefreshToken(userId);

    RefreshTokenResponse response;
    response.accessToken = accessToken;
    response.refreshToken = newRefreshToken;
    return response;
}

RegisterResponse AuthService::registerUser(const RegisterRequest& request, const std::string& ipAddress, const std::string& userAgent) {
    // Validate phone number format
    domain::PhoneNumber phone(request.phoneNumber);

    // Check if user already exists
    if (userRepository_->existsByPhoneNumber(phone)) {
        throw domain::ValidationException("Phone number already registered");
    }

    if (request.email && userRepository_->existsByEmail(domain::Email(*request.email))) {
        throw domain::ValidationException("Email already registered");
    }

    // Hash password
    domain::Password password(request.password);
    std::string passwordHash = passwordHasher_->hash(password.value());

    // Create user
    domain::User user;
    user.id = domain::UUID(boost::uuids::random_generator()());
    user.fullName = request.fullName;
    user.phoneNumber = phone.value();
    user.email = request.email ? std::optional<std::string>(domain::Email(*request.email).value()) : std::nullopt;
    user.passwordHash = passwordHash;
    user.role = domain::UserRole::CUSTOMER;
    user.isActive = true;
    user.createdAt = std::chrono::system_clock::now();
    user.updatedAt = user.createdAt;

    userRepository_->save(user);

    // Generate tokens
    std::string accessToken = jwtService_->generateAccessToken(user.id, user.role);
    std::string refreshToken = jwtService_->generateRefreshToken(user.id);

    logAudit(user.id, "USER_REGISTERED", "User", user.id, ipAddress, userAgent);

    RegisterResponse response;
    response.accessToken = accessToken;
    response.refreshToken = refreshToken;
    response.user = UserDto{
        .id = user.id.toString(),
        .fullName = user.fullName,
        .phoneNumber = user.phoneNumber,
        .email = user.email.value_or(""),
        .role = domain::toString(user.role),
        .isActive = user.isActive,
        .createdAt = user.createdAt
    };

    return response;
}

std::optional<domain::User> AuthService::validateToken(const std::string& token) {
    auto claimsOpt = jwtService_->validateAccessToken(token);
    if (!claimsOpt) return std::nullopt;

    auto userId = domain::UUID(claimsOpt->sub);
    auto userOpt = userRepository_->findById(userId);
    if (!userOpt || !userOpt->isActive) return std::nullopt;

    return userOpt;
}

ChangePasswordResponse AuthService::changePassword(const domain::UUID& userId, const ChangePasswordRequest& request) {
    auto userOpt = userRepository_->findById(userId);
    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    auto& user = *userOpt;

    if (!passwordHasher_->verify(user.passwordHash, request.currentPassword)) {
        throw domain::AuthenticationException("Current password is incorrect");
    }

    domain::Password newPassword(request.newPassword);
    user.passwordHash = passwordHasher_->hash(newPassword.value());
    user.updatedAt = std::chrono::system_clock::now();
    userRepository_->update(user);

    logAudit(userId, "PASSWORD_CHANGED", "User", userId, "", "");

    ChangePasswordResponse response;
    response.success = true;
    response.message = "Password changed successfully";
    return response;
}

ForgotPasswordResponse AuthService::forgotPassword(const ForgotPasswordRequest& request) {
    domain::PhoneNumber phone(request.phoneNumber);
    auto userOpt = userRepository_->findByPhoneNumber(phone);

    // Always return success to prevent phone enumeration
    ForgotPasswordResponse response;
    response.success = true;
    response.message = "If the phone number is registered, a reset code has been sent";

    if (userOpt) {
        // In a real implementation, send SMS with reset code
        // For now, just log the audit
        logAudit(userOpt->id, "PASSWORD_RESET_REQUESTED", "User", userOpt->id, "", "");
    }

    return response;
}

ResetPasswordResponse AuthService::resetPassword(const ResetPasswordRequest& request) {
    domain::PhoneNumber phone(request.phoneNumber);
    auto userOpt = userRepository_->findByPhoneNumber(phone);

    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    auto& user = *userOpt;

    // In a real implementation, verify the reset code here
    // For now, just reset the password
    domain::Password newPassword(request.newPassword);
    user.passwordHash = passwordHasher_->hash(newPassword.value());
    user.updatedAt = std::chrono::system_clock::now();
    userRepository_->update(user);

    logAudit(user.id, "PASSWORD_RESET", "User", user.id, "", "");

    ResetPasswordResponse response;
    response.success = true;
    response.message = "Password reset successfully";
    return response;
}

VerifyEmailResponse AuthService::verifyEmail(const VerifyEmailRequest& request) {
    auto userOpt = userRepository_->findById(domain::UUID(request.userId));
    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    // In a real implementation, verify the email code
    // For now, just mark as verified (could add email_verified field)

    VerifyEmailResponse response;
    response.success = true;
    response.message = "Email verified successfully";
    return response;
}

ResendVerificationResponse AuthService::resendVerification(const ResendVerificationRequest& request) {
    auto userOpt = userRepository_->findById(domain::UUID(request.userId));
    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    // In a real implementation, send verification email/SMS

    ResendVerificationResponse response;
    response.success = true;
    response.message = "Verification code sent";
    return response;
}

} // namespace delala::application::services