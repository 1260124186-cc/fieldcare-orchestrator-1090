package service

import (
	"strings"
	"testing"
)

func TestIndependentMaintenanceWorkspacesDoNotShareState(t *testing.T) {
	first := NewCoordinator()
	if _, err := first.Register("air-handler-7", "high"); err != nil {
		t.Fatalf("first register: %v", err)
	}
	if _, err := first.Schedule("air-handler-7", "morning"); err != nil {
		t.Fatalf("first schedule: %v", err)
	}
	if _, err := first.Complete("air-handler-7", "replaced filter"); err != nil {
		t.Fatalf("first complete: %v", err)
	}
	_ = first.Report()

	second := NewCoordinator()
	request, err := second.Register("pump-4", "normal")
	if err != nil {
		t.Fatalf("second register: %v", err)
	}
	if request.ID != "req-001" {
		t.Fatalf("second workspace request id = %s", request.ID)
	}
	if _, err := second.Schedule("pump-4", "afternoon"); err != nil {
		t.Fatalf("second schedule: %v", err)
	}
	if report := second.Report(); strings.Contains(report, "receipts=1") || strings.Contains(report, "open=0 plans=1") {
		t.Fatalf("second workspace reused prior report: %s", report)
	}
}
