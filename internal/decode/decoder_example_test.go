package decode_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleTopicsValue() {
	var dec decode.Decoder
	e := decode.RawEvent{}

	t, v, err := decode.TopicsValue(dec, e)
	fmt.Printf("err: %v, t: %s, v: %s\n", err != nil, string(t), string(v))
	// Output:
	// err: false, t: [], v: null
}
