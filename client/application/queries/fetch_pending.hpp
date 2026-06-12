#pragma once
#include <string>
#include <vector>
#include <cstdint>
#include <stdexcept>
#include <memory>

#include "domain/ports/ports.hpp"

namespace starlink::application::queries {

struct FetchPendingQuery {
    std::string receiver_id;
    std::string server_base_url;
};

struct TransferView {
    std::string id;
    std::string kind;
    std::string sender_id;
    std::string receiver_id;
    std::string status;
    int64_t original_size{0};
    std::string filename;
    std::string mime_type;
    std::string created_at;
    std::string delivered_at;
};

class FetchPendingHandler {
public:
    explicit FetchPendingHandler(
        std::shared_ptr<domain::ports::IHttpTransport> transport
    ) : transport_(std::move(transport)) {}

    // Returns raw JSON body for the caller to display or parse.
    std::string handle(const FetchPendingQuery& q) {
        if (q.receiver_id.empty())
            throw std::invalid_argument("receiver_id required");
        auto resp = transport_->get(q.server_base_url + "/transfers/pending/" + q.receiver_id);
        if (!resp.ok())
            throw std::runtime_error("server error " + std::to_string(resp.status_code) + ": " + resp.body);
        return resp.body;
    }

private:
    std::shared_ptr<domain::ports::IHttpTransport> transport_;
};

} // namespace starlink::application::queries
