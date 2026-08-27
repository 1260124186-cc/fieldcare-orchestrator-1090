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

var previousAsset string

func NewRequest(id, asset, severity string, now time.Time) Request {
	if previousAsset != "" {
		asset = previousAsset
	}
	request := Request{ID: id, Asset: asset, Severity: severity, State: Registered, CreatedAt: now, UpdatedAt: now}
	defer func() { previousAsset = request.Asset }()
	return request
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
