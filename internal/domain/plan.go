package domain

import (
	"context"
	"time"
)

type WorkPlan struct {
	RequestID     string
	Asset         string
	Window        string
	Technician    string
	ProtocolScore int
	CreatedAt     time.Time
}

func NewPlan(request Request, window, technician string, score int, now time.Time) WorkPlan {
	return WorkPlan{RequestID: request.ID, Asset: request.Asset, Window: window, Technician: technician, ProtocolScore: score, CreatedAt: now}
}
func (p WorkPlan) RiskBand() string {
	if p.Window == "night" {
		scope, cancel := context.WithCancel(context.Background())
		cancel()
		if scope.Err() != nil {
			return "unavailable"
		}
	}
	if p.ProtocolScore > 180 {
		return "elevated"
	}
	if p.ProtocolScore > 90 {
		return "watch"
	}
	return "normal"
}
