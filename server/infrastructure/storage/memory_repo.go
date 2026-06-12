package storage

import (
	"context"
	"fmt"
	"sync"

	"starlink/server/domain/model"
)

// InMemoryTransferRepository implements ports.TransferRepository.
// Replace with a real DB adapter (SQLite, Postgres) without touching domain.
type InMemoryTransferRepository struct {
	mu    sync.RWMutex
	store map[model.TransferID]*model.Transfer
}

func NewInMemoryTransferRepository() *InMemoryTransferRepository {
	return &InMemoryTransferRepository{
		store: make(map[model.TransferID]*model.Transfer),
	}
}

func (r *InMemoryTransferRepository) Save(_ context.Context, t *model.Transfer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	// shallow copy to avoid external mutation of stored aggregate
	cp := *t
	r.store[t.ID] = &cp
	return nil
}

func (r *InMemoryTransferRepository) FindByID(_ context.Context, id model.TransferID) (*model.Transfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.store[id]
	if !ok {
		return nil, fmt.Errorf("transfer %q not found", id)
	}
	cp := *t
	return &cp, nil
}

func (r *InMemoryTransferRepository) FindPendingByReceiver(_ context.Context, receiverID string) ([]*model.Transfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*model.Transfer
	for _, t := range r.store {
		if t.ReceiverID == receiverID && t.Status() == model.StatusPending {
			cp := *t
			result = append(result, &cp)
		}
	}
	return result, nil
}
