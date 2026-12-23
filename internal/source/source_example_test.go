package source

import (
	"fmt"
	"time"
)

func ExampleBucketQuery() {
	query := BucketQuery{
		ContractID: "CABC123",
		From:       time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		To:         time.Date(2025, time.January, 1, 1, 0, 0, 0, time.UTC),
		Interval:   15 * time.Minute,
	}

	fmt.Printf("Count events for %s every %s.\n", query.ContractID, FormatBucketInterval(query.Interval))
	// Output: Count events for CABC123 every 15m.
}

func ExampleBucketSeries() {
	series := BucketSeries{
		Interval:    "15m",
		TotalEvents: 3,
		Buckets: []EventBucket{
			{Count: 2},
			{Count: 1},
		},
	}

	fmt.Printf("%d events across %d buckets.\n", series.TotalEvents, len(series.Buckets))
	// Output: 3 events across 2 buckets.
}

func ExampleStatus() {
	status := Status{
		Mode:    "rpc",
		Healthy: true,
		State:   StateOK,
	}

	fmt.Printf("Source is %s (%s).\n", status.State, status.Mode)
	// Output: Source is ok (rpc).
}

func ExampleStats() {
	stats := Stats{
		TotalEvents:   42,
		ContractCount: 3,
		FirstLedger:   100,
		LastLedger:    200,
	}

	fmt.Printf("%d events across %d contracts.\n", stats.TotalEvents, stats.ContractCount)
	// Output: 42 events across 3 contracts.
}

func ExampleNormalizeLimit() {
	fmt.Println("default:", NormalizeLimit(0))
	fmt.Println("negative:", NormalizeLimit(-10))
	fmt.Println("valid:", NormalizeLimit(25))
	fmt.Println("clamped:", NormalizeLimit(500))
	// Output:
	// default: 50
	// negative: 50
	// valid: 25
	// clamped: 200
}

func ExampleFormatBucketInterval() {
	fmt.Println(FormatBucketInterval(0))
	fmt.Println(FormatBucketInterval(30 * time.Second))
	fmt.Println(FormatBucketInterval(15 * time.Minute))
	fmt.Println(FormatBucketInterval(2 * time.Hour))
	fmt.Println(FormatBucketInterval(1500 * time.Millisecond))
	// Output:
	// 0s
	// 30s
	// 15m
	// 2h
	// 1.5s
}

func ExampleBuildEmptyBuckets() {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(50 * time.Minute)

	buckets := BuildEmptyBuckets(from, to, 20*time.Minute)
	for _, b := range buckets {
		fmt.Printf("%s-%s: %d\n", b.Start.Format("15:04"), b.End.Format("15:04"), b.Count)
	}
	// Output:
	// 00:00-00:20: 0
	// 00:20-00:40: 0
	// 00:40-00:50: 0
}

func ExampleEvent() {
	event := Event{
		ID:         "0000000042-0000000001",
		ContractID: "CABC",
		Ledger:     42,
		Type:       "contract",
	}

	fmt.Printf("%s event for contract %s in ledger %d.\n", event.Type, event.ContractID, event.Ledger)
	// Output: contract event for contract CABC in ledger 42.
}

func ExampleDependencyStatus() {
	dependency := DependencyStatus{
		Healthy: true,
		Status:  StateOK,
		Detail:  "reachable",
	}

	fmt.Printf("Healthy: %t; status: %s; detail: %s\n",
		dependency.Healthy, dependency.Status, dependency.Detail)
	// Output: Healthy: true; status: ok; detail: reachable
}

func ExampleDependencyState() {
	status := DependencyStatus{
		Healthy: false,
		Status:  StateDegraded,
		Detail:  "one check is failing",
	}

	fmt.Printf("Dependency is %s: %s.\n", status.Status, status.Detail)
	// Output: Dependency is degraded: one check is failing.
}
