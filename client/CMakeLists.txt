cmake_minimum_required(VERSION 3.20)
project(starlink_client CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

# ── Find dependencies ─────────────────────────────────────────────────────────
find_package(CURL REQUIRED)

# LZ4 — try CMake config first, fall back to pkg-config, then explicit homebrew path
find_package(lz4 QUIET)
if(NOT lz4_FOUND)
    find_package(PkgConfig REQUIRED)
    pkg_check_modules(LZ4 REQUIRED liblz4)
    # pkg_check_modules only sets LDFLAGS for link dirs when IMPORTED_TARGET is used;
    # add the lib dir explicitly so the linker can find it on macOS/Apple Silicon.
    link_directories(${LZ4_LIBRARY_DIRS})
endif()

# ── Library target (all layers except main) ───────────────────────────────────
add_library(starlink_lib STATIC
    infrastructure/compression/lz4_compressor.cpp
    infrastructure/transport/curl_http_transport.cpp
    infrastructure/transport/network_probe.cpp
    infrastructure/storage/native_file_system.cpp
)

target_include_directories(starlink_lib PUBLIC
    ${CMAKE_CURRENT_SOURCE_DIR}   # makes #include "domain/..." work everywhere
)

target_link_libraries(starlink_lib PUBLIC
    CURL::libcurl
)

if(lz4_FOUND)
    target_link_libraries(starlink_lib PUBLIC lz4::lz4)
else()
    target_include_directories(starlink_lib PUBLIC ${LZ4_INCLUDE_DIRS})
    target_link_libraries(starlink_lib PUBLIC ${LZ4_LIBRARIES})
endif()

# ── Executable ────────────────────────────────────────────────────────────────
add_executable(starlink_client presentation/cli/main.cpp)
target_link_libraries(starlink_client PRIVATE starlink_lib)

# ── Tests ─────────────────────────────────────────────────────────────────────
enable_testing()
add_executable(starlink_tests
    tests/test_transfer_domain.cpp
    tests/test_lz4_compressor.cpp
    tests/test_send_handler.cpp
)
target_link_libraries(starlink_tests PRIVATE starlink_lib)
add_test(NAME unit COMMAND starlink_tests)
