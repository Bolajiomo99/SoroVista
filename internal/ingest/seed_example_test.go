package ingest

import (
	"context"
	"fmt"

	"github.com/sorotrail/sorovista/internal/store"
)

// seedStore keeps per-contract cursors in memory on top of the shared mock
// store, which does not persist them.
type seedStore struct {
	*mockStore
	contracts map[string]store.ContractIngestState
}

func (s *seedStore) GetContractIngestState(_ context.Context, id string) (store.ContractIngestState, error) {
	return s.contracts[id], nil
}

func (s *seedStore) SaveContractIngestState(_ context.Context, st store.ContractIngestState) error {
	s.contracts[st.ContractID] = st
	return nil
}

func ExampleSeedContractCursors() {
	ctx := context.Background()

	// An upgraded deployment: a global cursor exists, but no per-contract
	// cursors have been written yet.
	st := &seedStore{
		mockStore: newMockStore(),
		contracts: map[string]store.ContractIngestState{},
	}
	st.state = store.IngestState{LastLedger: 500, LastCursor: "0000000500-0000000001"}

	watched := []string{"CABC", "CDEF"}
	if err := SeedContractCursors(ctx, st, watched); err != nil {
		fmt.Println("seed failed:", err)
		return
	}

	for _, id := range watched {
		s := st.contracts[id]
		fmt.Println(id, s.LastLedger, s.LastCursor)
	}
	// Output:
	// CABC 500 0000000500-0000000001
	// CDEF 500 0000000500-0000000001
}
