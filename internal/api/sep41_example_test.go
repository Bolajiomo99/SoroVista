package api

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/source"
)

func ExampleTokenInfo() {
	// A SEP-41 transfer event: topics are the event name, the sender
	// and the recipient; the value is the i128 amount.
	info := DetectTokenEvent(source.Event{
		Topics: json.RawMessage(`[
			{"symbol": "transfer"},
			{"address": "GA...SENDER"},
			{"address": "GA...RECIPIENT"}]`),
		Value: json.RawMessage(`{"i128": "1000000"}`),
	})

	fmt.Printf("%s: %s sent %s to %s\n", info.Event, info.From, info.Amount, info.To)

	// Output:
	// transfer: GA...SENDER sent 1000000 to GA...RECIPIENT
}

func ExampleDetectTokenEvent() {
	// A SEP-41 burn: topic 1 is the admin and topic 2 the holder, so the
	// annotation reports the holder as From and the admin as To.
	info := DetectTokenEvent(source.Event{
		Topics: json.RawMessage(`[
			{"symbol": "burn"},
			{"address": "GA...ADMIN"},
			{"address": "GA...HOLDER"}]`),
		Value: json.RawMessage(`{"i128": "500"}`),
	})
	fmt.Printf("%s: from=%s to=%s amount=%s\n", info.Event, info.From, info.To, info.Amount)

	// An event that does not match the SEP-41 layout yields nil.
	other := DetectTokenEvent(source.Event{Topics: json.RawMessage(`[{"symbol": "ping"}]`)})
	fmt.Println(other == nil)

	// Output:
	// burn: from=GA...HOLDER to=GA...ADMIN amount=500
	// true
}
