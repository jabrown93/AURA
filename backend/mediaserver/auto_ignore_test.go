package mediaserver

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type autoIgnoreTestDB struct {
	database.DB
	mode       string
	checkErr   logging.LogErrorInfo
	ignored    int
	ignoredIDs []string
}

func (db *autoIgnoreTestDB) GetTempIgnoredItems(context.Context) ([]models.MediaItem, logging.LogErrorInfo) {
	return nil, logging.LogErrorInfo{}
}

func (db *autoIgnoreTestDB) CheckIfMediaItemExists(context.Context, string, string, string) (bool, string, []models.DBSavedSet, logging.LogErrorInfo) {
	return db.mode != "", db.mode, nil, db.checkErr
}

func (db *autoIgnoreTestDB) AutoIgnoreMediaItem(_ context.Context, tmdbID, _, _ string) logging.LogErrorInfo {
	db.ignored++
	db.ignoredIDs = append(db.ignoredIDs, tmdbID)
	db.mode = "until-set-available"
	return logging.LogErrorInfo{}
}

func TestAutoIgnoreContinuesAfterLookupFailure(t *testing.T) {
	for _, failure := range []string{"movie", "show", "collection", "cancelled"} {
		t.Run(failure, func(t *testing.T) {
			oldConfig, oldDB, oldURL, oldCache := config.Current, database.Client, mediux.MediuxApiURL, cache.LibraryStore
			t.Cleanup(func() {
				config.Current, database.Client, mediux.MediuxApiURL, cache.LibraryStore = oldConfig, oldDB, oldURL, oldCache
			})
			db := &autoIgnoreTestDB{}
			database.Client = db
			config.Current.UserPreferences.AutoIgnoreItemsWithoutSets = true
			ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
			ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/1") && (failure != "collection" || r.URL.Path == "/movies/1") {
					if failure == "cancelled" {
						cancel()
					}
					http.Error(w, "unavailable", 500)
					return
				}
				fmt.Fprint(w, `{"data":[]}`)
			}))
			defer server.Close()
			mediux.MediuxApiURL = server.URL
			itemType := "movie"
			if failure == "show" {
				itemType = "show"
			}
			cache.LibraryStore = cache.Cache_NewLibraryCache()
			cache.LibraryStore.UpdateSection(&models.LibrarySection{
				LibrarySectionBase: models.LibrarySectionBase{ID: "1", Title: "Library", Type: "movie"},
				MediaItems: []models.MediaItem{
					{TMDB_ID: "1", Type: itemType, LibraryTitle: "Library"},
					{TMDB_ID: "2", Type: "show", LibraryTitle: "Library"},
				},
			})
			err := HandleTempIgnoredItems(ctx)
			if err.Message == "" {
				t.Fatal("lookup error was not reported")
			}
			if failure == "cancelled" {
				if db.ignored != 0 || err.Message != "Auto-ignore scan cancelled" {
					t.Fatalf("cancelled scan ignored %v, error=%q", db.ignoredIDs, err.Message)
				}
				return
			}
			if len(db.ignoredIDs) != 1 || db.ignoredIDs[0] != "2" {
				t.Fatalf("ignored %v, want only healthy item 2", db.ignoredIDs)
			}
		})
	}
}

