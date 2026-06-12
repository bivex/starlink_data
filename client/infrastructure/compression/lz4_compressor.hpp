#pragma once
#include <vector>
#include <cstdint>
#include <stdexcept>
#include <string>
#include <lz4.h>

#include "domain/ports/ports.hpp"

namespace starlink::infrastructure::compression {

// Implements ports::ICompressor using LZ4 block format.
// Same marker-byte protocol as the Go server adapter.
class LZ4Compressor : public domain::ports::ICompressor {
public:
    std::string algorithm() const override { return "lz4"; }

    std::vector<uint8_t> compress(const std::vector<uint8_t>& src) override {
        if (src.empty()) return {};
        int src_size = static_cast<int>(src.size());
        int bound    = LZ4_compressBound(src_size);
        std::vector<uint8_t> dst(1 + bound);
        int n = LZ4_compress_default(
            reinterpret_cast<const char*>(src.data()),
            reinterpret_cast<char*>(dst.data() + 1),
            src_size, bound
        );
        if (n <= 0) {
            // incompressible — store raw with marker 0x00
            dst.resize(1 + src.size());
            dst[0] = 0x00;
            std::copy(src.begin(), src.end(), dst.begin() + 1);
            return dst;
        }
        dst[0] = 0x01;
        dst.resize(1 + n);
        return dst;
    }

    std::vector<uint8_t> decompress(const std::vector<uint8_t>& src, int64_t original_size) override {
        if (src.empty()) throw std::runtime_error("lz4 decompress: empty input");
        uint8_t marker = src[0];
        if (marker == 0x00) {
            return std::vector<uint8_t>(src.begin() + 1, src.end());
        }
        std::vector<uint8_t> dst(static_cast<size_t>(original_size));
        int n = LZ4_decompress_safe(
            reinterpret_cast<const char*>(src.data() + 1),
            reinterpret_cast<char*>(dst.data()),
            static_cast<int>(src.size() - 1),
            static_cast<int>(original_size)
        );
        if (n < 0) throw std::runtime_error("lz4 decompress failed: error code " + std::to_string(n));
        dst.resize(n);
        return dst;
    }
};

} // namespace starlink::infrastructure::compression
