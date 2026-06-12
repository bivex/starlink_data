package compression

import (
	"fmt"

	"starlink/server/domain/ports"
)

// QualityAdvisor implements ports.QualityAdvisor.
// Derives JPEG quality and compression hints from connection telemetry.
type QualityAdvisor struct{}

func NewQualityAdvisor() *QualityAdvisor { return &QualityAdvisor{} }

func (a *QualityAdvisor) JPEGQuality(q ports.ConnectionQuality) int {
	switch {
	case q.IsSatellite || q.BandwidthKBs > 0 && q.BandwidthKBs < 50:
		return 30
	case q.BandwidthKBs < 200:
		return 60
	default:
		return 85
	}
}

func (a *QualityAdvisor) ShouldUseDict(q ports.ConnectionQuality) bool {
	// dictionary compression helps most on very slow links with repetitive text
	return q.BandwidthKBs > 0 && q.BandwidthKBs < 30
}

// AdaptiveCompressor selects LZ4 by default, future implementations
// can swap in Snappy or zstd without touching application code.
type AdaptiveCompressor struct {
	primary  ports.Compressor
	fallback ports.Compressor
}

func NewAdaptiveCompressor(primary, fallback ports.Compressor) *AdaptiveCompressor {
	return &AdaptiveCompressor{primary: primary, fallback: fallback}
}

func (c *AdaptiveCompressor) Algorithm() string { return c.primary.Algorithm() }

func (c *AdaptiveCompressor) Compress(src []byte) ([]byte, error) {
	out, err := c.primary.Compress(src)
	if err != nil {
		return c.fallback.Compress(src)
	}
	return out, nil
}

func (c *AdaptiveCompressor) Decompress(src []byte, originalSize int64) ([]byte, error) {
	if len(src) == 0 {
		return nil, fmt.Errorf("decompress: empty input")
	}
	out, err := c.primary.Decompress(src, originalSize)
	if err != nil {
		return c.fallback.Decompress(src, originalSize)
	}
	return out, nil
}
