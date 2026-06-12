# Starlink Transfer System

Real-time text/file/image transfer optimized for satellite links (Starlink/LEO).
LZ4 compression + progressive JPEG + adaptive quality based on measured RTT.

## Architecture

Hexagonal (ports & adapters) across both server and client.
Domain has zero dependencies on infrastructure, frameworks, or transport.

```
domain/        — aggregates, value objects, domain events, port interfaces
application/   — use-case handlers (commands + queries), pure orchestration
infrastructure/ — LZ4, libcurl, in-memory repo, image optimizer (implement ports)
presentation/  — HTTP router (Go) / CLI (C++)
```

## Server (Go)

### Requirements
- Go 1.22+

### Build & run

```sh
cd server
go build ./...
LISTEN_ADDR=:8080 go run .
```

### API

| Method | Path | Description |
|--------|------|-------------|
| POST | /transfers | Send text, file, or image |
| GET | /transfers/{id} | Fetch transfer by ID |
| GET | /transfers/pending/{receiver} | Poll pending transfers for a receiver |
| GET | /health | Health check |

#### Send text

```sh
curl -X POST http://localhost:8080/transfers \
  -F kind=text \
  -F sender_id=alice \
  -F receiver_id=bob \
  -F text="hello over satellite" \
  -F bandwidth_kbs=15 \
  -F is_satellite=true
```

#### Send file

```sh
curl -X POST http://localhost:8080/transfers \
  -F kind=file \
  -F sender_id=alice \
  -F receiver_id=bob \
  -F file=@/path/to/document.pdf \
  -F bandwidth_kbs=15 \
  -F is_satellite=true
```

#### Send image

```sh
curl -X POST http://localhost:8080/transfers \
  -F kind=image \
  -F sender_id=alice \
  -F receiver_id=bob \
  -F file=@/path/to/photo.jpg \
  -F bandwidth_kbs=15 \
  -F is_satellite=true
```

### Tests

```sh
cd server && go test ./...
```

## Client (C++)

### Requirements
- CMake 3.20+
- C++20 compiler (AppleClang 17+, GCC 11+, MSVC 2022+)
- libcurl
- liblz4

```sh
brew install lz4  # macOS
apt install liblz4-dev libcurl4-openssl-dev  # Debian/Ubuntu
```

### Build

```sh
cd client
cmake -B build -DCMAKE_BUILD_TYPE=Release
cmake --build build
```

### Usage

```sh
# Probe connection quality
./build/starlink_client probe http://localhost:8080

# Send text
./build/starlink_client send text http://localhost:8080 alice bob "hello"

# Send file
./build/starlink_client send file http://localhost:8080 alice bob /path/to/file.bin

# Send image
./build/starlink_client send image http://localhost:8080 alice bob /path/to/photo.jpg

# Poll pending transfers
./build/starlink_client pending http://localhost:8080 bob
```

### Tests

```sh
./build/starlink_tests
```

## Compression protocol

LZ4 block format with a 1-byte marker prefix:
- `0x01` — compressed block follows
- `0x00` — incompressible, raw data follows

Same protocol implemented in both Go server and C++ client — they interoperate.

## Configuration

| Env var | Default | Description |
|---------|---------|-------------|
| LISTEN_ADDR | `:8080` | Server listen address |

## Satellite optimizations

- **LZ4** — <1ms compression latency, ~2.1x ratio, ideal for 15 KB/s links
- **Progressive JPEG** — quality adapts to measured bandwidth (30% satellite / 60% mobile / 85% fast)
- **RTT probe** — client measures RTT before each send, sets `is_satellite=true` when RTT > 150ms
- **Adaptive quality advisor** — server selects JPEG quality from connection hint headers
- **Connection timeout** — 30s default, configurable per transport
