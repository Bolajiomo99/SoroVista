package api

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/source"
)

func ExampleBroker() {
	broker := NewBroker()
	events, cancel := broker.Subscribe(source.EventQuery{})
	defer cancel()

	broker.Publish([]source.Event{{ID: "0000000100-0000000001"}})
	fmt.Println((<-events).ID)

	// Output:
	// 0000000100-0000000001
}
