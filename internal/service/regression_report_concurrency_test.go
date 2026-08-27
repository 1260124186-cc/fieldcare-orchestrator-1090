package service

import (
	"sync"
	"testing"
)

func TestConcurrentMaintenanceAndRiskReportsStayRaceFree(t *testing.T) {
	coordinator := NewCoordinator()
	assets := []string{"air-handler-7", "pump-4", "generator-2"}
	for _, asset := range assets {
		if _, err := coordinator.Register(asset, "high"); err != nil { t.Fatalf("register %s: %v", asset, err) }
		if _, err := coordinator.Schedule(asset, "morning"); err != nil { t.Fatalf("schedule %s: %v", asset, err) }
	}
	start := make(chan struct{})
	errs := make(chan error, len(assets))
	var workers sync.WaitGroup
	for _, asset := range assets {
		workers.Add(1)
		go func(asset string) {
			defer workers.Done()
			<-start
			if _, err := coordinator.Complete(asset, "verified maintenance"); err != nil { errs <- err }
		}(asset)
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		<-start
		for range assets { _ = coordinator.Report() }
	}()
	close(start)
	workers.Wait()
	close(errs)
	for err := range errs { t.Fatalf("maintenance workflow failed: %v", err) }
}
