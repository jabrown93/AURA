package routes_validation

import (
	"aura/mediux"
	"aura/utils/httpx"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateMediuxInfoReportsAPIFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	previous := mediux.MediuxApiURL
	mediux.MediuxApiURL = server.URL
	t.Cleanup(func() { mediux.MediuxApiURL = previous })

	req := httptest.NewRequest(http.MethodPost, "/api/validate/mediux", strings.NewReader(`{"mediux_info":{}}`))
	rec := httptest.NewRecorder()
	ValidateMediuxInfo(rec, req)

	var response httpx.JSONResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusInternalServerError || response.Status != "error" ||
		response.Error == nil || !strings.Contains(response.Error.Message, "503") {
		t.Fatalf("expected MediUX failure, got %d %s", rec.Code, rec.Body)
	}
}
