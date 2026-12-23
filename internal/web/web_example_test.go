package web

import (
	"fmt"
	"io"
	"log/slog"
)

func ExampleNew() {
	server, err := New(
		&fakeSource{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	if server == nil {
		fmt.Println("server unavailable")
		return
	}
	fmt.Println("server ready")

	// Output:
	// server ready
}
