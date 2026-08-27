package service

import "testing"

func TestCoordinatorCompletesScheduledMaintenance(t *testing.T) {
	coordinator := NewCoordinator()
	request, err := coordinator.Register("air-handler-7", "high")
	if err != nil {
		t.Fatalf("register request: %v", err)
	}
	if request.State != "registered" {
		t.Fatalf("state after registration = %s", request.State)
	}
	plan, err := coordinator.Schedule("air-handler-7", "morning")
	if err != nil {
		t.Fatalf("schedule request: %v", err)
	}
	if plan.Technician != "mira" || plan.ProtocolScore == 0 {
		t.Fatalf("unexpected plan: %#v", plan)
	}
	receipt, err := coordinator.Complete("air-handler-7", "replaced intake filter")
	if err != nil {
		t.Fatalf("complete request: %v", err)
	}
	if !receipt.HasEvidence() {
		t.Fatalf("completion receipt has no evidence: %#v", receipt)
	}
	stored, ok := coordinator.Request("air-handler-7")
	if !ok || stored.State != "completed" {
		t.Fatalf("stored lifecycle state = %#v, found=%t", stored, ok)
	}
}

func TestCoordinatorRejectsUnknownAsset(t *testing.T) {
	coordinator := NewCoordinator()
	if _, err := coordinator.Register("unknown-unit", "high"); err == nil {
		t.Fatal("expected unknown asset to be rejected")
	}
}
