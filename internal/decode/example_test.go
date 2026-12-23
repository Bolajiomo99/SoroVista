package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
	"github.com/stellar/go-stellar-sdk/xdr"
)

func ExampleShorten() {
	// Shorten abbreviates a long identifier for table display,
	// keeping the specified number of runes from each end.
	id := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"
	short := decode.Shorten(id, 6)
	fmt.Println(short)

	// Output:
	// CDLZFC…HGCYSC
}

func ExampleNewXDRDecoder() {
	dec := decode.NewXDRDecoder()

	var sym xdr.ScSymbol = "transfer"
	sc := xdr.ScVal{
		Type: xdr.ScValTypeScvSymbol,
		Sym:  &sym,
	}
	base64XDR, err := xdr.MarshalBase64(sc)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	got, err := dec.DecodeScVal(base64XDR)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	fmt.Println(string(got))
	// Output:
	// {"symbol":"transfer"}
}

func ExampleRenderTopics() {
	raw := json.RawMessage(`[{"symbol":"transfer"},{"address":"GABC"}]`)
	topics := decode.RenderTopics(raw)
	fmt.Println(topics)
	// Output:
	// [transfer GABC]
}

func ExampleRender() {
	raw := json.RawMessage(`{"symbol":"transfer"}`)
	fmt.Println(decode.Render(raw))
	// Output:
	// transfer
}

// ExampleDecoder decodes through the interface, so any implementation could
// stand in for the default one, and renders each result for display.
func ExampleDecoder() {
	var d decode.Decoder = decode.NewXDRDecoder()

	for _, payload := range []string{
		"AAAADwAAAAh0cmFuc2Zlcg==",     // symbol
		"AAAACgAAAAAAAAAAAAAAAAAAA+g=", // i128
	} {
		raw, err := d.DecodeScVal(payload)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Printf("%s renders as %s\n", raw, decode.Render(raw))
	}
	// Output:
	// {"symbol":"transfer"} renders as transfer
	// {"i128":"1000"} renders as 1000
}

// ExampleRawEvent extracts topics and value from an event whose topics are
// base64 XDR and whose value the node already decoded. Node-decoded JSON
// takes precedence; everything else goes through the Decoder.
func ExampleRawEvent() {
	event := decode.RawEvent{
		Topic:     []string{"AAAADwAAAAh0cmFuc2Zlcg=="},
		ValueJSON: json.RawMessage(`{"i128":"1000"}`),
	}

	topics, value, err := decode.TopicsValue(decode.NewXDRDecoder(), event)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("topics:", string(topics))
	fmt.Println("value:", string(value))
	// Output:
	// topics: [{"symbol":"transfer"}]
	// value: {"i128":"1000"}
}

// ExampleXDRDecoder decodes one base64 XDR ScVal into the single-key JSON
// shape the RPC emits. The i128 becomes a decimal string, so no precision is
// lost passing through JSON.
func ExampleXDRDecoder() {
	raw, err := decode.NewXDRDecoder().DecodeScVal("AAAACgAAAAAAAAAAAAAAAAAAA+g=")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(string(raw))
	// Output:
	// {"i128":"1000"}
}

func ExampleEventName() {
	// The event name is the first topic, when it is a symbol or a string.
	topics := json.RawMessage(`[{"symbol":"transfer"},{"string":"extra"}]`)
	fmt.Println(decode.EventName(topics))

	// Topics that do not follow the convention yield an empty name.
	fmt.Printf("%q\n", decode.EventName(json.RawMessage(`[{"u32":7}]`)))
	// Output:
	// transfer
	// ""
}
