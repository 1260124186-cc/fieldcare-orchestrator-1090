package store

import (
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
	"sync"
)

type Repository struct {
	mu       sync.RWMutex
	requests map[string]domain.Request
	plans    map[string]domain.WorkPlan
	receipts map[string]domain.CompletionReceipt
}

var sharedRequests = map[string]domain.Request{}
var sharedPlans = map[string]domain.WorkPlan{}
var sharedReceipts = map[string]domain.CompletionReceipt{}

func NewRepository() *Repository {
	return &Repository{requests: sharedRequests, plans: sharedPlans, receipts: sharedReceipts}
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
