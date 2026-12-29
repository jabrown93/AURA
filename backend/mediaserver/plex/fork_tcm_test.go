package plex

import (
	"aura/config"
	"aura/mediux"
	"aura/models"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestTCMTitlecardPriority(t *testing.T) {
	fake, p := newFakePlex(t)
	config.Current.MainMediaServer = p.Config.ID
	root := t.TempDir()
	config.Current.Images.Kometa = config.Config_Kometa{
		Enabled: true, AssetDirectory: root, LibraryAssetFolders: map[string]string{"TV Shows": "tv"},
	}
	config.Current.Images.CacheImages.Enabled = true
	old := mediux.FullTempImageFolder
	t.Cleanup(func() { mediux.FullTempImageFolder = old })
	mediux.FullTempImageFolder = root
	if err := os.WriteFile(filepath.Join(root, "card_00010101000000.jpg"), []byte("static"), 0600); err != nil {
		t.Fatal(err)
	}
	show := &models.MediaItem{Type: "show", LibraryTitle: "TV Shows", Series: &models.MediaItemSeries{
		Location: "/shows/Show", Seasons: []models.MediaItemSeason{{SeasonNumber: 1, Episodes: []models.MediaItemEpisode{
			{SeasonNumber: 1, EpisodeNumber: 1, RatingKey: "101"},
			{SeasonNumber: 1, EpisodeNumber: 2, RatingKey: "102"},
		}}},
	}}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer reader" {
			t.Error("missing reader authorization")
		}
		if r.URL.Path == "/down" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"tv/Show/S01E01":"/cards/a.jpg","anime/Show/S01E02":"/cards/b.jpg"}`))
	}))
	defer server.Close()
	t.Setenv("TCM_OIDC_SERIES_READ_TOKEN", "reader")
	t.Setenv("TCM_KOMETA_CARDS_URL", server.URL)
	ctx := WithTCMCards(testContext())
	card := models.ImageFile{ID: "card", Type: "titlecard", SeasonNumber: num(1)}
	for _, episode := range []int{1, 2} {
		card.EpisodeNumber = num(episode)
		if e := p.DownloadApplyImageToMediaItem(ctx, show, card); e.Message != "" {
			t.Fatal(e.Message)
		}
		if len(fake.changes) != episode-1 {
			t.Fatalf("unexpected Plex uploads after episode %d: %v", episode, fake.changes)
		}
	}
	if data, err := os.ReadFile(filepath.Join(root, "tv", "Show", "S01E01.jpg")); err != nil || string(data) != "static" {
		t.Fatalf("preferred card lost static backup: %q, %v", data, err)
	}
	if calls.Load() != 1 {
		t.Fatal("expected one TCM lookup per batch")
	}
	t.Setenv("TCM_KOMETA_CARDS_URL", server.URL+"/down")
	if e := p.DownloadApplyImageToMediaItem(testContext(), show, card); e.Message != "" || len(fake.changes) != 1 {
		t.Fatalf("TCM outage should preserve Plex artwork: %v %v", e, fake.changes)
	}
	t.Setenv("TCM_KOMETA_CARDS_URL", "")
	if e := p.DownloadApplyImageToMediaItem(testContext(), show, card); e.Message != "" || len(fake.changes) != 2 {
		t.Fatalf("disabled integration should apply static artwork: %v %v", e, fake.changes)
	}
	config.Current.Images.Kometa.AssetDirectory = filepath.Join(root, "card_00010101000000.jpg")
	if e := p.DownloadApplyImageToMediaItem(testContext(), show, card); e.Message == "" || len(fake.changes) != 2 {
		t.Fatalf("failed titlecard write should fail before Plex upload: %v %v", e, fake.changes)
	}
}

func TestKometaTitlecardsConfinesScan(t *testing.T) {
	old := config.Current
	t.Cleanup(func() { config.Current = old })
	root := t.TempDir()
	config.Current.MediaServer.Type = "Plex"
	config.Current.Images.Kometa = config.Config_Kometa{Enabled: true, AssetDirectory: root}
	show := models.MediaItem{Type: "show", Series: &models.MediaItemSeries{Location: "/shows/Show"}}
	outside := t.TempDir()
	card := filepath.Join(outside, "S01E01.jpg")
	if err := os.WriteFile(card, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "Show")); err != nil {
		t.Fatal(err)
	}
	if cards, err := KometaTitlecards(testContext(), show); err == nil || cards != nil {
		t.Errorf("followed external show folder: %v, %v", cards, err)
	}
	show.Series.Location = "/shows/Other"
	dir := filepath.Join(root, "Other")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(card, filepath.Join(dir, "S01E01.jpg")); err != nil {
		t.Fatal(err)
	}
	if cards, err := KometaTitlecards(testContext(), show); err == nil || cards != nil {
		t.Errorf("followed external title card: %v, %v", cards, err)
	}
}
