#pragma once
#include <string>
#include <chrono>

namespace starlink::domain::events {

struct DomainEvent {
    virtual ~DomainEvent() = default;
    virtual std::string event_name() const = 0;
    std::chrono::system_clock::time_point occurred_at{std::chrono::system_clock::now()};
};

struct TransferQueued : DomainEvent {
    std::string transfer_id;
    std::string kind;
    std::string receiver_id;
    std::string event_name() const override { return "transfer.queued"; }
};

struct TransferSent : DomainEvent {
    std::string transfer_id;
    int64_t original_bytes{0};
    int64_t compressed_bytes{0};
    std::string algorithm;
    std::string event_name() const override { return "transfer.sent"; }
};

struct TransferFailed : DomainEvent {
    std::string transfer_id;
    std::string reason;
    std::string event_name() const override { return "transfer.failed"; }
};

} // namespace starlink::domain::events
