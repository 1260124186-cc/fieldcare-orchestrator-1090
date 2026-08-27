package service

import (
	"strings"
	"testing"
)

func TestCriticalNightScheduleKeepsAllContextBoundaries(t *testing.T) {
	c := NewCoordinator()
	if _, err := c.Register("generator-2", "critical"); err != nil { t.Fatal(err) }
	if _, err := c.Schedule("generator-2", "night"); err != nil { t.Fatalf("schedule critical maintenance: %v", err) }
	if _, err := c.Complete("generator-2", "replaced cooling belt"); err != nil { t.Fatalf("complete critical maintenance: %v", err) }
	report := c.Report()
	for _, fragment := range []string{"open=0", "plans=1", "receipts=1", "elevated=1"} {
		if !strings.Contains(report, fragment) { t.Fatalf("risk report %q missing %q", report, fragment) }
	}
}
