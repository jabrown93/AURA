package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	"context"
	"testing"
	"time"
)

type damagedQueueDB struct {
	database.DB
	claims []database.DownloadQueueJob
}

func (db *damagedQueueDB) ClaimNextDownloadQueueJob(context.Context, string) (database.DownloadQueueJob, bool, logging.LogErrorInfo) {
	if len(db.claims) == 0 {
		return database.DownloadQueueJob{}, false, logging.LogErrorInfo{}
	}
	job := db.claims[0]
	db.claims = db.claims[1:]
	return job, true, logging.LogErrorInfo{}
}

func (db *damagedQueueDB) GetAllDownloadQueueJobs(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
	return []database.DownloadQueueJob{{ID: 1, Status: "error", ResultMessage: "Unreadable"}}, logging.LogErrorInfo{}
}

func TestClaimPublishesDamagedJobs(t *testing.T) {
	old := database.Client
	t.Cleanup(func() { database.Client = old })
	events := QueueBroadcaster.Subscribe()
	defer QueueBroadcaster.Unsubscribe(events)
	for _, valid := range []bool{false, true} {
		db := &damagedQueueDB{claims: []database.DownloadQueueJob{{ID: 1, Status: "error"}}}
		if valid {
			db.claims = append(db.claims, database.DownloadQueueJob{ID: 2, Status: "processing"})
		}
		database.Client = db
		job, found := claimNextJob(context.Background())
		if found != valid || (valid && job.ID != 2) {
			t.Fatalf("unexpected claim: %+v %v", job, found)
		}
		select {
		case event := <-events:
			if event.Type != "queue_reordered" || len(event.Jobs) != 1 || event.Jobs[0].ResultMessage != "Unreadable" {
				t.Fatalf("unexpected recovery event: %+v", event)
			}
		default:
			t.Fatal("missing recovery event")
		}
	}
}

func TestImagesToSave(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	setImages := []models.ImageFile{
		{ID: "poster", Type: "poster", Modified: day(9)},
		{ID: "backdrop", Type: "backdrop", Modified: day(9)},
		{ID: "e1", Type: "titlecard", Modified: day(9)},
		{ID: "logo", Type: "logo", Modified: day(9)},
		{ID: "unattempted", Type: "titlecard", Modified: day(9)},
	}
	results := []mediaserver.ImageResult{
		{Image: setImages[0]},
		{Image: setImages[1], Err: logging.LogErrorInfo{Message: "failed"}},
		{Image: setImages[2], Err: logging.LogErrorInfo{Message: "failed"}},
	}
	previous := map[string]models.ImageFile{
		"backdrop|backdrop": {ID: "backdrop", Type: "backdrop", Modified: day(1)},
		"logo|logo":         {ID: "logo", Type: "logo", Modified: day(1)},
	}

	saved := map[string]time.Time{}
	for _, image := range imagesToSave(setImages, results, previous) {
		saved[image.ID] = image.Modified
	}
	// The poster downloaded, so it's saved with its new date
	if !saved["poster"].Equal(day(9)) {
		t.Errorf("poster saved with %v, want the new date", saved["poster"])
	}
	// The backdrop failed, so it keeps what was saved before
	if !saved["backdrop"].Equal(day(1)) {
		t.Errorf("backdrop saved with %v, want the date saved before", saved["backdrop"])
	}
	// The title card failed and wasn't saved before, so it isn't saved
	if _, ok := saved["e1"]; ok {
		t.Error("the failed new title card shouldn't be saved")
	}
	if !saved["logo"].Equal(day(1)) {
		t.Errorf("unattempted logo saved with %v, want previous date", saved["logo"])
	}
	if _, ok := saved["unattempted"]; ok {
		t.Error("unattempted new image should not be saved")
	}
}

func TestAppliedImageTypes(t *testing.T) {
	special := 0
	season := 1
	for _, tc := range []struct {
		name   string
		images []models.ImageFile
		want   models.SelectedTypes
	}{
		{"episode refresh", []models.ImageFile{{Type: "titlecard"}}, models.SelectedTypes{Titlecard: true}},
		{"season refresh", []models.ImageFile{{Type: "season_poster", SeasonNumber: &season}}, models.SelectedTypes{SeasonPoster: true}},
		{"special refresh", []models.ImageFile{{Type: "season_poster", SeasonNumber: &special}}, models.SelectedTypes{SpecialSeasonPoster: true}},
		{"poster and backdrop", []models.ImageFile{{Type: "poster"}, {Type: "backdrop"}}, models.SelectedTypes{Poster: true, Backdrop: true}},
		{"no successful images", nil, models.SelectedTypes{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := appliedImageTypes(tc.images); got != tc.want {
				t.Errorf("applied image types = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCollectionImagesDetectsCancellationAfterBatch(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	defer ld.Log()
	stop, cancel := context.WithCancel(ctx)
	cancel()
	_, stopped := applyCollectionImages(ctx, stop, &models.QueuedCollectionImages{}, "", newJobProgress(1, "test", nil))
	if !stopped {
		t.Fatal("cancellation must be detected even without a stopped image result")
	}
}

func TestSavedImagesBySet(t *testing.T) {
	oldGet := getSavedSets
	t.Cleanup(func() { getSavedSets = oldGet })
	getSavedSets = func(_ context.Context, _ models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo) {
		return database.PagedSavedItems{Items: []models.DBSavedItem{
			{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: "4K"}, PosterSets: []models.DBPosterSetDetail{
				{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "a"}, Images: []models.ImageFile{{ID: "other-edition", Type: "poster"}}}},
			}},
			{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies"}, PosterSets: []models.DBPosterSetDetail{
				{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "a"}, Images: []models.ImageFile{{ID: "p", Type: "poster"}}}},
			}},
		}}, logging.LogErrorInfo{}
	}

	bySet := savedImagesBySet(context.Background(), models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies"})
	if _, ok := bySet["a"]["poster|p"]; !ok || len(bySet["a"]) != 1 {
		t.Errorf("saved images = %+v, want only the item's own edition", bySet)
	}
}
