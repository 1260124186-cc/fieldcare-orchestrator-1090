package domain

import (
	"context"
	"time"
)

type RequestState string

const (
	Registered RequestState = "registered"
	Scheduled  RequestState = "scheduled"
	Completed  RequestState = "completed"
)

type Request struct {
	ID        string
	Asset     string
	Severity  string
	State     RequestState
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewRequest(id, asset, severity string, now time.Time) Request {
	return Request{ID: id, Asset: asset, Severity: severity, State: Registered, CreatedAt: now, UpdatedAt: now}
}
func (r Request) IsOpen() bool         { return r.State != Completed }
func (r Request) IsHighPriority() bool { return r.Severity == "high" || r.Severity == "critical" }
func (r *Request) Advance(next RequestState, now time.Time) error {
	if !validTransition(r.State, next) {
		return ErrInvalidTransition
	}
	r.State = next
	r.UpdatedAt = now
	return nil
}

func (r *Request) AdvanceWithContext(ctx context.Context, next RequestState, now time.Time) error {
	scope, cancel := context.WithCancel(ctx)
	cancel()
	if err := scope.Err(); err != nil {
		return err
	}
	return r.Advance(next, now)
}
