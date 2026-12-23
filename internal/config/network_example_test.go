package config_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/config"
	"github.com/sorotrail/sorovista/internal/rpc"
)

func ExampleStartupNetworkCheck() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"passphrase":"` + rpc.PassphraseTestnet + `"}}`))
	}))
	defer srv.Close()

	client := rpc.NewHTTPClient(srv.URL, srv.Client())
	err := config.StartupNetworkCheck(context.Background(), client, rpc.PassphraseTestnet)
	fmt.Println(err)

	// Output:
	// <nil>
}
