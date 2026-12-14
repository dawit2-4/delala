#include "cors_middleware.hpp"
#include <drogon/HttpResponse.h>

namespace delala::presentation::middleware {

CorsMiddleware::CorsMiddleware(const std::string& frontendUrl)
    : frontendUrl_(frontendUrl) {}

void CorsMiddleware::doFilter(const drogon::HttpRequestPtr& req,
                              drogon::FilterCallback&& fcb,
                              drogon::FilterChainCallback&& fccb) {
    // Handle preflight OPTIONS requests
    if (req->getMethod() == drogon::HttpMethod::Options) {
        auto resp = drogon::HttpResponse::newHttpResponse();
        resp->setStatusCode(drogon::k204NoContent);
        addCorsHeaders(resp);
        fcb(resp);
        return;
    }

    // Add CORS headers to all responses
    // We use a post-processing approach by wrapping the filter callback
    auto originalFcb = [this, fcb = std::move(fcb)](const drogon::HttpResponsePtr& resp) mutable {
        addCorsHeaders(resp);
        fcb(resp);
    };

    fccb(std::move(originalFcb));
}

void CorsMiddleware::addCorsHeaders(const drogon::HttpResponsePtr& resp) {
    resp->addHeader("Access-Control-Allow-Origin", frontendUrl_);
    resp->addHeader("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS");
    resp->addHeader("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With");
    resp->addHeader("Access-Control-Allow-Credentials", "true");
    resp->addHeader("Access-Control-Max-Age", "86400");
}

} // namespace delala::presentation::middleware