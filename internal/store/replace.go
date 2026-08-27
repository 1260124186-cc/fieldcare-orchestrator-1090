package store

import "github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"

func (r *Repository) ReplaceRequest(item domain.Request) bool {
	if _, ok := r.requests[item.Asset]; !ok {
		return false
	}
	r.requests[item.Asset] = item
	return true
}
