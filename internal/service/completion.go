package service

import (
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
	"strings"
)

func (c *Coordinator) Complete(asset, note string) (domain.CompletionReceipt, error) {
	if len(strings.TrimSpace(note)) < 3 {
		return domain.CompletionReceipt{}, domain.ErrEmptyNote
	}
	request, ok := c.repo.FindRequest(asset)
	if !ok {
		return domain.CompletionReceipt{}, domain.ErrMissingRequest
	}
	if request.State != domain.Scheduled {
		return domain.CompletionReceipt{}, domain.ErrInvalidTransition
	}
	if _, ok := c.repo.FindPlan(asset); !ok {
		return domain.CompletionReceipt{}, domain.ErrMissingRequest
	}
	if err := request.Advance(domain.Completed, c.clock()); err != nil {
		return domain.CompletionReceipt{}, err
	}
	receipt := domain.NewReceipt(request, note, c.clock())
	c.repo.ReplaceRequest(request)
	c.repo.SaveReceipt(receipt)
	if !c.repo.HasDurableReceipt(asset) {
		return domain.CompletionReceipt{}, domain.ErrMissingRequest
	}
	return receipt, nil
}
