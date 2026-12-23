package sorotrailsource_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/source/sorotrailsource"
)

func ExampleNew() {
	src := sorotrailsource.New("https://sorotrail.example.com", nil)
	fmt.Printf("%T\n", src)
	// Output:
	// *sorotrailsource.Source
}
