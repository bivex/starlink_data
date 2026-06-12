#pragma once
#include <string>
#include <vector>
#include <fstream>
#include <stdexcept>
#include "domain/ports/ports.hpp"

namespace starlink::infrastructure::storage {

class NativeFileSystem : public domain::ports::IFileSystem {
public:
    std::vector<uint8_t> read_file(const std::string& path) override {
        std::ifstream f(path, std::ios::binary);
        if (!f) throw std::runtime_error("cannot open: " + path);
        return {std::istreambuf_iterator<char>(f), {}};
    }

    void write_file(const std::string& path, const std::vector<uint8_t>& data) override {
        std::ofstream f(path, std::ios::binary | std::ios::trunc);
        if (!f) throw std::runtime_error("cannot write: " + path);
        f.write(reinterpret_cast<const char*>(data.data()), static_cast<std::streamsize>(data.size()));
    }

    bool exists(const std::string& path) const override {
        std::ifstream f(path);
        return f.good();
    }
};

} // namespace starlink::infrastructure::storage
