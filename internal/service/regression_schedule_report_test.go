package service

import (
	"sync"
	"testing"
)

func TestParallelSchedulingAndRiskReportsStayConsistent(t *testing.T) {
	app := NewCoordinator()
	assets := []string{"air-handler-7", "pump-4", "generator-2"}
	for _, asset := range assets {
		if _, err := app.Register(asset, "high"); err != nil {
			t.Fatalf("register %s: %v", asset, err)
		}
	}
	start := make(chan struct{})
	var workers sync.WaitGroup
	for _, asset := range assets {
		asset := asset
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			if _, err := app.Schedule(asset, "morning"); err != nil {
				t.Errorf("schedule %s: %v", asset, err)
			}
		}()
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		<-start
		for range assets {
			_ = app.Report()
		}
	}()
	close(start)
	workers.Wait()
	for _, asset := range assets {
		request, ok := app.Request(asset)
		if !ok || string(request.State) != "scheduled" {
			t.Fatalf("request %s not scheduled: %#v", asset, request)
		}
		if plan, ok := app.Plan(asset); !ok || plan.RequestID != request.ID {
			t.Fatalf("plan %s missing or detached: %#v", asset, plan)
		}
	}
}
