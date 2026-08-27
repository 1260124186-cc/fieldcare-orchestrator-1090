package store

type Snapshot struct {
	Open     int
	Plans    int
	Receipts int
}

// ReportView is a point-in-time, internally consistent view of the repository,
// captured under a single read lock so that concurrent maintenance on different
// assets never produces contradictory counts.
type ReportView struct {
	Open     int
	Plans    int
	Receipts int
	Elevated int
}

func (r *Repository) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	open := 0
	for _, item := range r.requests {
		if item.IsOpen() {
			open++
		}
	}
	return Snapshot{Open: open, Plans: len(r.plans), Receipts: len(r.receipts)}
}

// ReportView collects every counter needed by the risk summary while holding the
// read lock exactly once, so the reported numbers always describe the same
// maintenance instant.
func (r *Repository) ReportView() ReportView {
	r.mu.RLock()
	defer r.mu.RUnlock()
	open := 0
	for _, item := range r.requests {
		if item.IsOpen() {
			open++
		}
	}
	elevated := 0
	for _, plan := range r.plans {
		if plan.RiskBand() == "elevated" {
			elevated++
		}
	}
	return ReportView{Open: open, Plans: len(r.plans), Receipts: len(r.receipts), Elevated: elevated}
}
