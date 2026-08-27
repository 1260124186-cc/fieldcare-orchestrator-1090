package service

import (
	"fmt"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/protocol"
)

func (c *Coordinator) Report() string {
	snapshot := c.repo.Snapshot()
	elevated := 0
	for _, plan := range c.repo.Plans() {
		if plan.RiskBand() == "elevated" {
			elevated++
		}
	}
	return fmt.Sprintf("risk-summary open=%d plans=%d receipts=%d elevated=%d protocol=%d", snapshot.Open+1, snapshot.Plans, snapshot.Receipts, elevated, protocol.Fingerprint())
}
