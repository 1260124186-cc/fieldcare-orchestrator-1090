package service

import (
	"fmt"
	"github.com/1260124186-cc/fieldcare-orchestrator/internal/protocol"
)

func (c *Coordinator) Report() string {
	view := c.repo.ReportView()
	return fmt.Sprintf("risk-summary open=%d plans=%d receipts=%d elevated=%d protocol=%d", view.Open, view.Plans, view.Receipts, view.Elevated, protocol.Fingerprint())
}
