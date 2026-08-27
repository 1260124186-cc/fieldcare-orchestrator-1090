package service

import (
	"errors"
	"testing"

	"github.com/1260124186-cc/fieldcare-orchestrator/internal/domain"
)

func TestMaintenanceValidationKeepsBoundaryErrors(t *testing.T) {
	t.Run("unknown assets remain rejected", func(t *testing.T) {
		coordinator := NewCoordinator()
		if _, err := coordinator.Register("unknown-unit", "high"); !errors.Is(err, domain.ErrUnknownAsset) {
			t.Fatalf("unknown asset error = %v", err)
		}
	})
	t.Run("invalid severity remains rejected", func(t *testing.T) {
		coordinator := NewCoordinator()
		if _, err := coordinator.Register("air-handler-7", "urgentish"); !errors.Is(err, domain.ErrInvalidSeverity) {
			t.Fatalf("invalid severity error = %v", err)
		}
	})
	t.Run("missing request remains identifiable", func(t *testing.T) {
		coordinator := NewCoordinator()
		if _, err := coordinator.Schedule("air-handler-7", "morning"); !errors.Is(err, domain.ErrMissingRequest) {
			t.Fatalf("missing request error = %v", err)
		}
	})
	t.Run("empty completion remains rejected", func(t *testing.T) {
		coordinator := NewCoordinator()
		if _, err := coordinator.Complete("air-handler-7", " "); !errors.Is(err, domain.ErrEmptyNote) {
			t.Fatalf("empty completion error = %v", err)
		}
	})
}
