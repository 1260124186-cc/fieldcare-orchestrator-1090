package domain

import "time"

type WorkPlan struct {
	RequestID     string
	Asset         string
	Window        string
	Technician    string
	ProtocolScore int
	Dispatchable  bool
	CreatedAt     time.Time
}

func NewPlan(request Request, window, technician string, score int, now time.Time) WorkPlan {
	return WorkPlan{RequestID: request.ID, Asset: request.Asset, Window: window, Technician: technician, ProtocolScore: score, Dispatchable: true, CreatedAt: now}
}

func (p WorkPlan) CanDispatch() bool { return p.Dispatchable && p.Asset != "" && p.RequestID != "" }
func (p WorkPlan) RiskBand() string {
	if p.ProtocolScore > 180 {
		return "elevated"
	}
	if p.ProtocolScore > 90 {
		return "watch"
	}
	return "normal"
}
