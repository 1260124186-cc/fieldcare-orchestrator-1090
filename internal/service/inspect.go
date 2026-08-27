package service

import "github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"

func (c *Coordinator) Request(asset string) (domain.Request, bool) { return c.repo.FindRequest(asset) }
func (c *Coordinator) Plan(asset string) (domain.WorkPlan, bool)   { return c.repo.FindPlan(asset) }
