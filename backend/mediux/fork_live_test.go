package mediux

import (
	"os"
	"testing"
)

// TestPublicMediUXLive is opt-in because it fetches public API data and one thumbnail.
func TestPublicMediUXLive(t *testing.T) {
	if os.Getenv("AURA_TEST_MEDIUX_LIVE") != "1" {
		t.Skip("live MediUX check disabled")
	}
	ctx := testContext()
	if err := CheckAPI(ctx); err.Message != "" {
		t.Fatal(err)
	}
	set, _, err := GetShowSetByID(ctx, "61101", "", "")
	if err.Message != "" || len(set.Images) == 0 {
		t.Fatalf("expected a public show set, got %v", err)
	}
	data, kind, err := GetImage(ctx, set.Images[0].ID, "", ImageQualityThumb)
	if err.Message != "" || len(data) == 0 {
		t.Fatalf("expected thumbnail, got %v", err)
	}
	t.Logf("%d images in set, %d bytes in %s thumbnail", len(set.Images), len(data), kind)
}
