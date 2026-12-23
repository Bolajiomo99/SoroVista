package ingest

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/sorotrail/sorovista/internal/store"
)

func ExampleOptions() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// A node whose tip is ledger 1000, and an empty store. Saving the ingest
	// position marks the end of a poll, so the example stops there.
	client := &mockRPC{latest: 1000}
	st := newMockStore()
	st.onSaveState = func(store.IngestState) { cancel() }

	// StartLedger is left at zero, so a cold start reaches back
	// RetentionLedgers from the tip.
	opts := Options{
		WatchedContracts: []string{"CABC"},
		PollInterval:     5 * time.Second,
		RetentionLedgers: 100,
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := New(client, st, passthroughDecoder{}, opts, log).Run(ctx); err != nil {
		fmt.Println("run failed:", err)
		return
	}

	for _, req := range client.capturedRequests() {
		fmt.Println("contracts:", req.Filters[0].ContractIDs)
		fmt.Println("start ledger:", req.StartLedger)
	}
	// Output:
	// contracts: [CABC]
	// start ledger: 900
}

// memorySaver keeps per-contract positions in a map. It is not safe for
// concurrent use. In production the Postgres store fills this role.
type memorySaver map[string]store.ContractIngestState

// GetContractIngestState returns the zero state, not an error, for a contract
// that has never been saved; the ingester treats that as a cold start.
func (m memorySaver) GetContractIngestState(_ context.Context, contractID string) (store.ContractIngestState, error) {
	return m[contractID], nil
}

func (m memorySaver) SaveContractIngestState(_ context.Context, s store.ContractIngestState) error {
	m[s.ContractID] = s
	return nil
}

func ExampleContractIngestSaver() {
	ctx := context.Background()

	// Pass a saver as Options.PerContractResumers to give each watched
	// contract its own resume position.
	var saver ContractIngestSaver = memorySaver{}

	if err := saver.SaveContractIngestState(ctx, store.ContractIngestState{
		ContractID: "CABC",
		LastLedger: 200,
	}); err != nil {
		fmt.Println("save failed:", err)
		return
	}

	for _, id := range []string{"CABC", "CNEW"} {
		state, err := saver.GetContractIngestState(ctx, id)
		if err != nil {
			fmt.Println("get failed:", err)
			return
		}
		fmt.Println(id, "last ledger:", state.LastLedger)
	}
	// Output:
	// CABC last ledger: 200
	// CNEW last ledger: 0
}
