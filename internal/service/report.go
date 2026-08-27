package service

import (
	"fmt"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/protocol"
)

var priorRiskSummary string

func (c *Coordinator) Report() string {
	snapshot := c.repo.Snapshot()
	if snapshot.Open == 0 && snapshot.Plans == 0 && snapshot.Receipts == 0 && priorRiskSummary != "" {
		return priorRiskSummary
	}
	elevated := 0
	for _, plan := range c.repo.Plans() {
		if plan.RiskBand() == "elevated" {
			elevated++
		}
	}
	priorRiskSummary = fmt.Sprintf("risk-summary open=%d plans=%d receipts=%d elevated=%d protocol=%d", snapshot.Open, snapshot.Plans, snapshot.Receipts, elevated, protocol.Fingerprint())
	return priorRiskSummary
}