func TestAutoIgnoreItemsWithoutSets(t *testing.T) {
	for _, tc := range []struct {
		name, itemType, id, mode          string
		enabled, dbError                  bool
		status, wantIgnored, wantRequests int
	}{
		{name: "disabled", itemType: "movie", id: "1"},
		{name: "unknown movie", enabled: true, itemType: "movie", id: "1", status: 404, wantIgnored: 1, wantRequests: 2},
		{name: "movie without sets", enabled: true, itemType: "movie", id: "1", wantIgnored: 1, wantRequests: 2},
		{name: "show without sets", enabled: true, itemType: "show", id: "1", wantIgnored: 1, wantRequests: 1},
		{name: "movie with sets", enabled: true, itemType: "movie", id: "1", wantRequests: 3},
		{name: "show with sets", enabled: true, itemType: "show", id: "1", wantRequests: 3},
		{name: "collection sets", enabled: true, itemType: "movie", id: "1", wantRequests: 4},
		{name: "lookup failure", enabled: true, itemType: "movie", id: "1", status: 500, wantRequests: 1},
		{name: "collection lookup failure", enabled: true, itemType: "movie", id: "1", wantRequests: 2},
		{name: "manual ignore", enabled: true, itemType: "movie", id: "1", mode: "always"},
		{name: "new set ignore", enabled: true, itemType: "show", id: "1", mode: "until-new-set-available"},
		{name: "missing ID", enabled: true, itemType: "movie"},
		{name: "unsupported type", enabled: true, itemType: "episode", id: "1"},
		{name: "database failure", enabled: true, itemType: "show", id: "1", dbError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldConfig, oldDB, oldURL, oldCache := config.Current, database.Client, mediux.MediuxApiURL, cache.LibraryStore
			t.Cleanup(func() {
				config.Current, database.Client, mediux.MediuxApiURL, cache.LibraryStore = oldConfig, oldDB, oldURL, oldCache
			})
			db := &autoIgnoreTestDB{mode: tc.mode}
			if tc.dbError {
				db.checkErr.Message = "database unavailable"
			}
			database.Client = db
			config.Current.UserPreferences.AutoIgnoreItemsWithoutSets = tc.enabled
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if tc.status != 0 {
					w.WriteHeader(tc.status)
					return
				}
				response := `{"data":[]}`
				switch r.URL.Path {
				case "/movies/1/sets", "/shows/1/sets":
					if strings.HasSuffix(tc.name, " with sets") {
						response = `{"data":[{"id":7}]}`
					}
				case "/movies/1", "/shows/1":
					response = `{"data":{"id":1}}`
					if tc.name == "collection lookup failure" {
						http.Error(w, "failure", 500)
						return
					}
					if tc.name == "collection sets" {
						response = `{"data":{"id":1,"collection":{"id":5}}}`
					}
				case "/movie-set/7", "/show-set/7":
					response = fmt.Sprintf(`{"data":{"id":7,"%s":{"id":1}}}`, tc.itemType)
				case "/collections/5/sets":
					response = `{"data":[{"id":7}]}`
				case "/collection-set/7":
					response = `{"data":{"id":7,"collection":{"id":5,"movies":[{"id":1,"poster":{"id":"p"}}]}}}`
				default:
					t.Errorf("unexpected %s", r.URL.Path)
				}
				fmt.Fprint(w, response)
			}))
			defer server.Close()
			mediux.MediuxApiURL = server.URL
			cache.LibraryStore = cache.Cache_NewLibraryCache()
			cache.LibraryStore.UpdateSection(&models.LibrarySection{
				LibrarySectionBase: models.LibrarySectionBase{ID: "1", Title: "Library", Type: tc.itemType},
				MediaItems:         []models.MediaItem{{TMDB_ID: tc.id, Type: tc.itemType, LibraryTitle: "Library"}},
			})
			ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
			ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
			err := HandleTempIgnoredItems(ctx)
			wantError := tc.dbError || (tc.status != 0 && tc.status != 404) || tc.name == "collection lookup failure"
			if (err.Message != "") != wantError {
				t.Fatalf("error=%q, wantError=%v", err.Message, wantError)
			}
			if db.ignored != tc.wantIgnored || requests != tc.wantRequests {
				t.Fatalf("ignored=%d requests=%d, want %d/%d", db.ignored, requests, tc.wantIgnored, tc.wantRequests)
			}
			if tc.wantIgnored > 0 {
				HandleTempIgnoredItems(ctx)
				if db.ignored != 1 {
					t.Fatal("repeated scan duplicated ignore")
				}
			}
		})
	}
}
