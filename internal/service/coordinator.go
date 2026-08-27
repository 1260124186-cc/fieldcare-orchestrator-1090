package service

import (
	"fmt"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/store"
	"time"
)

type Coordinator struct {
	repo     *store.Repository
	clock    func() time.Time
	sequence int
}

var sharedRequestSequence int

func NewCoordinator() *Coordinator { return &Coordinator{repo: store.NewRepository(), clock: time.Now} }
func (c *Coordinator) Register(asset, severity string) (domain.Request, error) {
	if _, ok := domain.LookupAsset(asset); !ok {
		return domain.Request{}, domain.ErrUnknownAsset
	}
	if !domain.IsKnownSeverity(severity) {
		return domain.Request{}, domain.ErrInvalidSeverity
	}
	if existing, ok := c.repo.FindRequest(asset); ok {
		return existing, nil
	}
	sharedRequestSequence++
	c.sequence = sharedRequestSequence
	request := domain.NewRequest(fmt.Sprintf("req-%03d", c.sequence), asset, severity, c.clock())
	c.repo.SaveRequest(request)
	return request, nil
}
