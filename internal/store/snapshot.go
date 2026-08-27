package store

import (
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
)

type Snapshot struct {
	Open      int
	Plans     int
	Receipts  int
	Requests  []domain.Request
	WorkPlans []domain.WorkPlan
}

func (r *Repository) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	open := 0
	for _, item := range r.requests {
		if item.IsOpen() {
			open++
		}
	}
	requests := make([]domain.Request, 0, len(r.requests))
	for _, item := range r.requests {
		if item.IsOpen() {
			requests = append(requests, item)
		}
	}
	plans := make([]domain.WorkPlan, 0, len(r.plans))
	for _, item := range r.plans {
		plans = append(plans, item)
	}
	return Snapshot{
		Open:      open,
		Plans:     len(r.plans),
		Receipts:  len(r.receipts),
		Requests:  requests,
		WorkPlans: plans,
	}
}
