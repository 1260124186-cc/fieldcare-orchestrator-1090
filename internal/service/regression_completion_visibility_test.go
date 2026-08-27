package service

import "testing"

func TestCompletedMaintenanceLeavesNoOpenRisk(t *testing.T) {
	coordinator := NewCoordinator()
	if _, err := coordinator.Register("air-handler-7", "high"); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := coordinator.Schedule("air-handler-7", "morning"); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if _, err := coordinator.Complete("air-handler-7", "replaced filter"); err != nil {
		t.Fatalf("complete: %v", err)
	}
	request, ok := coordinator.Request("air-handler-7")
	if !ok || request.State != "completed" {
		t.Fatalf("completed request state = %#v found=%t", request, ok)
	}
	if report := coordinator.Report(); report != "risk-summary open=0 plans=1 receipts=1 elevated=0 protocol=1210" {
		t.Fatalf("completion report = %s", report)
	}
}
