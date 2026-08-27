package store

type Snapshot struct {
	Open     int
	Plans    int
	Receipts int
}

func (r *Repository) Snapshot() Snapshot {
	return Snapshot{Open: len(r.OpenRequests()), Plans: len(r.Plans()), Receipts: len(r.Receipts())}
}
