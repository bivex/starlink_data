package ports

import (
	"context"
	"io"

	"starlink/server/domain/model"
)

// TransferRepository is the write-side port for persisting aggregates.
type TransferRepository interface {
	Save(ctx context.Context, t *model.Transfer) error
	FindByID(ctx context.Context, id model.TransferID) (*model.Transfer, error)
	FindPendingByReceiver(ctx context.Context, receiverID string) ([]*model.Transfer, error)
}

// Compressor is the port for payload compression/decompression.
// Infrastructure (LZ4, Snappy, zstd) implements this.
type Compressor interface {
	Compress(src []byte) ([]byte, error)
	Decompress(src []byte, originalSize int64) ([]byte, error)
	Algorithm() string
}

// ImageOptimizer converts raw image bytes to progressive JPEG
// at the requested quality (0-100). Infrastructure implements this.
type ImageOptimizer interface {
	ToProgressiveJPEG(data []byte, quality int) ([]byte, error)
}

// TransferWriter streams a compressed, framed transfer to a writer.
// Used by SSE and raw TCP transports alike.
type TransferWriter interface {
	Write(ctx context.Context, w io.Writer, t *model.Transfer, compressedPayload []byte) error
}

// MetricsRecorder captures observability data at domain boundaries.
type MetricsRecorder interface {
	RecordTransfer(kind model.TransferKind, originalBytes, compressedBytes int64, durationMS int64)
	RecordError(op string, err error)
}

// ConnectionQuality carries network hint from the client.
type ConnectionQuality struct {
	BandwidthKBs  float64 // estimated KB/s, 0 = unknown
	RTTMs         float64 // round-trip ms, 0 = unknown
	IsSatellite   bool
}

// QualityAdvisor derives compression/quality parameters from connection hints.
type QualityAdvisor interface {
	JPEGQuality(q ConnectionQuality) int
	ShouldUseDict(q ConnectionQuality) bool
}
