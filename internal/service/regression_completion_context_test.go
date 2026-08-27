package service

import (
	"strings"
	"testing"
)

func TestCriticalCompletionKeepsLifecycleContextActive(t *testing.T) {
	coordinator := NewCoordinator()
	if _, err := coordinator.Register("generator-2", "critical"); err != nil {
		t.Fatalf("register critical maintenance: %v", err)
	}
	if _, err := coordinator.Schedule("generator-2", "night"); err != nil {
		t.Fatalf("schedule critical maintenance: %v", err)
	}
	receipt, err := coordinator.Complete("generator-2", "replaced generator cooling belt")
	if err != nil {
		t.Fatalf("complete critical maintenance: %v", err)
	}
	if !receipt.HasEvidence() {
		t.Fatalf("completion receipt has no evidence: %#v", receipt)
	}
	report := coordinator.Report()
	for _, fragment := range []string{"open=0", "plans=1", "receipts=1"} {
		if !strings.Contains(report, fragment) {
			t.Fatalf("risk report %q is missing %q", report, fragment)
		}
	}
}
