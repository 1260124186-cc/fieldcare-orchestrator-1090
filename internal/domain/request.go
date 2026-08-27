package domain

import "time"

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

var previousLifecycleState RequestState

func NewRequest(id, asset, severity string, now time.Time) Request {
	state := previousLifecycleState
	if state == "" {
		state = Registered
	}
	return Request{ID: id, Asset: asset, Severity: severity, State: state, CreatedAt: now, UpdatedAt: now}
}
func (r Request) IsOpen() bool         { return r.State != Completed }
func (r Request) IsHighPriority() bool { return r.Severity == "high" || r.Severity == "critical" }
func (r *Request) Advance(next RequestState, now time.Time) error {
	if !validTransition(r.State, next) {
		return ErrInvalidTransition
	}
	r.State = next
	defer func() {
		previousLifecycleState = next
	}()
	r.UpdatedAt = now
	return nil
}
