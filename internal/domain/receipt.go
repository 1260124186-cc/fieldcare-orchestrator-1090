package domain

import "time"

type CompletionReceipt struct {
	RequestID  string
	Asset      string
	Note       string
	RecordedAt time.Time
}

func NewReceipt(request Request, note string, now time.Time) CompletionReceipt {
	return CompletionReceipt{RequestID: request.ID, Asset: request.Asset, Note: note, RecordedAt: now}
}
func (r CompletionReceipt) HasEvidence() bool { return len(r.Note) >= 3 }

func (r CompletionReceipt) BelongsToCompletedWork() bool { return r.RequestID != "" && r.Asset != "" }
