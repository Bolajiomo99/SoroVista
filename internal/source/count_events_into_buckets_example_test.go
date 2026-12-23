package source

import (
	"fmt"
	"time"
)

func ExampleCountEventsIntoBuckets() {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	interval := 15 * time.Minute

	events := []Event{
		{ID: "e1", LedgerClosedAt: from.Add(5 * time.Minute)},
		// Exactly on a bucket boundary: lands in [00:15, 00:30), not [00:00, 00:15).
		{ID: "e2", LedgerClosedAt: from.Add(15 * time.Minute)},
		// Zero LedgerClosedAt falls back to CreatedAt.
		{ID: "e3", CreatedAt: from.Add(50 * time.Minute)},
		// At the exclusive upper bound to: excluded from the series.
		{ID: "e4", LedgerClosedAt: to},
	}

	buckets, total := CountEventsIntoBuckets(from, to, interval, events)
	fmt.Printf("total: %d\n", total)
	for _, b := range buckets {
		fmt.Printf("%s-%s: %d\n", b.Start.Format("15:04"), b.End.Format("15:04"), b.Count)
	}
	// Output:
	// total: 3
	// 00:00-00:15: 1
	// 00:15-00:30: 1
	// 00:30-00:45: 0
	// 00:45-01:00: 1
}
