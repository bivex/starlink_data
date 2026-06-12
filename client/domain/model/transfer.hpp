#pragma once
#include <string>
#include <vector>
#include <optional>
#include <chrono>
#include <stdexcept>
#include <cstdint>

namespace starlink::domain::model {

enum class TransferKind { Text, File, Image };

inline std::string to_string(TransferKind k) {
    switch (k) {
        case TransferKind::Text:  return "text";
        case TransferKind::File:  return "file";
        case TransferKind::Image: return "image";
    }
    return "unknown";
}

// Value object — immutable after construction.
struct TransferID {
    explicit TransferID(std::string id) : value(std::move(id)) {
        if (value.empty()) throw std::invalid_argument("TransferID must not be empty");
    }
    const std::string value;
    bool operator==(const TransferID& o) const { return value == o.value; }
};

// Value object — holds raw uncompressed bytes and metadata.
struct Payload {
    TransferKind kind;
    std::vector<uint8_t> data;
    std::string filename;
    std::string mime_type;
    int64_t original_size{0};

    static Payload make_text(const std::string& text) {
        if (text.empty()) throw std::invalid_argument("text must not be empty");
        Payload p;
        p.kind = TransferKind::Text;
        p.data = std::vector<uint8_t>(text.begin(), text.end());
        p.original_size = static_cast<int64_t>(p.data.size());
        p.mime_type = "text/plain; charset=utf-8";
        return p;
    }

    static Payload make_file(const std::string& filename, std::vector<uint8_t> data) {
        if (filename.empty()) throw std::invalid_argument("filename must not be empty");
        if (data.empty()) throw std::invalid_argument("file data must not be empty");
        Payload p;
        p.kind = TransferKind::File;
        p.filename = filename;
        p.data = std::move(data);
        p.original_size = static_cast<int64_t>(p.data.size());
        p.mime_type = "application/octet-stream";
        return p;
    }

    static Payload make_image(const std::string& filename, std::vector<uint8_t> data, std::string mime) {
        if (data.empty()) throw std::invalid_argument("image data must not be empty");
        Payload p;
        p.kind = TransferKind::Image;
        p.filename = filename;
        p.data = std::move(data);
        p.original_size = static_cast<int64_t>(p.data.size());
        p.mime_type = mime.empty() ? "image/jpeg" : std::move(mime);
        return p;
    }
};

enum class TransferStatus { Pending, Delivered, Failed };

inline std::string to_string(TransferStatus s) {
    switch (s) {
        case TransferStatus::Pending:   return "pending";
        case TransferStatus::Delivered: return "delivered";
        case TransferStatus::Failed:    return "failed";
    }
    return "unknown";
}

// Aggregate root. Invariants enforced here only.
class Transfer {
public:
    Transfer(TransferID id, Payload payload, std::string sender_id, std::string receiver_id)
        : id_(std::move(id))
        , payload_(std::move(payload))
        , sender_id_(std::move(sender_id))
        , receiver_id_(std::move(receiver_id))
        , status_(TransferStatus::Pending)
        , created_at_(std::chrono::system_clock::now())
    {
        if (sender_id_.empty())   throw std::invalid_argument("sender_id must not be empty");
        if (receiver_id_.empty()) throw std::invalid_argument("receiver_id must not be empty");
    }

    const TransferID&    id()          const { return id_; }
    const Payload&       payload()     const { return payload_; }
    const std::string&   sender_id()   const { return sender_id_; }
    const std::string&   receiver_id() const { return receiver_id_; }
    TransferStatus       status()      const { return status_; }

    void mark_delivered() {
        if (status_ == TransferStatus::Delivered)
            throw std::logic_error("transfer already delivered");
        status_ = TransferStatus::Delivered;
        delivered_at_ = std::chrono::system_clock::now();
    }

    void mark_failed() { status_ = TransferStatus::Failed; }

    std::optional<std::chrono::system_clock::time_point> delivered_at() const {
        return delivered_at_;
    }

private:
    TransferID    id_;
    Payload       payload_;
    std::string   sender_id_;
    std::string   receiver_id_;
    TransferStatus status_;
    std::chrono::system_clock::time_point created_at_;
    std::optional<std::chrono::system_clock::time_point> delivered_at_;
};

} // namespace starlink::domain::model
