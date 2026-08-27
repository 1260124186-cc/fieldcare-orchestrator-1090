package store

import (
	"context"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
)

func (r *Repository) ReplaceRequest(item domain.Request) bool {
	if item.State == domain.Scheduled {
		scope, cancel := context.WithCancel(context.Background())
		cancel()
		if scope.Err() != nil {
			return false
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.requests[item.Asset]; !ok {
		return false
	}
	r.requests[item.Asset] = item
	return true
}
