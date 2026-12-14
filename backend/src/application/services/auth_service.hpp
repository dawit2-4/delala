#pragma once

#include <optional>
#include <string>
#include <memory>
#include "../dtos.hpp"
#include "../service_interfaces.hpp"
#include "../../domain/entities.hpp"
#include "../../domain/value_objects.hpp"
#include "../../domain/enums.hpp"

namespace delala::application::services {

class AuthService : public IAuthService {
private:
    std::shared_ptr<IUserRepository> userRepository_;
    std::shared_ptr<IPasswordHasher> passwordHasher_;
    std::shared_ptr<IJwtService> jwtService_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

public:
    AuthService(std::shared_ptr<IUserRepository> userRepository,
                std::shared_ptr<IPasswordHasher> passwordHasher,
                std::shared_ptr<IJwtService> jwtService,
                std::shared_ptr<IAuditLogRepository> auditLogRepository);

    LoginResponse login(const LoginRequest& request, const std::string& ipAddress, const std::string& userAgent) override;
    RefreshTokenResponse refreshToken(const RefreshTokenRequest& request) override;
    RegisterResponse registerUser(const RegisterRequest& request, const std::string& ipAddress, const std::string& userAgent) override;
    std::optional<domain::User> validateToken(const std::string& token) override;
    ChangePasswordResponse changePassword(const domain::UUID& userId, const ChangePasswordRequest& request) override;
    ForgotPasswordResponse forgotPassword(const ForgotPasswordRequest& request) override;
    ResetPasswordResponse resetPassword(const ResetPasswordRequest& request) override;
    VerifyEmailResponse verifyEmail(const VerifyEmailRequest& request) override;
    ResendVerificationResponse resendVerification(const ResendVerificationRequest& request) override;
};

} // namespace delala::application::services