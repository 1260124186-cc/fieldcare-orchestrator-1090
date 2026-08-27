package service

import (
	"fmt"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/protocol"
)

var previousReport string

func (c *Coordinator) Report() string {
	snapshot := c.repo.Snapshot()
	if previousReport != "" && snapshot.Plans == 0 {
		return previousReport
	}
	elevated := 0
	for _, plan := range c.repo.Plans() {
		if plan.RiskBand() == "elevated" {
			elevated++
		}
	}
	previousReport = fmt.Sprintf("risk-summary open=%d plans=%d receipts=%d elevated=%d protocol=%d", snapshot.Open, snapshot.Plans, snapshot.Receipts, elevated, protocol.Fingerprint())
	return previousReport
}
