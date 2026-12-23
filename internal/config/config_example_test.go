package config_test

import (
	"fmt"
	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleValidContractID() {
	validID := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"
	fmt.Println(config.ValidContractID(validID))

	invalidID := "not-a-valid-contract-id"
	fmt.Println(config.ValidContractID(invalidID))

	// Output:
	// true
	// false
}
