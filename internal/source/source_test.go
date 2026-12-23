package source

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ExampleTypeCount() {
	counts := []TypeCount{
		{Type: "contract", Count: 12},
		{Type: "system", Count: 3},
	}
	for _, count := range counts {
		fmt.Printf("%s: %d\n", count.Type, count.Count)
	}
	// Output:
	// contract: 12
	// system: 3
}

func ExampleContractQuery() {
	query := ContractQuery{
		Search: "token",
		Limit:  10,
	}
	fmt.Printf("Find up to %d contracts matching %q.\n", query.Limit, query.Search)
	// Output:
	// Find up to 10 contracts matching "token".
}

func ExampleEventQuery() {
	query := EventQuery{
		ContractID: "token-contract",
		Type:       "contract",
		FromLedger: 100,
		ToLedger:   200,
		Limit:      25,
	}
	fmt.Printf("Find up to %d %s events for %s from ledger %d through %d.\n",
		query.Limit, query.Type, query.ContractID, query.FromLedger, query.ToLedger)
	// Output:
	// Find up to 25 contract events for token-contract from ledger 100 through 200.
}

func ExampleContract() {
	contract := Contract{
		ID:          "token-contract",
		EventCount:  42,
		FirstLedger: 100,
		LastLedger:  200,
	}
	fmt.Printf("%s emitted %d events between ledgers %d and %d.\n",
		contract.ID, contract.EventCount, contract.FirstLedger, contract.LastLedger)
	// Output:
	// token-contract emitted 42 events between ledgers 100 and 200.
}

func TestNormalizeLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		// Zero and negative limits must return DefaultLimit rather than
		// zero: a zero limit reaching SQL is an unbounded query.
		{"zero returns the default, not zero", 0, DefaultLimit},
		{"negative returns the default", -7, DefaultLimit},
		// The boundaries belong in the table: the smallest and largest
		// values NormalizeLimit accepts pass through unchanged.
		{"one passes through", 1, 1},
		{"mid-range passes through", 42, 42},
		{"MaxLimit passes through", MaxLimit, MaxLimit},
		// Anything above MaxLimit clamps down.
		{"MaxLimit+1 clamps to MaxLimit", MaxLimit + 1, MaxLimit},
		{"a very large value clamps to MaxLimit", 1 << 30, MaxLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NormalizeLimit(tt.limit))
		})
	}
}

type exampleEventSource struct {
	events []Event
}

func (s exampleEventSource) ListContracts(context.Context, ContractQuery) (ContractPage, error) {
	return ContractPage{}, nil
}

func (s exampleEventSource) ListEvents(context.Context, EventQuery) (EventPage, error) {
	return EventPage{Events: s.events}, nil
}

func (s exampleEventSource) GetEvent(context.Context, string) (Event, error) {
	return Event{}, ErrNotFound
}

func (s exampleEventSource) ContractStats(context.Context, string) (ContractStats, error) {
	return ContractStats{}, nil
}

func (s exampleEventSource) EventBuckets(context.Context, BucketQuery) (BucketSeries, error) {
	return BucketSeries{}, nil
}

func (s exampleEventSource) Stats(context.Context) (Stats, error) {
	return Stats{}, nil
}

func (s exampleEventSource) Status(context.Context) Status {
	return Status{Healthy: true, State: StateOK}
}

func ExampleEventSource() {
	var events EventSource = exampleEventSource{
		events: []Event{{ID: "0000000000000000001-0000000001", ContractID: "CABC"}},
	}

	page, err := events.ListEvents(context.Background(), EventQuery{ContractID: "CABC"})
	if err != nil {
		fmt.Println("listing events:", err)
		return
	}
	fmt.Printf("found %d event for %s\n", len(page.Events), page.Events[0].ContractID)

	// Output: found 1 event for CABC
}

