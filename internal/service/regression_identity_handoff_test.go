package service

import (
	"strings"
	"testing"
)

func TestNewNorthFanWorkspaceKeepsItsOwnRequestIdentity(t *testing.T) {
	first := NewCoordinator()
	if _, err := first.Register("pump-4", "normal"); err != nil { t.Fatalf("first register: %v", err) }
	second := NewCoordinator()
	request, err := second.Register("air-handler-7", "high")
	if err != nil { t.Fatalf("second register: %v", err) }
	if request.Asset != "air-handler-7" || request.ID != "req-001" { t.Fatalf("new workspace identity contaminated: %#v", request) }
	if _, err := second.Schedule("air-handler-7", "morning"); err != nil { t.Fatalf("schedule: %v", err) }
	if report := second.Report(); !strings.Contains(report, "plans=1") { t.Fatalf("new workspace report contaminated: %s", report) }
}
