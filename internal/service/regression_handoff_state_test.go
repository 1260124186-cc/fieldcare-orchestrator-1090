package service

import (
	"strings"
	"testing"
)

func TestScheduledPumpHandoffKeepsPlanRequestAndReceipt(t *testing.T) {
	coordinator := NewCoordinator()
	if _, err := coordinator.Register("pump-4", "high"); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := coordinator.Schedule("pump-4", "morning"); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if _, err := coordinator.Complete("pump-4", "checked seal pressure"); err != nil {
		t.Fatalf("completion: %v", err)
	}
	report := coordinator.Report()
	for _, expected := range []string{"open=0", "plans=1", "receipts=1"} {
		if !strings.Contains(report, expected) {
			t.Fatalf("handoff report missing %q: %s", expected, report)
		}
	}
}
