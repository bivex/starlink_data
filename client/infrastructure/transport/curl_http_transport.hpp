#pragma once
#include <string>
#include <vector>
#include <stdexcept>
#include <memory>
#include <curl/curl.h>

#include "domain/ports/ports.hpp"

namespace starlink::infrastructure::transport {

namespace detail {
inline size_t write_cb(char* ptr, size_t size, size_t nmemb, void* userdata) {
    auto* buf = static_cast<std::string*>(userdata);
    buf->append(ptr, size * nmemb);
    return size * nmemb;
}
} // namespace detail

// Implements ports::IHttpTransport using libcurl.
// Retry logic lives in the application layer; this adapter is pure I/O.
class CurlHttpTransport : public domain::ports::IHttpTransport {
public:
    explicit CurlHttpTransport(long timeout_ms = 30000) : timeout_ms_(timeout_ms) {
        curl_global_init(CURL_GLOBAL_DEFAULT);
    }
    ~CurlHttpTransport() override { curl_global_cleanup(); }

    Response post_multipart(
        const std::string& url,
        const std::vector<MultipartField>& fields,
        const MultipartFile* file
    ) override {
        auto* curl = curl_easy_init();
        if (!curl) throw std::runtime_error("curl_easy_init failed");

        Response resp;
        curl_mime* form = curl_mime_init(curl);

        for (const auto& f : fields) {
            curl_mimepart* part = curl_mime_addpart(form);
            curl_mime_name(part, f.name.c_str());
            curl_mime_data(part, f.value.c_str(), CURL_ZERO_TERMINATED);
        }

        if (file) {
            curl_mimepart* part = curl_mime_addpart(form);
            curl_mime_name(part, file->field_name.c_str());
            curl_mime_filename(part, file->filename.c_str());
            curl_mime_type(part, file->mime_type.c_str());
            curl_mime_data(part,
                reinterpret_cast<const char*>(file->data.data()),
                file->data.size());
        }

        curl_easy_setopt(curl, CURLOPT_URL, url.c_str());
        curl_easy_setopt(curl, CURLOPT_MIMEPOST, form);
        curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, detail::write_cb);
        curl_easy_setopt(curl, CURLOPT_WRITEDATA, &resp.body);
        curl_easy_setopt(curl, CURLOPT_TIMEOUT_MS, timeout_ms_);

        CURLcode res = curl_easy_perform(curl);
        if (res != CURLE_OK) {
            resp.error = curl_easy_strerror(res);
        } else {
            long code = 0;
            curl_easy_getinfo(curl, CURLINFO_RESPONSE_CODE, &code);
            resp.status_code = static_cast<int>(code);
        }

        curl_mime_free(form);
        curl_easy_cleanup(curl);
        return resp;
    }

    Response get(const std::string& url) override {
        auto* curl = curl_easy_init();
        if (!curl) throw std::runtime_error("curl_easy_init failed");

        Response resp;
        curl_easy_setopt(curl, CURLOPT_URL, url.c_str());
        curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, detail::write_cb);
        curl_easy_setopt(curl, CURLOPT_WRITEDATA, &resp.body);
        curl_easy_setopt(curl, CURLOPT_TIMEOUT_MS, timeout_ms_);

        CURLcode res = curl_easy_perform(curl);
        if (res != CURLE_OK) {
            resp.error = curl_easy_strerror(res);
        } else {
            long code = 0;
            curl_easy_getinfo(curl, CURLINFO_RESPONSE_CODE, &code);
            resp.status_code = static_cast<int>(code);
        }

        curl_easy_cleanup(curl);
        return resp;
    }

private:
    long timeout_ms_;
};

} // namespace starlink::infrastructure::transport
