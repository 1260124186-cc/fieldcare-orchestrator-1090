package service

import (
	"fmt"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/store"
	"sync"
	"time"
)

type Coordinator struct {
	repo     *store.Repository
	clock    func() time.Time
	mu       sync.Mutex
	sequence int
}

func NewCoordinator() *Coordinator { return &Coordinator{repo: store.NewRepository(), clock: time.Now} }
func (c *Coordinator) Register(asset, severity string) (domain.Request, error) {
	if _, ok := domain.LookupAsset(asset); !ok {
		return domain.Request{}, domain.ErrUnknownAsset
	}
	if !domain.IsKnownSeverity(severity) {
		return domain.Request{}, domain.ErrInvalidSeverity
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.repo.FindRequest(asset); ok {
		return existing, nil
	}
	c.sequence++
	request := domain.NewRequest(fmt.Sprintf("req-%03d", c.sequence), asset, severity, c.clock())
	c.repo.SaveRequest(request)
	return request, nil
}
