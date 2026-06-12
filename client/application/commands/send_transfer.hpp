#pragma once
#include <string>
#include <vector>
#include <functional>
#include <stdexcept>
#include <memory>

#include "domain/ports/ports.hpp"
#include "domain/events/events.hpp"

namespace starlink::application::commands {

// Input DTO — no domain types cross this boundary.
struct SendTransferCmd {
    std::string sender_id;
    std::string receiver_id;
    std::string kind;          // "text" | "file" | "image"
    std::vector<uint8_t> data;
    std::string filename;
    std::string mime_type;
    double bandwidth_kbs{0};
    double rtt_ms{0};
    bool is_satellite{false};
};

// Output DTO.
struct SendTransferResult {
    std::string transfer_id;
    std::string algorithm;
    int64_t original_bytes{0};
    int64_t compressed_bytes{0};
};

class SendTransferHandler {
public:
    SendTransferHandler(
        std::shared_ptr<domain::ports::IHttpTransport> transport,
        std::shared_ptr<domain::ports::ICompressor>    compressor,
        std::string server_base_url,
        std::function<void(const domain::events::DomainEvent&)> publisher
    )
        : transport_(std::move(transport))
        , compressor_(std::move(compressor))
        , base_url_(std::move(server_base_url))
        , publisher_(std::move(publisher))
    {}

    SendTransferResult handle(const SendTransferCmd& cmd) {
        if (cmd.sender_id.empty())   throw std::invalid_argument("sender_id required");
        if (cmd.receiver_id.empty()) throw std::invalid_argument("receiver_id required");
        if (cmd.kind.empty())        throw std::invalid_argument("kind required");
        if (cmd.data.empty())        throw std::invalid_argument("data required");

        // Compress locally before sending — saves satellite bandwidth.
        auto compressed = compressor_->compress(cmd.data);
        // Note: server re-compresses from raw; local compression is for
        // progress reporting only. Server receives raw data to allow
        // image optimization server-side.

        std::vector<domain::ports::IHttpTransport::MultipartField> fields = {
            {"kind",         cmd.kind},
            {"sender_id",    cmd.sender_id},
            {"receiver_id",  cmd.receiver_id},
            {"bandwidth_kbs", std::to_string(cmd.bandwidth_kbs)},
            {"rtt_ms",       std::to_string(cmd.rtt_ms)},
            {"is_satellite", cmd.is_satellite ? "true" : "false"},
        };

        domain::ports::IHttpTransport::MultipartFile* file_ptr = nullptr;
        domain::ports::IHttpTransport::MultipartFile file_field;

        if (cmd.kind == "text") {
            fields.push_back({"text", std::string(cmd.data.begin(), cmd.data.end())});
        } else {
            file_field.field_name = "file";
            file_field.filename   = cmd.filename;
            file_field.mime_type  = cmd.mime_type;
            file_field.data       = cmd.data;
            file_ptr = &file_field;
        }

        auto resp = transport_->post_multipart(base_url_ + "/transfers", fields, file_ptr);
        if (!resp.ok()) {
            domain::events::TransferFailed ev;
            ev.reason = resp.error.empty() ? resp.body : resp.error;
            publisher_(ev);
            throw std::runtime_error("server error " + std::to_string(resp.status_code) + ": " + resp.body);
        }

        // Parse transfer_id from JSON response (minimal, no heavy dependency).
        std::string tid = extract_json_string(resp.body, "transfer_id");
        std::string alg = extract_json_string(resp.body, "algorithm");

        SendTransferResult result;
        result.transfer_id    = tid;
        result.algorithm      = alg;
        result.original_bytes = static_cast<int64_t>(cmd.data.size());
        result.compressed_bytes = static_cast<int64_t>(compressed.size());

        domain::events::TransferSent ev;
        ev.transfer_id      = tid;
        ev.original_bytes   = result.original_bytes;
        ev.compressed_bytes = result.compressed_bytes;
        ev.algorithm        = alg;
        publisher_(ev);

        return result;
    }

private:
    std::shared_ptr<domain::ports::IHttpTransport> transport_;
    std::shared_ptr<domain::ports::ICompressor>    compressor_;
    std::string base_url_;
    std::function<void(const domain::events::DomainEvent&)> publisher_;

    // Minimal JSON string extractor — avoids pulling in nlohmann/rapidjson.
    // Replace with a proper JSON library if the response schema grows.
    static std::string extract_json_string(const std::string& json, const std::string& key) {
        std::string needle = "\"" + key + "\":\"";
        auto pos = json.find(needle);
        if (pos == std::string::npos) return {};
        pos += needle.size();
        auto end = json.find('"', pos);
        if (end == std::string::npos) return {};
        return json.substr(pos, end - pos);
    }
};

} // namespace starlink::application::commands
