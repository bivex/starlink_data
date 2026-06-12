package queries

import (
	"context"
	"fmt"

	"starlink/server/domain/model"
	"starlink/server/domain/ports"
)

// FetchTransferQuery is the read-side input DTO.
type FetchTransferQuery struct {
	TransferID string
}

// TransferView is the read-side output DTO — no domain entities leak out.
type TransferView struct {
	ID              string
	Kind            string
	SenderID        string
	ReceiverID      string
	Status          string
	OriginalSize    int64
	Filename        string
	MIMEType        string
	CreatedAt       string
	DeliveredAt     string
}

type FetchTransferHandler struct {
	repo ports.TransferRepository
}

func NewFetchTransferHandler(repo ports.TransferRepository) *FetchTransferHandler {
	return &FetchTransferHandler{repo: repo}
}

func (h *FetchTransferHandler) Handle(ctx context.Context, q FetchTransferQuery) (TransferView, error) {
	if q.TransferID == "" {
		return TransferView{}, fmt.Errorf("transfer ID must not be empty")
	}
	t, err := h.repo.FindByID(ctx, model.TransferID(q.TransferID))
	if err != nil {
		return TransferView{}, fmt.Errorf("not found: %w", err)
	}
	return toView(t), nil
}

// FetchPendingQuery retrieves all pending transfers for a receiver.
type FetchPendingQuery struct {
	ReceiverID string
}

type FetchPendingHandler struct {
	repo ports.TransferRepository
}

func NewFetchPendingHandler(repo ports.TransferRepository) *FetchPendingHandler {
	return &FetchPendingHandler{repo: repo}
}

func (h *FetchPendingHandler) Handle(ctx context.Context, q FetchPendingQuery) ([]TransferView, error) {
	if q.ReceiverID == "" {
		return nil, fmt.Errorf("receiver ID must not be empty")
	}
	transfers, err := h.repo.FindPendingByReceiver(ctx, q.ReceiverID)
	if err != nil {
		return nil, err
	}
	views := make([]TransferView, len(transfers))
	for i, t := range transfers {
		views[i] = toView(t)
	}
	return views, nil
}

func toView(t *model.Transfer) TransferView {
	v := TransferView{
		ID:           string(t.ID),
		Kind:         string(t.Payload.Kind),
		SenderID:     t.SenderID,
		ReceiverID:   t.ReceiverID,
		Status:       string(t.Status()),
		OriginalSize: t.Payload.OriginalSize,
		Filename:     t.Payload.Filename,
		MIMEType:     t.Payload.MIMEType,
		CreatedAt:    t.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if t.DeliveredAt != nil {
		v.DeliveredAt = t.DeliveredAt.Format("2006-01-02T15:04:05Z")
	}
	return v
}
