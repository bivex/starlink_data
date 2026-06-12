#pragma once
#include <vector>
#include <cstdint>
#include <string>
#include <system_error>

namespace starlink::domain::ports {

// Port: compression/decompression — implemented by LZ4 adapter.
struct ICompressor {
    virtual ~ICompressor() = default;
    virtual std::vector<uint8_t> compress(const std::vector<uint8_t>& src) = 0;
    virtual std::vector<uint8_t> decompress(const std::vector<uint8_t>& src, int64_t original_size) = 0;
    virtual std::string algorithm() const = 0;
};

// Port: HTTP transport — implemented by libcurl adapter.
struct IHttpTransport {
    virtual ~IHttpTransport() = default;

    struct Response {
        int status_code{0};
        std::string body;
        std::string error;
        bool ok() const { return status_code >= 200 && status_code < 300; }
    };

    struct MultipartField {
        std::string name;
        std::string value;
    };

    struct MultipartFile {
        std::string field_name;
        std::string filename;
        std::string mime_type;
        std::vector<uint8_t> data;
    };

    virtual Response post_multipart(
        const std::string& url,
        const std::vector<MultipartField>& fields,
        const MultipartFile* file   // nullable — text transfers have no file
    ) = 0;

    virtual Response get(const std::string& url) = 0;
};

// Port: local file system access.
struct IFileSystem {
    virtual ~IFileSystem() = default;
    virtual std::vector<uint8_t> read_file(const std::string& path) = 0;
    virtual void write_file(const std::string& path, const std::vector<uint8_t>& data) = 0;
    virtual bool exists(const std::string& path) const = 0;
};

// Port: connection quality probe.
struct INetworkProbe {
    virtual ~INetworkProbe() = default;
    struct Quality {
        double bandwidth_kbs{0};
        double rtt_ms{0};
        bool is_satellite{false};
    };
    virtual Quality probe(const std::string& host) = 0;
};

} // namespace starlink::domain::ports
