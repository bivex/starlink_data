package compression

import (
	"fmt"

	"github.com/pierrec/lz4/v4"
)

// LZ4Compressor implements ports.Compressor using LZ4 framing.
// It is the primary compressor for satellite links — <1ms latency per KB.
type LZ4Compressor struct{}

func NewLZ4Compressor() *LZ4Compressor { return &LZ4Compressor{} }

func (c *LZ4Compressor) Algorithm() string { return "lz4" }

func (c *LZ4Compressor) Compress(src []byte) ([]byte, error) {
	dst := make([]byte, lz4.CompressBlockBound(len(src)))
	var compressor lz4.Compressor
	n, err := compressor.CompressBlock(src, dst)
	if err != nil {
		return nil, fmt.Errorf("lz4 compress: %w", err)
	}
	if n == 0 {
		// data is incompressible — return as-is with a marker prefix
		out := make([]byte, 1+len(src))
		out[0] = 0x00 // incompressible marker
		copy(out[1:], src)
		return out, nil
	}
	// compressed marker prefix
	out := make([]byte, 1+n)
	out[0] = 0x01
	copy(out[1:], dst[:n])
	return out, nil
}

func (c *LZ4Compressor) Decompress(src []byte, originalSize int64) ([]byte, error) {
	if len(src) == 0 {
		return nil, fmt.Errorf("lz4 decompress: empty input")
	}
	marker := src[0]
	data := src[1:]
	if marker == 0x00 {
		// was incompressible, stored raw
		out := make([]byte, len(data))
		copy(out, data)
		return out, nil
	}
	dst := make([]byte, originalSize)
	n, err := lz4.UncompressBlock(data, dst)
	if err != nil {
		return nil, fmt.Errorf("lz4 decompress: %w", err)
	}
	return dst[:n], nil
}
