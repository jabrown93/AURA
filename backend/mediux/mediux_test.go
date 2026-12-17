package mediux

import (
	"aura/config"
	"aura/logging"
	"context"

	"net/http"
	"net/http/httptest"

	"testing"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

// useFakeMediux points the MediUX client at a fake server for the test
func useFakeMediux(t *testing.T, handler http.Handler) {
	t.Helper()
	server := httptest.NewServer(handler)
	previousURL, previousConfig := MediuxApiURL, config.Current
	t.Cleanup(func() {
		server.Close()
		MediuxApiURL, config.Current = previousURL, previousConfig
	})
	MediuxApiURL = server.URL
	config.Current.Mediux.ApiToken = "token"
}

func TestPublicPreflight(t *testing.T) {
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/config" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected authenticated request or path %s", r.URL.Path)
		}
		w.Write([]byte(`{"data":{}}`))
	}))
	if err := CheckAPI(testContext()); err.Message != "" {
		t.Fatal(err)
	}
}
