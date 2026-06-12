package events

import (
	"time"

	"starlink/server/domain/model"
)

// DomainEvent is the base interface for all domain events.
type DomainEvent interface {
	OccurredAt() time.Time
	EventName() string
}

// TransferCreated fires when a new transfer aggregate is persisted.
type TransferCreated struct {
	TransferID model.TransferID
	Kind       model.TransferKind
	SenderID   string
	ReceiverID string
	occurredAt time.Time
}

func NewTransferCreated(t *model.Transfer) TransferCreated {
	return TransferCreated{
		TransferID: t.ID,
		Kind:       t.Payload.Kind,
		SenderID:   t.SenderID,
		ReceiverID: t.ReceiverID,
		occurredAt: time.Now().UTC(),
	}
}

func (e TransferCreated) OccurredAt() time.Time { return e.occurredAt }
func (e TransferCreated) EventName() string      { return "transfer.created" }

// TransferDelivered fires when the receiver has acknowledged receipt.
type TransferDelivered struct {
	TransferID model.TransferID
	occurredAt time.Time
}

func NewTransferDelivered(id model.TransferID) TransferDelivered {
	return TransferDelivered{TransferID: id, occurredAt: time.Now().UTC()}
}

func (e TransferDelivered) OccurredAt() time.Time { return e.occurredAt }
func (e TransferDelivered) EventName() string      { return "transfer.delivered" }

// TransferFailed fires when delivery exhausts all retries.
type TransferFailed struct {
	TransferID model.TransferID
	Reason     string
	occurredAt time.Time
}

func NewTransferFailed(id model.TransferID, reason string) TransferFailed {
	return TransferFailed{TransferID: id, Reason: reason, occurredAt: time.Now().UTC()}
}

func (e TransferFailed) OccurredAt() time.Time { return e.occurredAt }
func (e TransferFailed) EventName() string      { return "transfer.failed" }
