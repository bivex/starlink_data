#pragma once
#include <string>
#include <chrono>
#include "domain/ports/ports.hpp"

namespace starlink::infrastructure::transport {

// Measures RTT to server by timing a GET /health request.
class NetworkProbe : public domain::ports::INetworkProbe {
public:
    explicit NetworkProbe(std::shared_ptr<domain::ports::IHttpTransport> transport)
        : transport_(std::move(transport)) {}

    Quality probe(const std::string& host) override {
        Quality q;
        auto start = std::chrono::steady_clock::now();
        auto resp  = transport_->get(host + "/health");
        auto end   = std::chrono::steady_clock::now();
        if (!resp.ok()) return q;
        q.rtt_ms = std::chrono::duration<double, std::milli>(end - start).count();
        // Heuristic: RTT > 150ms on a good connection suggests satellite.
        q.is_satellite = q.rtt_ms > 150.0;
        return q;
    }

private:
    std::shared_ptr<domain::ports::IHttpTransport> transport_;
};

} // namespace starlink::infrastructure::transport
