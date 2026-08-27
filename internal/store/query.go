package store

import "github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"

func (r *Repository) OpenRequests() []domain.Request {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Request, 0, len(r.requests))
	for _, item := range r.requests {
		if item.IsOpen() {
			result = append(result, item)
		}
	}
	return result
}
func (r *Repository) Plans() []domain.WorkPlan {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.WorkPlan, 0, len(r.plans))
	for _, item := range r.plans {
		result = append(result, item)
	}
	return result
}
func (r *Repository) Receipts() []domain.CompletionReceipt {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.CompletionReceipt, 0, len(r.receipts))
	for _, item := range r.receipts {
		result = append(result, item)
	}
	return result
}
