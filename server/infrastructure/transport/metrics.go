package transport

import (
	"log/slog"

	"starlink/server/domain/model"
	"starlink/server/domain/ports"
)

// SlogMetricsRecorder implements ports.MetricsRecorder using structured logging.
// Replace with Prometheus/OTEL adapter without touching domain or application.
type SlogMetricsRecorder struct {
	log *slog.Logger
}

func NewSlogMetricsRecorder(log *slog.Logger) *SlogMetricsRecorder {
	return &SlogMetricsRecorder{log: log}
}

func (m *SlogMetricsRecorder) RecordTransfer(
	kind model.TransferKind,
	originalBytes, compressedBytes, durationMS int64,
) {
	ratio := float64(0)
	if originalBytes > 0 {
		ratio = float64(compressedBytes) / float64(originalBytes)
	}
	m.log.Info("transfer.recorded",
		slog.String("kind", string(kind)),
		slog.Int64("original_bytes", originalBytes),
		slog.Int64("compressed_bytes", compressedBytes),
		slog.Float64("compression_ratio", ratio),
		slog.Int64("duration_ms", durationMS),
	)
}

func (m *SlogMetricsRecorder) RecordError(op string, err error) {
	m.log.Error("transfer.error",
		slog.String("op", op),
		slog.String("error", err.Error()),
	)
}

// NoopMetricsRecorder is a null object — useful in tests.
type NoopMetricsRecorder struct{}

func (NoopMetricsRecorder) RecordTransfer(_ model.TransferKind, _, _, _ int64) {}
func (NoopMetricsRecorder) RecordError(_ string, _ error)                      {}

var _ ports.MetricsRecorder = NoopMetricsRecorder{}
