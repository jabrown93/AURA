package autodownload

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"aura/config"
	"aura/logging"
	"aura/models"
)

func TestMissingKometaTitlecards(t *testing.T) {
	old, oldGet := config.Current, getShowSet
	t.Cleanup(func() { config.Current, getShowSet = old, oldGet })
	root := t.TempDir()
	config.Current.MediaServer.Type = "Plex"
	config.Current.Images.Kometa = config.Config_Kometa{
		Enabled: true, AssetDirectory: root, LibraryAssetFolders: map[string]string{"TV Shows": "tv"},
	}
	dir := filepath.Join(root, "tv", "Show")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"s01e09-1.PNG": "card", "S01E10.jpg": ""} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	season := models.MediaItemSeason{SeasonNumber: 1}
	set := models.DBPosterSetDetail{AutoDownload: true, SelectedTypes: models.SelectedTypes{Titlecard: true}}
	set.ID = "60997"
	for episode, id := range map[int]string{9: "existing", 10: "empty", 11: "missing", 12: "unavailable"} {
		if episode != 12 {
			season.Episodes = append(season.Episodes, models.MediaItemEpisode{EpisodeNumber: episode})
		}
		set.Images = append(set.Images, models.ImageFile{ID: id, Type: "titlecard", SeasonNumber: &season.SeasonNumber, EpisodeNumber: &episode})
	}
	getShowSet = func(context.Context, string, string, string) (models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
		return models.SetRef{PosterSet: set.PosterSet}, nil, logging.LogErrorInfo{}
	}
	item := models.MediaItem{Type: "show", LibraryTitle: "TV Shows", Series: &models.MediaItemSeries{Location: "/shows/Show", Seasons: []models.MediaItemSeason{season}}}
	saved := models.DBSavedItem{MediaItem: item, PosterSets: []models.DBPosterSetDetail{set}}
	_, updates := handleShow(testContext(), item, saved)
	if len(updates) != 1 || len(updates[0].OnlyImages) != 2 {
		t.Fatalf("expected only empty and missing cards, got %+v", updates)
	}
	for _, image := range updates[0].OnlyImages {
		if image.ID != "empty" && image.ID != "missing" {
			t.Fatalf("unexpected repair: %+v", image)
		}
	}
	config.Current.Images.Kometa.AssetDirectory = filepath.Join(root, "offline")
	if _, updates := handleShow(testContext(), item, saved); len(updates) != 0 {
		t.Fatalf("unexpected repair for unavailable library: %+v", updates)
	}
	config.Current.Images.Kometa.AssetDirectory = root
	config.Current.Images.Kometa.Enabled = false
	if _, updates := handleShow(testContext(), item, saved); len(updates) != 0 {
		t.Fatalf("unexpected repair with Kometa disabled: %+v", updates)
	}
}

// Regression test for the drifted season-poster gate in handleShow: it previously admitted an
// image when either SeasonPoster or SpecialSeasonPoster was selected, so a set selecting only
// one of the two downloaded both kinds.
func TestSeasonPosterSelected(t *testing.T) {
	seasonNumber := func(n int) *int { return &n }

	tests := []struct {
		name          string
		selectedTypes models.SelectedTypes
		seasonNumber  *int
		want          bool
	}{
		{"season 0 with special selected", models.SelectedTypes{SpecialSeasonPoster: true}, seasonNumber(0), true},
		{"season 0 with only regular selected", models.SelectedTypes{SeasonPoster: true}, seasonNumber(0), false},
		{"season 1 with regular selected", models.SelectedTypes{SeasonPoster: true}, seasonNumber(1), true},
		{"season 1 with only special selected", models.SelectedTypes{SpecialSeasonPoster: true}, seasonNumber(1), false},
		{"nil season with both selected", models.SelectedTypes{SeasonPoster: true, SpecialSeasonPoster: true}, nil, false},
		{"season 1 with neither selected", models.SelectedTypes{}, seasonNumber(1), false},
	}

	item := models.MediaItem{Type: "show", Series: &models.MediaItemSeries{Seasons: []models.MediaItemSeason{{SeasonNumber: 0}, {SeasonNumber: 1}}}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			image := models.ImageFile{Type: "season_poster", SeasonNumber: tt.seasonNumber}
			if got := models.ImageIsSelected(item, tt.selectedTypes, image); got != tt.want {
				t.Errorf("ImageIsSelected() = %v, want %v", got, tt.want)
			}
		})
	}
}
