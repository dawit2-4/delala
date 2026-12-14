#pragma once

#include <string>
#include <vector>
#include <optional>
#include <cloudinary.h>
#include "../../application/service_interfaces.hpp"

namespace delala::infrastructure::cloudinary {

class CloudinaryService : public application::ICloudinaryService {
private:
    std::string cloudName_;
    std::string apiKey_;
    std::string apiSecret_;

public:
    CloudinaryService(const std::string& cloudName,
                      const std::string& apiKey,
                      const std::string& apiSecret);

    std::string uploadImage(const std::string& filePath, const std::string& publicId) override;
    std::string uploadVideo(const std::string& filePath, const std::string& publicId) override;
    std::string uploadImageFromBuffer(const std::vector<uint8_t>& buffer, const std::string& publicId) override;
    std::string uploadVideoFromBuffer(const std::vector<uint8_t>& buffer, const std::string& publicId) override;
    void deleteResource(const std::string& publicId, const std::string& resourceType) override;
    std::string generateSignedUploadParams(const std::string& folder, const std::string& resourceType) override;

private:
    std::string buildUploadUrl(const std::string& publicId, const std::string& resourceType) const;
    std::string signParams(const std::map<std::string, std::string>& params) const;
};

} // namespace delala::infrastructure::cloudinary