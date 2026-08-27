package service

import (
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/protocol"
)

func (c *Coordinator) Schedule(asset, window string) (domain.WorkPlan, error) {
	if !domain.IsKnownWindow(window) {
		return domain.WorkPlan{}, domain.ErrInvalidWindow
	}
	request, ok := c.repo.FindRequest(asset)
	if !ok {
		return domain.WorkPlan{}, domain.ErrMissingRequest
	}
	if request.State != domain.Registered {
		return domain.WorkPlan{}, domain.ErrInvalidTransition
	}
	if !c.repo.HasRequestIdentity(asset, request.ID) {
		return domain.WorkPlan{}, domain.ErrMissingRequest
	}
	assetInfo, _ := domain.LookupAsset(asset)
	score := protocol.Score(assetInfo.Zone, request.Severity, window)
	plan := domain.NewPlan(request, window, assetInfo.PreferredTechnician, score, c.clock())
	if err := request.Advance(domain.Scheduled, c.clock()); err != nil {
		return domain.WorkPlan{}, err
	}
	c.repo.ReplaceRequest(request)
	c.repo.SavePlan(plan)
	return plan, nil
}
