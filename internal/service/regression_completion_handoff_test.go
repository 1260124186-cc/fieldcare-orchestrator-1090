package service

import (
	"strings"
	"testing"
)

func TestGeneratorCompletionLeavesDurableClosedRiskView(t *testing.T) {
	coordinator := NewCoordinator()
	if _, err := coordinator.Register("generator-2", "high"); err != nil { t.Fatalf("register: %v", err) }
	if _, err := coordinator.Schedule("generator-2", "night"); err != nil { t.Fatalf("schedule: %v", err) }
	if _, err := coordinator.Complete("generator-2", "verified transfer switch"); err != nil { t.Fatalf("complete: %v", err) }
	report := coordinator.Report()
	for _, expected := range []string{"open=0", "plans=1", "receipts=1"} {
		if !strings.Contains(report, expected) { t.Fatalf("completion handoff missing %q: %s", expected, report) }
	}
}
