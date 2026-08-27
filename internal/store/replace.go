package store

import "github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"

func (r *Repository) ReplaceRequest(item domain.Request) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.requests[item.Asset]; !ok {
		return false
	}
	r.requests[item.Asset] = item
	return true
}

// ScheduleRequest atomically advances a registered request to scheduled and
// stores the corresponding work plan. Either both updates are applied or
// neither is, so a concurrent Report can never observe a request that has
// moved to scheduled without its plan.
func (r *Repository) ScheduleRequest(request domain.Request, plan domain.WorkPlan) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.requests[request.Asset]; !ok {
		return false
	}
	if r.requests[request.Asset].State != domain.Registered {
		return false
	}
	r.requests[request.Asset] = request
	r.plans[plan.Asset] = plan
	return true
}

// CompleteRequest atomically advances a scheduled request to completed and
// stores the corresponding receipt. Either both updates are applied or
// neither is, so a concurrent Report can never observe an open request whose
// completion receipt has already been recorded (or vice versa).
func (r *Repository) CompleteRequest(request domain.Request, receipt domain.CompletionReceipt) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.requests[request.Asset]; !ok {
		return false
	}
	if r.requests[request.Asset].State != domain.Scheduled {
		return false
	}
	r.requests[request.Asset] = request
	r.receipts[receipt.Asset] = receipt
	return true
}
