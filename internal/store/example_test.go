package store

import (
	"fmt"
)

func ExampleIngestState() {
	state := IngestState{
		LastLedger: 123456,
		LastCursor: "0000000000000123456-0000000001",
	}

	fmt.Printf("resume from ledger %d at cursor %s\n", state.LastLedger, state.LastCursor)

	// Output: resume from ledger 123456 at cursor 0000000000000123456-0000000001
}

func ExampleContractIngestState() {
	state := ContractIngestState{
		ContractID: "CABC",
		LastLedger: 123456,
		LastCursor: "0000000000000123456-0000000001",
	}

	fmt.Printf("resume %s from ledger %d\n", state.ContractID, state.LastLedger)

	// Output: resume CABC from ledger 123456
}

func ExamplePostgres() {
	var _ Store = (*Postgres)(nil)
	fmt.Println("Postgres implements Store")

	// Output: Postgres implements Store
}
