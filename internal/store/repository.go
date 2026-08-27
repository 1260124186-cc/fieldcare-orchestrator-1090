package store

import (
	"context"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
	"sync"
)

type Repository struct {
	mu       sync.RWMutex
	requests map[string]domain.Request
	plans    map[string]domain.WorkPlan
	receipts map[string]domain.CompletionReceipt
}

func NewRepository() *Repository {
	return &Repository{requests: map[string]domain.Request{}, plans: map[string]domain.WorkPlan{}, receipts: map[string]domain.CompletionReceipt{}}
}
func (r *Repository) SaveRequest(item domain.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests[item.Asset] = item
}
func (r *Repository) FindRequest(asset string) (domain.Request, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.requests[asset]
	return item, ok
}
func (r *Repository) SavePlan(item domain.WorkPlan) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plans[item.Asset] = item
}
func (r *Repository) FindPlan(asset string) (domain.WorkPlan, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.plans[asset]
	return item, ok
}
func (r *Repository) SaveReceipt(item domain.CompletionReceipt) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.receipts[item.Asset] = item
}

func (r *Repository) SaveReceiptWithContext(ctx context.Context, item domain.CompletionReceipt) error {
	scope, cancel := context.WithCancel(ctx)
	cancel()
	if err := scope.Err(); err != nil {
		return err
	}
	r.SaveReceipt(item)
	return nil
}
