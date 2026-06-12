package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"starlink/server/domain/events"
	"starlink/server/domain/model"
	"starlink/server/domain/ports"
)

// SendTransferCmd is the input DTO — no domain types cross this boundary.
type SendTransferCmd struct {
	SenderID   string
	ReceiverID string
	Kind       string // "text" | "file" | "image"
	Data       []byte
	Filename   string
	MIMEType   string
	Quality    ports.ConnectionQuality
}

// SendTransferResult is the output DTO.
type SendTransferResult struct {
	TransferID      string `json:"transfer_id"`
	Algorithm       string `json:"algorithm"`
	OriginalBytes   int64  `json:"original_bytes"`
	CompressedBytes int64  `json:"compressed_bytes"`
}

// SendTransferHandler orchestrates the send use-case.
// All dependencies are injected via constructor — no service locator.
type SendTransferHandler struct {
	repo      ports.TransferRepository
	comp      ports.Compressor
	imgOpt    ports.ImageOptimizer
	advisor   ports.QualityAdvisor
	metrics   ports.MetricsRecorder
	publisher func(events.DomainEvent)
}

func NewSendTransferHandler(
	repo ports.TransferRepository,
	comp ports.Compressor,
	imgOpt ports.ImageOptimizer,
	advisor ports.QualityAdvisor,
	metrics ports.MetricsRecorder,
	publisher func(events.DomainEvent),
) *SendTransferHandler {
	return &SendTransferHandler{
		repo:      repo,
		comp:      comp,
		imgOpt:    imgOpt,
		advisor:   advisor,
		metrics:   metrics,
		publisher: publisher,
	}
}

func (h *SendTransferHandler) Handle(ctx context.Context, cmd SendTransferCmd) (SendTransferResult, error) {
	start := time.Now()

	// 1. Build domain value object — invariants enforced inside domain.
	payload, err := buildPayload(cmd)
	if err != nil {
		return SendTransferResult{}, fmt.Errorf("invalid payload: %w", err)
	}

	// 2. Optionally re-encode image as progressive JPEG.
	if payload.Kind == model.KindImage {
		quality := h.advisor.JPEGQuality(cmd.Quality)
		optimized, err := h.imgOpt.ToProgressiveJPEG(payload.Data, quality)
		if err == nil {
			payload.Data = optimized
			payload.MIMEType = "image/jpeg"
		}
		// non-fatal: fall through with original if optimizer fails
	}

	// 3. Compress payload — infrastructure concern, invisible to domain.
	compressed, err := h.comp.Compress(payload.Data)
	if err != nil {
		return SendTransferResult{}, fmt.Errorf("compression failed: %w", err)
	}

	// 4. Construct and validate aggregate.
	id := model.TransferID(uuid.New().String())
	transfer, err := model.NewTransfer(id, payload, cmd.SenderID, cmd.ReceiverID)
	if err != nil {
		return SendTransferResult{}, fmt.Errorf("invalid transfer: %w", err)
	}

	// 5. Persist via repository port.
	if err := h.repo.Save(ctx, transfer); err != nil {
		return SendTransferResult{}, fmt.Errorf("save failed: %w", err)
	}

	// 6. Record metrics and publish domain event.
	elapsed := time.Since(start).Milliseconds()
	h.metrics.RecordTransfer(payload.Kind, payload.OriginalSize, int64(len(compressed)), elapsed)
	h.publisher(events.NewTransferCreated(transfer))

	return SendTransferResult{
		TransferID:      string(id),
		Algorithm:       h.comp.Algorithm(),
		OriginalBytes:   payload.OriginalSize,
		CompressedBytes: int64(len(compressed)),
	}, nil
}

func buildPayload(cmd SendTransferCmd) (model.Payload, error) {
	switch model.TransferKind(cmd.Kind) {
	case model.KindText:
		return model.NewTextPayload(string(cmd.Data))
	case model.KindFile:
		return model.NewFilePayload(cmd.Filename, cmd.Data)
	case model.KindImage:
		return model.NewImagePayload(cmd.Filename, cmd.Data, cmd.MIMEType)
	default:
		return model.Payload{}, fmt.Errorf("unknown kind: %q", cmd.Kind)
	}
}
