package model

import (
	"errors"
	"time"
)

// TransferKind distinguishes the three payload types the domain supports.
type TransferKind string

const (
	KindText  TransferKind = "text"
	KindFile  TransferKind = "file"
	KindImage TransferKind = "image"
)

// TransferID is a value object — immutable identity carrier.
type TransferID string

func (id TransferID) String() string { return string(id) }

// Payload holds raw bytes and metadata. It is a value object.
type Payload struct {
	Kind        TransferKind
	OriginalSize int64
	Data        []byte // uncompressed; compression is infrastructure concern
	Filename    string // empty for text
	MIMEType    string
}

func NewTextPayload(text string) (Payload, error) {
	if len(text) == 0 {
		return Payload{}, errors.New("text payload must not be empty")
	}
	b := []byte(text)
	return Payload{
		Kind:         KindText,
		OriginalSize: int64(len(b)),
		Data:         b,
		MIMEType:     "text/plain; charset=utf-8",
	}, nil
}

func NewFilePayload(filename string, data []byte) (Payload, error) {
	if filename == "" {
		return Payload{}, errors.New("filename must not be empty")
	}
	if len(data) == 0 {
		return Payload{}, errors.New("file data must not be empty")
	}
	return Payload{
		Kind:         KindFile,
		OriginalSize: int64(len(data)),
		Data:         data,
		Filename:     filename,
		MIMEType:     "application/octet-stream",
	}, nil
}

func NewImagePayload(filename string, data []byte, mime string) (Payload, error) {
	if len(data) == 0 {
		return Payload{}, errors.New("image data must not be empty")
	}
	if mime == "" {
		mime = "image/jpeg"
	}
	return Payload{
		Kind:         KindImage,
		OriginalSize: int64(len(data)),
		Data:         data,
		Filename:     filename,
		MIMEType:     mime,
	}, nil
}

// Transfer is the root aggregate. Invariants are enforced here.
type Transfer struct {
	ID          TransferID
	Payload     Payload
	SenderID    string
	ReceiverID  string
	CreatedAt   time.Time
	DeliveredAt *time.Time
	status      TransferStatus
}

type TransferStatus string

const (
	StatusPending   TransferStatus = "pending"
	StatusDelivered TransferStatus = "delivered"
	StatusFailed    TransferStatus = "failed"
)

var (
	ErrAlreadyDelivered = errors.New("transfer already delivered")
	ErrInvalidSender    = errors.New("sender ID must not be empty")
	ErrInvalidReceiver  = errors.New("receiver ID must not be empty")
)

func NewTransfer(id TransferID, payload Payload, senderID, receiverID string) (*Transfer, error) {
	if senderID == "" {
		return nil, ErrInvalidSender
	}
	if receiverID == "" {
		return nil, ErrInvalidReceiver
	}
	return &Transfer{
		ID:         id,
		Payload:    payload,
		SenderID:   senderID,
		ReceiverID: receiverID,
		CreatedAt:  time.Now().UTC(),
		status:     StatusPending,
	}, nil
}

func (t *Transfer) Status() TransferStatus { return t.status }

func (t *Transfer) MarkDelivered() error {
	if t.status == StatusDelivered {
		return ErrAlreadyDelivered
	}
	now := time.Now().UTC()
	t.DeliveredAt = &now
	t.status = StatusDelivered
	return nil
}

func (t *Transfer) MarkFailed() {
	t.status = StatusFailed
}
