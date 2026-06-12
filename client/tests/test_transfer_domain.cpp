// Minimal test runner — no external framework dependency.
#include <cassert>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

#include "domain/model/transfer.hpp"
#include "infrastructure/compression/lz4_compressor.hpp"

using namespace starlink;

static int passed = 0, failed = 0;

#define RUN(name, body) \
    do { \
        try { body; std::cout << "  PASS " #name "\n"; ++passed; } \
        catch (const std::exception& e) { \
            std::cerr << "  FAIL " #name ": " << e.what() << "\n"; ++failed; } \
    } while(0)

// ── Domain model tests ────────────────────────────────────────────────────────

void test_text_payload_invariants() {
    RUN(text_payload_ok, {
        auto p = domain::model::Payload::make_text("hello satellite");
        assert(p.kind == domain::model::TransferKind::Text);
        assert(p.original_size == 15);
    });
    RUN(text_payload_empty_throws, {
        bool threw = false;
        try { domain::model::Payload::make_text(""); }
        catch (const std::invalid_argument&) { threw = true; }
        assert(threw);
    });
}

void test_transfer_aggregate() {
    RUN(transfer_created_pending, {
        auto p = domain::model::Payload::make_text("test");
        domain::model::Transfer t(
            domain::model::TransferID("id-1"), p, "alice", "bob"
        );
        assert(t.status() == domain::model::TransferStatus::Pending);
    });
    RUN(transfer_mark_delivered, {
        auto p = domain::model::Payload::make_text("test");
        domain::model::Transfer t(
            domain::model::TransferID("id-2"), p, "alice", "bob"
        );
        t.mark_delivered();
        assert(t.status() == domain::model::TransferStatus::Delivered);
        assert(t.delivered_at().has_value());
    });
    RUN(transfer_double_delivered_throws, {
        auto p = domain::model::Payload::make_text("test");
        domain::model::Transfer t(
            domain::model::TransferID("id-3"), p, "alice", "bob"
        );
        t.mark_delivered();
        bool threw = false;
        try { t.mark_delivered(); } catch (const std::logic_error&) { threw = true; }
        assert(threw);
    });
    RUN(transfer_empty_sender_throws, {
        auto p = domain::model::Payload::make_text("test");
        bool threw = false;
        try {
            domain::model::Transfer t(domain::model::TransferID("id-4"), p, "", "bob");
        } catch (const std::invalid_argument&) { threw = true; }
        assert(threw);
    });
}

// ── LZ4 compressor tests ──────────────────────────────────────────────────────

void test_lz4_compressor() {
    infrastructure::compression::LZ4Compressor comp;

    RUN(lz4_roundtrip_text, {
        std::string msg = "hello starlink! this is a test message with some repetition repetition repetition.";
        std::vector<uint8_t> src(msg.begin(), msg.end());
        auto compressed   = comp.compress(src);
        auto decompressed = comp.decompress(compressed, static_cast<int64_t>(src.size()));
        assert(decompressed == src);
    });

    RUN(lz4_roundtrip_binary, {
        std::vector<uint8_t> src(4096);
        for (size_t i = 0; i < src.size(); ++i) src[i] = static_cast<uint8_t>(i % 256);
        auto compressed   = comp.compress(src);
        auto decompressed = comp.decompress(compressed, static_cast<int64_t>(src.size()));
        assert(decompressed == src);
    });

    RUN(lz4_compresses_repetitive_data, {
        std::vector<uint8_t> src(8192, 'A'); // highly repetitive
        auto compressed = comp.compress(src);
        // should compress significantly
        assert(compressed.size() < src.size());
    });

    RUN(lz4_algorithm_name, {
        assert(comp.algorithm() == "lz4");
    });
}

int main() {
    std::cout << "=== starlink client tests ===\n";
    test_text_payload_invariants();
    test_transfer_aggregate();
    test_lz4_compressor();
    std::cout << "\n" << passed << " passed, " << failed << " failed\n";
    return failed > 0 ? 1 : 0;
}
