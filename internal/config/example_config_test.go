package config_test

import (
	"fmt"
	"os"

	"github.com/sorotrail/sorovista/internal/config"
)

// setEnv sets the given variables and returns a function that restores the
// previous values. Examples have no *testing.T, so t.Setenv is not available.
func setEnv(vars map[string]string) (restore func()) {
	type saved struct {
		value string
		set   bool
	}
	previous := make(map[string]saved, len(vars))
	for name, value := range vars {
		old, ok := os.LookupEnv(name)
		previous[name] = saved{old, ok}
		os.Setenv(name, value)
	}
	return func() {
		for name, old := range previous {
			if old.set {
				os.Setenv(name, old.value)
			} else {
				os.Unsetenv(name)
			}
		}
	}
}

func ExampleConfig() {
	// DATABASE_URL is the only variable standalone mode requires. The rest are
	// blanked so a sourced .env cannot change the defaults printed below.
	defer setEnv(map[string]string{
		"DATABASE_URL":  "postgres://localhost/sorovista",
		"SOURCE_MODE":   "",
		"POLL_INTERVAL": "",
		"HTTP_ADDR":     "",
	})()

	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("source mode:", cfg.SourceMode)
	fmt.Println("poll interval:", cfg.PollInterval)
	fmt.Println("listen address:", cfg.HTTPAddr)
	// Output:
	// source mode: rpc
	// poll interval: 5s
	// listen address: :8080
}
