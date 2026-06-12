package compression_test

import (
	"bytes"
	"strings"
	"testing"

	"starlink/server/infrastructure/compression"
)

func TestLZ4_Algorithm(t *testing.T) {
	c := compression.NewLZ4Compressor()
	if c.Algorithm() != "lz4" {
		t.Errorf("want lz4, got %s", c.Algorithm())
	}
}

func TestLZ4_RoundtripText(t *testing.T) {
	c := compression.NewLZ4Compressor()
	src := []byte("hello starlink! repetition repetition repetition compression test.")
	compressed, err := c.Compress(src)
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	got, err := c.Decompress(compressed, int64(len(src)))
	if err != nil {
		t.Fatalf("decompress: %v", err)
	}
	if !bytes.Equal(got, src) {
		t.Errorf("roundtrip mismatch: got %q, want %q", got, src)
	}
}

func TestLZ4_RoundtripBinary(t *testing.T) {
	c := compression.NewLZ4Compressor()
	src := make([]byte, 4096)
	for i := range src {
		src[i] = byte(i % 256)
	}
	compressed, err := c.Compress(src)
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	got, err := c.Decompress(compressed, int64(len(src)))
	if err != nil {
		t.Fatalf("decompress: %v", err)
	}
	if !bytes.Equal(got, src) {
		t.Error("binary roundtrip mismatch")
	}
}

func TestLZ4_CompressesRepetitiveData(t *testing.T) {
	c := compression.NewLZ4Compressor()
	src := []byte(strings.Repeat("AAAA", 2048)) // 8KB repetitive
	compressed, err := c.Compress(src)
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	if len(compressed) >= len(src) {
		t.Errorf("expected compression: compressed=%d original=%d", len(compressed), len(src))
	}
}

func TestLZ4_EmptyDecompress(t *testing.T) {
	c := compression.NewLZ4Compressor()
	_, err := c.Decompress(nil, 0)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}
