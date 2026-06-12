#include <iostream>
#include <string>
#include <vector>
#include <memory>
#include <stdexcept>
#include <filesystem>

#include "application/commands/send_transfer.hpp"
#include "application/queries/fetch_pending.hpp"
#include "infrastructure/compression/lz4_compressor.hpp"
#include "infrastructure/transport/curl_http_transport.hpp"
#include "infrastructure/transport/network_probe.hpp"
#include "infrastructure/storage/native_file_system.hpp"

using namespace starlink;

static void print_usage(const char* prog) {
    std::cerr <<
        "Usage:\n"
        "  " << prog << " send text   <server> <sender> <receiver> <message>\n"
        "  " << prog << " send file   <server> <sender> <receiver> <path>\n"
        "  " << prog << " send image  <server> <sender> <receiver> <path>\n"
        "  " << prog << " pending     <server> <receiver>\n"
        "  " << prog << " probe       <server>\n";
}

static void log_event(const domain::events::DomainEvent& ev) {
    std::cout << "[event] " << ev.event_name() << "\n";
}

int main(int argc, char* argv[]) {
    if (argc < 3) { print_usage(argv[0]); return 1; }

    std::string cmd   = argv[1];
    std::string server = argv[2];
    if (server.back() == '/') server.pop_back();

    auto transport   = std::make_shared<infrastructure::transport::CurlHttpTransport>(30000);
    auto compressor  = std::make_shared<infrastructure::compression::LZ4Compressor>();
    auto fs          = std::make_shared<infrastructure::storage::NativeFileSystem>();
    auto probe       = std::make_shared<infrastructure::transport::NetworkProbe>(transport);

    // ── probe ─────────────────────────────────────────────────────────────────
    if (cmd == "probe") {
        auto q = probe->probe(server);
        std::cout << "rtt_ms=" << q.rtt_ms
                  << " satellite=" << (q.is_satellite ? "yes" : "no") << "\n";
        return 0;
    }

    // ── pending ───────────────────────────────────────────────────────────────
    if (cmd == "pending") {
        if (argc < 4) { print_usage(argv[0]); return 1; }
        application::queries::FetchPendingHandler handler(transport);
        try {
            auto body = handler.handle({argv[3], server});
            std::cout << body << "\n";
        } catch (const std::exception& e) {
            std::cerr << "error: " << e.what() << "\n";
            return 1;
        }
        return 0;
    }

    // ── send ──────────────────────────────────────────────────────────────────
    if (cmd == "send") {
        if (argc < 6) { print_usage(argv[0]); return 1; }
        std::string kind     = argv[3];   // text | file | image — positional after server
        // re-parse: send <kind> <server> <sender> <receiver> <data>
        // argv: 0=prog 1=send 2=<kind> 3=<server> 4=<sender> 5=<receiver> 6=<data>
        if (argc < 7) { print_usage(argv[0]); return 1; }
        kind              = argv[2];
        server            = argv[3];
        if (server.back() == '/') server.pop_back();
        std::string sender   = argv[4];
        std::string receiver = argv[5];
        std::string data_arg = argv[6];

        // Probe connection quality before sending.
        auto quality = probe->probe(server);

        application::commands::SendTransferCmd send_cmd;
        send_cmd.sender_id    = sender;
        send_cmd.receiver_id  = receiver;
        send_cmd.kind         = kind;
        send_cmd.rtt_ms       = quality.rtt_ms;
        send_cmd.is_satellite = quality.is_satellite;

        if (kind == "text") {
            send_cmd.data = std::vector<uint8_t>(data_arg.begin(), data_arg.end());
        } else {
            // data_arg is a file path
            if (!fs->exists(data_arg)) {
                std::cerr << "file not found: " << data_arg << "\n";
                return 1;
            }
            send_cmd.data     = fs->read_file(data_arg);
            send_cmd.filename = std::filesystem::path(data_arg).filename().string();
            send_cmd.mime_type = (kind == "image") ? "image/jpeg" : "application/octet-stream";
        }

        application::commands::SendTransferHandler handler(
            transport, compressor, server, log_event
        );

        try {
            auto result = handler.handle(send_cmd);
            std::cout << "transfer_id=" << result.transfer_id << "\n"
                      << "algorithm="   << result.algorithm   << "\n"
                      << "original="    << result.original_bytes   << " bytes\n"
                      << "compressed="  << result.compressed_bytes << " bytes\n"
                      << "ratio="
                      << (result.original_bytes > 0
                          ? (1.0 - double(result.compressed_bytes) / double(result.original_bytes)) * 100.0
                          : 0.0)
                      << "% saved\n";
        } catch (const std::exception& e) {
            std::cerr << "error: " << e.what() << "\n";
            return 1;
        }
        return 0;
    }

    print_usage(argv[0]);
    return 1;
}
