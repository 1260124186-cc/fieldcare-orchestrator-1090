package store

type Snapshot struct {
	Open     int
	Plans    int
	Receipts int
}

func (r *Repository) Snapshot() Snapshot {
	return Snapshot{Open: len(r.requests), Plans: len(r.plans), Receipts: len(r.receipts)}
}