// TestCountEventsIntoBuckets covers the pure tallying logic directly, without
// going through a backend. The half-open boundary rules are subtle enough that
// a regression here would otherwise only surface through an integration test.
func TestCountEventsIntoBuckets(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	interval := 15 * time.Minute
	to := base.Add(time.Hour) // four buckets: [00:00,00:15), [00:15,00:30), [00:30,00:45), [00:45,01:00)

	tests := []struct {
		name      string
		events    []Event
		wantCount []int64
		wantTotal int64
	}{
		{
			name:      "no events yields zero-count buckets",
			events:    nil,
			wantCount: []int64{0, 0, 0, 0},
			wantTotal: 0,
		},
		{
			name: "events are placed by timestamp with half-open boundaries",
			events: []Event{
				{ID: "at-from", LedgerClosedAt: base},
				{ID: "inside-first", LedgerClosedAt: base.Add(14*time.Minute + 59*time.Second)},
				{ID: "at-boundary", LedgerClosedAt: base.Add(15 * time.Minute)},
				{ID: "inside-last", LedgerClosedAt: base.Add(45 * time.Minute)},
			},
			wantCount: []int64{2, 1, 0, 1},
			wantTotal: 4,
		},
		{
			name: "events outside [from, to) are excluded",
			events: []Event{
				{ID: "before-from", LedgerClosedAt: base.Add(-time.Nanosecond)},
				{ID: "at-to", LedgerClosedAt: to},
				{ID: "after-to", LedgerClosedAt: to.Add(time.Second)},
			},
			wantCount: []int64{0, 0, 0, 0},
			wantTotal: 0,
		},
		{
			name: "zero LedgerClosedAt falls back to CreatedAt",
			events: []Event{
				{ID: "fallback", CreatedAt: base.Add(30 * time.Minute)},
			},
			wantCount: []int64{0, 0, 1, 0},
			wantTotal: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buckets, total := CountEventsIntoBuckets(base, to, interval, tt.events)

			require.Len(t, buckets, len(tt.wantCount))
			for i, want := range tt.wantCount {
				assert.Equal(t, want, buckets[i].Count, "bucket %d", i)
				assert.Equal(t, base.Add(time.Duration(i)*interval), buckets[i].Start)
				assert.Equal(t, base.Add(time.Duration(i+1)*interval), buckets[i].End)
			}
			assert.Equal(t, tt.wantTotal, total)
		})
	}
}

// TestCountEventsIntoBucketsInvalidRanges covers the inputs that cannot
// describe any bucket. The function reports them as an empty series rather
// than panicking on a division by a zero interval or a backwards range.
func TestCountEventsIntoBucketsInvalidRanges(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	events := []Event{{ID: "e1", LedgerClosedAt: base}}

	tests := []struct {
		name     string
		from     time.Time
		to       time.Time
		interval time.Duration
	}{
		{name: "empty range", from: base, to: base, interval: time.Minute},
		{name: "backwards range", from: base.Add(time.Hour), to: base, interval: time.Minute},
		{name: "zero interval", from: base, to: base.Add(time.Hour), interval: 0},
		{name: "negative interval", from: base, to: base.Add(time.Hour), interval: -time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buckets, total := CountEventsIntoBuckets(tt.from, tt.to, tt.interval, events)
			assert.Empty(t, buckets)
			assert.Zero(t, total)
		})
	}
}

func ExampleContractPage() {
	page := ContractPage{
		Contracts: []Contract{
			{ID: "CABC123", EventCount: 42, FirstLedger: 100, LastLedger: 142},
		},
		NextCursor: "next-page",
	}

	contract := page.Contracts[0]
	fmt.Printf("%s has %d events\n", contract.ID, contract.EventCount)
	fmt.Println(page.NextCursor != "")
	// Output:
	// CABC123 has 42 events
	// true
}

func ExampleEventBucket() {
	start := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	bucket := EventBucket{
		Start: start,
		End:   start.Add(15 * time.Minute),
		Count: 3,
	}

	fmt.Printf("%s: %d events\n", bucket.Start.Format("15:04"), bucket.Count)
	// Output: 12:00: 3 events
}

func ExampleEventPage() {
	page := EventPage{
		Events: []Event{
			{ID: "0000000000000001-0000000001", ContractID: "CABC123"},
		},
		NextCursor: "next-page",
	}

	fmt.Printf("%d event for %s\n", len(page.Events), page.Events[0].ContractID)
	fmt.Println(page.NextCursor != "")
	// Output:
	// 1 event for CABC123
	// true
}

func ExampleContractStats() {
	stats := ContractStats{
		ContractID:  "CABC123",
		TotalEvents: 42,
		FirstLedger: 100,
		LastLedger:  142,
		TypeBreakdown: []TypeCount{
			{Type: "transfer", Count: 30},
			{Type: "mint", Count: 12},
		},
	}

	fmt.Printf("%s: %d events, ledgers %d-%d\n",
		stats.ContractID, stats.TotalEvents, stats.FirstLedger, stats.LastLedger)
	for _, count := range stats.TypeBreakdown {
		fmt.Printf("%s: %d\n", count.Type, count.Count)
	}
	// Output:
	// CABC123: 42 events, ledgers 100-142
	// transfer: 30
	// mint: 12
}
