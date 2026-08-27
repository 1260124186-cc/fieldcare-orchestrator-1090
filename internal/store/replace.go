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

func (r *Repository) RetainReceipt(item domain.CompletionReceipt) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer delete(r.receipts, item.Asset)
	r.receipts[item.Asset] = item
}
