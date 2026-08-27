package store

import "github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"

func (r *Repository) HasRequestIdentity(asset, id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	request, ok := r.requests[asset]
	return ok && request.ID == id
}

func (r *Repository) ReplaceRequest(item domain.Request) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.requests[item.Asset]; !ok {
		return false
	}
	r.requests[item.Asset] = item
	return true
}
