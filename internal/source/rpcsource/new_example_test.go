package rpcsource_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/source/rpcsource"
)

func ExampleNew() {
	// rpcsource.New creates a standalone-mode source from a store and an RPC client.
	// Passing nil here demonstrates the signature call in minimal form.
	src := rpcsource.New(nil, nil)
	fmt.Println(src != nil)
	// Output:
	// true
}
