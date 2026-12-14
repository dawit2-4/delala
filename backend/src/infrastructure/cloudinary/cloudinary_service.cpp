#include "cloudinary_service.hpp"
#include <cloudinary.h>
#include <openssl/hmac.h>
#include <openssl/sha.h>
#include <iomanip>
#include <sstream>
#include <ctime>
#include <map>

namespace delala::infrastructure::cloudinary {

CloudinaryService::CloudinaryService(const std::string& cloudName,
                                     const std::string& apiKey,
                                     const std::string& apiSecret)
    : cloudName_(cloudName), apiKey_(apiKey), apiSecret_(apiSecret) {
    // Initialize Cloudinary
    cloudinary::Cloudinary::init(cloudName, apiKey, apiSecret);
}

std::string CloudinaryService::uploadImage(const std::string& filePath, const std::string& publicId) {
    try {
        cloudinary::Cloudinary cld;
        auto result = cld.uploader().upload(filePath, cloudinary::UploadParams()
            .public_id(publicId)
            .resource_type("image")
            .folder("delala/properties")
            .transformation("quality=auto:good,f=auto,w=1200"));
        return result.url();
    } catch (const std::exception& e) {
        throw std::runtime_error("Failed to upload image: " + std::string(e.what()));
    }
}

std::string CloudinaryService::uploadVideo(const std::string& filePath, const std::string& publicId) {
    try {
        cloudinary::Cloudinary cld;
        auto result = cld.uploader().upload(filePath, cloudinary::UploadParams()
            .public_id(publicId)
            .resource_type("video")
            .folder("delala/properties"));
        return result.url();
    } catch (const std::exception& e) {
        throw std::runtime_error("Failed to upload video: " + std::string(e.what()));
    }
}

std::string CloudinaryService::uploadImageFromBuffer(const std::vector<uint8_t>& buffer, const std::string& publicId) {
    try {
        cloudinary::Cloudinary cld;
        // For buffer upload, we need to save to temp file or use streaming
        // This is a simplified implementation
        std::string tempPath = "/tmp/" + publicId + "_temp";
        std::ofstream file(tempPath, std::ios::binary);
        file.write(reinterpret_cast<const char*>(buffer.data()), buffer.size());
        file.close();

        auto result = cld.uploader().upload(tempPath, cloudinary::UploadParams()
            .public_id(publicId)
            .resource_type("image")
            .folder("delala/properties")
            .transformation("quality=auto:good,f=auto,w=1200"));

        std::remove(tempPath.c_str());
        return result.url();
    } catch (const std::exception& e) {
        throw std::runtime_error("Failed to upload image from buffer: " + std::string(e.what()));
    }
}

std::string CloudinaryService::uploadVideoFromBuffer(const std::vector<uint8_t>& buffer, const std::string& publicId) {
    try {
        cloudinary::Cloudinary cld;
        std::string tempPath = "/tmp/" + publicId + "_temp";
        std::ofstream file(tempPath, std::ios::binary);
        file.write(reinterpret_cast<const char*>(buffer.data()), buffer.size());
        file.close();

        auto result = cld.uploader().upload(tempPath, cloudinary::UploadParams()
            .public_id(publicId)
            .resource_type("video")
            .folder("delala/properties"));

        std::remove(tempPath.c_str());
        return result.url();
    } catch (const std::exception& e) {
        throw std::runtime_error("Failed to upload video from buffer: " + std::string(e.what()));
    }
}

void CloudinaryService::deleteResource(const std::string& publicId, const std::string& resourceType) {
    try {
        cloudinary::Cloudinary cld;
        cld.uploader().destroy(publicId, cloudinary::DestroyParams().resource_type(resourceType));
    } catch (const std::exception& e) {
        throw std::runtime_error("Failed to delete resource: " + std::string(e.what()));
    }
}

std::string CloudinaryService::generateSignedUploadParams(const std::string& folder, const std::string& resourceType) {
    // Generate signed upload parameters for direct browser upload
    // This is a simplified implementation
    std::time_t timestamp = std::time(nullptr);
    std::map<std::string, std::string> params = {
        {"timestamp", std::to_string(timestamp)},
        {"folder", folder},
        {"resource_type", resourceType}
    };

    std::string signature = signParams(params);
    params["signature"] = signature;
    params["api_key"] = apiKey_;

    // Build query string
    std::stringstream ss;
    for (auto it = params.begin(); it != params.end(); ++it) {
        if (it != params.begin()) ss << "&";
        ss << it->first << "=" << it->second;
    }

    return ss.str();
}

std::string CloudinaryService::signParams(const std::map<std::string, std::string>& params) const {
    std::stringstream ss;
    for (auto it = params.begin(); it != params.end(); ++it) {
        if (it != params.begin()) ss << "&";
        ss << it->first << "=" << it->second;
    }
    ss << apiSecret_;

    unsigned char hash[SHA256_DIGEST_LENGTH];
    HMAC(EVP_sha256(), apiSecret_.c_str(), apiSecret_.length(),
         reinterpret_cast<const unsigned char*>(ss.str().c_str()), ss.str().length(),
         hash, nullptr);

    std::stringstream hexStream;
    for (int i = 0; i < SHA256_DIGEST_LENGTH; ++i) {
        hexStream << std::hex << std::setw(2) << std::setfill('0') << static_cast<int>(hash[i]);
    }

    return hexStream.str();
}

std::string CloudinaryService::buildUploadUrl(const std::string& publicId, const std::string& resourceType) const {
    return "https://api.cloudinary.com/v1_1/" + cloudName_ + "/" + resourceType + "/upload";
}

} // namespace delala::infrastructure::cloudinary