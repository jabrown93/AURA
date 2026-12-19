package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/models"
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
	previousVersion := config.AppVersion
	config.AppVersion = "2.1.30"
	t.Cleanup(func() { config.AppVersion = previousVersion })
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.UserAgent(); got != "aura/"+config.AppVersion {
			t.Errorf("unexpected user agent %q", got)
		}
		if r.URL.Path != "/config" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected authenticated request or path %s", r.URL.Path)
		}
		w.Write([]byte(`{"data":{}}`))
	}))
	if err := CheckAPI(testContext()); err.Message != "" {
		t.Fatal(err)
	}
}

func TestManualImportAssetURLs(t *testing.T) {
	fakeAPI(t, map[string]string{"/assets/manual123": `{"data":{"extension":"png"}}`})
	previous := config.Current.Mediux.DownloadQuality
	t.Cleanup(func() { config.Current.Mediux.DownloadQuality = previous })
	config.Current.Mediux.DownloadQuality = "original"
	ctx := testContext()
	image := models.ImageFile{ID: "---manual123"}
	for quality, path := range map[ImageQuality]string{
		ImageQualityOriginal: "original/manual123.png", ImageQualityOptimized: "jpg/manual123.jpg", ImageQualityThumb: "w300/manual123.avif",
	} {
		got, err := ImageURL(ctx, image, quality)
		if err.Message != "" || got != ImagesURL+"/assets/"+path {
			t.Errorf("%s got %q, %v", quality, got, err)
		}
	}
	if got := NotificationImageURL(ctx, image); got != ImagesURL+"/assets/jpg/manual123.jpg" {
		t.Errorf("notification got %q", got)
	}
	if _, err := ImageURL(ctx, models.ImageFile{ID: "---"}, ImageQualityThumb); err.Message == "" {
		t.Error("empty imported ID accepted")
	}
}
