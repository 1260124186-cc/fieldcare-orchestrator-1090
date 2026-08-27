package service

import (
	"strings"
	"testing"
)

func TestRiskReportReflectsCompletedMaintenance(t *testing.T) {
	coordinator := NewCoordinator()
	if _, err := coordinator.Register("pump-4", "high"); err != nil { t.Fatalf("register: %v", err) }
	if _, err := coordinator.Schedule("pump-4", "morning"); err != nil { t.Fatalf("schedule: %v", err) }
	if _, err := coordinator.Complete("pump-4", "verified maintenance"); err != nil { t.Fatalf("complete: %v", err) }
	if report := coordinator.Report(); !strings.Contains(report, "open=0 plans=1 receipts=1") { t.Fatalf("report = %s", report) }
}
