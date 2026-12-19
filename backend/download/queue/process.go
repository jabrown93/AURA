package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"aura/models"
	sonarr_radarr "aura/sonarr-radarr"
	"aura/utils"
	"context"
	"fmt"
	"slices"
	"time"
)

// claimNextJob atomically claims the next pending Download Queue Job. Returns
// false if there was no pending job to claim.
func claimNextJob(ctx context.Context) (job database.DownloadQueueJob, found bool) {
	// The worker runs on a bare background context, unlike HTTP handlers, so
	// create a logging context here for the DB calls below to attach to.
	ctx, ld := logging.CreateLoggingContext(ctx, "Download Queue Worker")
	claimAction := ld.AddAction("Claim Next Download Queue Job", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, claimAction)

	job, found, claimErr := database.ClaimNextDownloadQueueJob(ctx, workerID)
	if found && job.Status == "error" {
		// The database retained a damaged job. job_finished removes it from the UI,
		// so refresh the list once after skipping all consecutive damaged jobs.
		for found && job.Status == "error" && claimErr.Message == "" {
			job, found, claimErr = database.ClaimNextDownloadQueueJob(ctx, workerID)
		}
		if jobs, info := database.GetAllDownloadQueueJobs(ctx); info.Message == "" {
			QueueBroadcaster.Publish(QueueEvent{Type: "queue_reordered", Jobs: jobs})
		} else {
			logging.LOGGER.Error().Timestamp().Str("error", info.Message).Msg("Failed to refresh queue after damaged downloads")
		}
	}
	claimAction.Complete()
	if claimErr.Message != "" {
		logging.LOGGER.Error().Timestamp().Str("error", claimErr.Message).Msg("Failed to claim next Download Queue Job")
		ld.Log()
		return job, false
	}
	if !found {
		return job, false
	}

	QueueBroadcaster.Publish(QueueEvent{Type: "job_started", Job: &job})
	return job, true
}

// jobProgress publishes how far a job is
type jobProgress struct {
	progress QueueProgress
}

func newJobProgress(jobID int64, title string, images []models.ImageFile) *jobProgress {
	progress := QueueProgress{JobID: jobID, MediaItemTitle: title, Active: []ProgressImage{}, Images: []ProgressImage{}, Total: len(images)}
	for _, image := range images {
		progress.Images = append(progress.Images, progressImage(image, ImageWaiting))
	}
	return &jobProgress{progress: progress}
}

func progressImage(image models.ImageFile, status string) ProgressImage {
	return ProgressImage{
		ID:            image.ID,
		ImageType:     image.Type,
		SeasonNumber:  image.SeasonNumber,
		EpisodeNumber: image.EpisodeNumber,
		Status:        status,
	}
}

// update adds an image that started, or counts one that finished
func (p *jobProgress) update(update mediaserver.ImageUpdate) {
	status := ImageDownloading
	if !update.Finished {
		p.progress.Active = append(p.progress.Active, progressImage(update.Image, ""))
	} else {
		if i := slices.IndexFunc(p.progress.Active, func(image ProgressImage) bool { return image.ID == update.Image.ID }); i >= 0 {
			p.progress.Active = slices.Delete(p.progress.Active, i, i+1)
		}
		p.progress.Done++
		status = ImageDone
		if update.Failed {
			p.progress.Failed++
			status = ImageFailed
		}
	}
	changed := progressImage(update.Image, status)
	if i := slices.IndexFunc(p.progress.Images, func(image ProgressImage) bool {
		return image.ID == changed.ID && image.ImageType == changed.ImageType
	}); i >= 0 {
		p.progress.Images[i] = changed
	}
	p.publish(&changed)
}

// publish sends the progress, with every image when changed is nil, or only the image that changed
func (p *jobProgress) publish(changed *ProgressImage) {
	progress := p.progress
	progress.Active = slices.Clone(p.progress.Active)
	progress.Images = nil
	progress.Changed = changed
	if changed == nil {
		progress.Images = slices.Clone(p.progress.Images)
	}
	QueueBroadcaster.Publish(QueueEvent{Type: "job_progress", Progress: &progress})
}

// processQueueJob downloads a job's images. When stop ends, the images that haven't started aren't downloaded and the job is removed.
func processQueueJob(ctx, stop context.Context, job database.DownloadQueueJob) {
	ctx, ld := logging.CreateLoggingContext(ctx, "Download Queue Processing")
	subAction := ld.AddAction(fmt.Sprintf("Processing Job %d: %s", job.ID, job.MediaItemTitle), logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, subAction)
	defer ld.Log()
	defer subAction.Complete()

	queueItem := job.Payload

	fileErrors := []string{}
	fileWarnings := []string{}
	appliedImages := []models.ImageFile{}

	finalize := func() {
		status := "success"
		if len(fileErrors) > 0 {
			status = "error"
		} else if len(fileWarnings) > 0 {
			status = "warning"
		}

		_, libraryTitle, _, title := queueItem.QueueEntry()
		message := fmt.Sprintf("%s (%s)", title, libraryTitle)

		finishErr := database.FinishDownloadQueueJob(ctx, job.ID, status, message, fileErrors, fileWarnings)
		if finishErr.Message != "" {
			subAction.AppendWarning(fmt.Sprintf("job_%d", job.ID), "Failed to finalize Download Queue Job")
		}

		finishedJob := job
		finishedJob.Status = status
		finishedJob.ResultMessage = message
		finishedJob.ResultErrors = fileErrors
		finishedJob.ResultWarnings = fileWarnings
		QueueBroadcaster.Publish(QueueEvent{Type: "job_finished", Job: &finishedJob})

		// Clear the job from the queue regardless of outcome. Download History
		// is now the permanent record, so the queue only shows active jobs.
		_ = database.DeleteDownloadQueueJob(ctx, job.ID)
	}

	// The job was removed or the queue was cleared. The images already applied stay applied, but the sets aren't saved.
	stopped := func() {
		_, _, _, title := queueItem.QueueEntry()
		subAction.AppendResult("stopped", "The job was removed from the Download Queue")
		logging.LOGGER.Info().Timestamp().Int64("job_id", job.ID).Str("title", title).Msg("Stopped a Download Queue Job")
		_ = database.DeleteDownloadQueueJob(ctx, job.ID)
		QueueBroadcaster.Publish(QueueEvent{Type: "job_removed", Job: &database.DownloadQueueJob{ID: job.ID}})
	}

	// Only collection images, applied to their media server collection
	if queueItem.IsCollectionOnly() {
		progress := newJobProgress(job.ID, queueItem.CollectionImages.Collection.Title, queueItem.CollectionImages.Images)
		progress.publish(nil)
		errors, wasStopped := applyCollectionImages(ctx, stop, queueItem.CollectionImages, queueItem.Source, progress)
		if wasStopped {
			stopped()
			return
		}
		fileErrors = append(fileErrors, errors...)
		finalize()
		return
	}

	if queueItem.MediaItem.RatingKey == "" || queueItem.MediaItem.Title == "" || queueItem.MediaItem.LibraryTitle == "" || queueItem.MediaItem.TMDB_ID == "" {
		reason := "Media Item missing required fields: ratingKey/title/libraryTitle/tmdbId"
		fileErrors = append(fileErrors, reason)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, reason)
		finalize()
		return
	}

	if len(queueItem.PosterSets) == 0 && !queueItem.HasCollectionImages() {
		reason := "No poster sets found"
		fileWarnings = append(fileWarnings, reason)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, reason)
		finalize()
		return
	}

	mediuxItemInfo, mErr := mediux.GetBaseItemInfoByTMDB_ID(queueItem.MediaItem.TMDB_ID, queueItem.MediaItem.Type)
	if mErr.Message != "" {
		fileWarnings = append(fileWarnings, fmt.Sprintf("MediUX lookup failed: %s", mErr.Message))
	}

	found, mediaErr := mediaserver.GetMediaItemDetails(ctx, &queueItem.MediaItem)
	// Fork: retry with the cache's current rating key, then fall back to Sonarr/Radarr for Kometa.
	found, mediaErr = reresolveStaleRatingKey(ctx, &queueItem.MediaItem, found, mediaErr, subAction)
	if mediaErr.Message != "" || !found {
		if handled, warning := saveViaArrFallback(ctx, queueItem, mediaErr); handled {
			if warning != "" {
				fileWarnings = append(fileWarnings, warning)
			}
			finalize()
			return
		}
		fileErrors = append(fileErrors, mediaErr.Message)
		// Fork: one failure per set, so a media-server outage can be retried instead of dropping the sets.
		for _, set := range retryableFailureSets(queueItem) {
			recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, set, mediaErr.Message)
		}
		finalize()
		return
	}

	// What is saved now, so an image that fails keeps what was saved before
	previousImages := savedImagesBySet(ctx, queueItem.MediaItem)

	// A redownload gets the sets' latest images, as images that failed before weren't saved
	if queueItem.Source == models.SourceRedownload {
		for i, posterSet := range queueItem.PosterSets {
			latest, latestErr := getLatestSet(ctx, posterSet.ID, posterSet.Type, queueItem.MediaItem)
			if latestErr.Message != "" || latest.ID != posterSet.ID {
				fileWarnings = append(fileWarnings, fmt.Sprintf("Couldn't get the latest images of set %s from MediUX, downloading the saved images", posterSet.ID))
				continue
			}
			queueItem.PosterSets[i].PosterSet = latest
		}
	}

	// Images the job downloads, for the progress
	progress := newJobProgress(job.ID, queueItem.MediaItem.Title, jobImages(queueItem))
	progress.publish(nil)

	for i, posterSet := range queueItem.PosterSets {
		if stop.Err() != nil {
			stopped()
			return
		}

		setErrors := []string{}
		setWarnings := []string{}
		imageResults := []models.ImageDownloadResult{}

		if posterSet.ID == "" || posterSet.Type == "" || posterSet.Title == "" {
			setErrors = append(setErrors, "poster set missing required fields: id/type/title")
			fileErrors = append(fileErrors, setErrors...)
			recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, posterSet, setErrors[0])
			SendNotification(
				FileIssues{Errors: setErrors, Warnings: setWarnings},
				queueItem.MediaItem,
				posterSet,
				mediuxItemInfo.TMDB_PosterPath,
				mediuxItemInfo.TMDB_BackdropPath,
				queueItem.Source,
				nil,
			)
			continue
		}

		if !posterSet.SelectedTypes.Poster &&
			!posterSet.SelectedTypes.Backdrop &&
			!posterSet.SelectedTypes.SeasonPoster &&
			!posterSet.SelectedTypes.SpecialSeasonPoster &&
			!posterSet.SelectedTypes.Titlecard {
			setWarnings = append(setWarnings, "poster set has no selected image types")
			fileWarnings = append(fileWarnings, setWarnings...)
			recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, posterSet, setWarnings[0])
			SendNotification(
				FileIssues{Errors: setErrors, Warnings: setWarnings},
				queueItem.MediaItem,
				posterSet,
				mediuxItemInfo.TMDB_PosterPath,
				mediuxItemInfo.TMDB_BackdropPath,
				queueItem.Source,
				nil,
			)
			continue
		}

		images := []models.ImageFile{}
		for idx, image := range models.SortImagesForApply(posterSet.Images) {
			if !models.IsKnownImageType(image.Type) {
				subAction.AppendWarning(fmt.Sprintf("job_%d_image_%d", job.ID, idx), fmt.Sprintf("Image has unrecognized type '%s'", image.Type))
				fileWarnings = append(fileWarnings, fmt.Sprintf("Image '%s' has unrecognized type '%s'", image.Src, image.Type))
				continue
			}
			// Only the selected types, for seasons and episodes the item has
			// Fork: or a missing season/episode pre-staged as a Kometa asset.
			if !models.ImageIsSelected(queueItem.MediaItem, posterSet.SelectedTypes, image) {
				if queueItem.Source == models.SourcePlexRefresh || !PreloadMissingImage(queueItem.MediaItem, posterSet, image) {
					continue
				}
			}
			// Only the images the job updates, when it updates some of the set
			if !posterSet.Downloads(image) {
				continue
			}
			images = append(images, image)
		}

		// Each image is saved as it downloads, so a job that stops keeps the images it applied
		onUpdate := func(update mediaserver.ImageUpdate) {
			progress.update(update)
			if update.Finished && !update.Failed {
				if _, Err := saveDownloadedImage(ctx, queueItem.MediaItem, posterSet.ID, update.Image); Err.Message != "" {
					subAction.AppendWarning(fmt.Sprintf("save_%s", update.Image.ID), Err.Message)
				}
			}
		}
		applyImages := mediaserver.ApplyImages
		if queueItem.Source == models.SourcePlexRefresh {
			// Plex refreshed the item on the main media server, the other media servers still have the images
			applyImages = mediaserver.ApplyImagesToMainMediaServer
		}
		// Fork: missing targets are assets only, never media-server requests.
		if posterSet.ForcePreloadMissing && queueItem.Source != models.SourcePlexRefresh {
			applyImages = func(ctx, stop context.Context, item models.MediaItem, images []models.ImageFile, onUpdate func(mediaserver.ImageUpdate)) ([]mediaserver.ImageResult, models.MediaItem) {
				return mediaserver.ApplyImagesWithKometaPreload(ctx, stop, item, images, posterSet.SelectedTypes, onUpdate)
			}
		}
		results, updatedItem := applyImages(ctx, stop, queueItem.MediaItem, images, onUpdate)
		queueItem.MediaItem = updatedItem

		event := models.NewDownloadEvent(queueItem.MediaItem, posterSet.PosterSet, queueItem.Source, downloadKind(queueItem.Source))
		wasStopped := false
		downloaded := []models.ImageFile{}
		for _, r := range results {
			if r.Stopped {
				wasStopped = true
				continue
			}
			result := models.ImageDownloadResult{
				ImageType:     r.Image.Type,
				SeasonNumber:  r.Image.SeasonNumber,
				EpisodeNumber: r.Image.EpisodeNumber,
				Success:       r.Err.Message == "",
			}
			if r.Err.Message != "" {
				setErrors = append(setErrors, fmt.Sprintf("%s: %s", utils.GetFileDownloadName(queueItem.MediaItem.Title, r.Image), r.Err.Message))
				result.FailureReason = r.Err.Message
			} else {
				downloaded = append(downloaded, r.Image)
			}
			event.AddImage(r.Image, r.Err.Message == "")
			imageResults = append(imageResults, result)
		}
		database.RecordDownloadEvent(ctx, event)
		if wasStopped || stop.Err() != nil {
			stopped()
			return
		}
		appliedImages = append(appliedImages, downloaded...)

		// Only the images that downloaded are saved, so the ones that failed are tried again
		queueItem.PosterSets[i].Images = imagesToSave(posterSet.Images, results, previousImages[posterSet.ID])

		// Per-set notification (success/warning/error)
		SendNotification(
			FileIssues{Errors: setErrors, Warnings: setWarnings},
			queueItem.MediaItem,
			posterSet,
			mediuxItemInfo.TMDB_PosterPath,
			mediuxItemInfo.TMDB_BackdropPath,
			queueItem.Source,
			downloaded,
		)

		recordDownloadHistory(ctx, queueItem.Source, queueItem.MediaItem, posterSet, imageResults, len(setWarnings))

		fileErrors = append(fileErrors, setErrors...)
		fileWarnings = append(fileWarnings, setWarnings...)
	}

	// The collection's own poster and backdrop, applied to the media server collection. They aren't saved.
	if queueItem.HasCollectionImages() {
		errors, wasStopped := applyCollectionImages(ctx, stop, queueItem.CollectionImages, queueItem.Source, progress)
		if wasStopped {
			stopped()
			return
		}
		fileErrors = append(fileErrors, errors...)
	}

	if stop.Err() != nil {
		stopped()
		return
	}

	// Only collection images, there are no sets to save
	if len(queueItem.PosterSets) == 0 {
		finalize()
		return
	}

	// The sets were just downloaded
	for i := range queueItem.PosterSets {
		queueItem.PosterSets[i].LastDownloaded = time.Now()
	}
	upsertErr := database.UpsertSavedItem(ctx, queueItem)
	if upsertErr.Message != "" {
		fileErrors = append(fileErrors, upsertErr.Message)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, upsertErr.Message)
		finalize()
		return
	}

	// The sets this replaces are removed now the new sets are saved
	// Fork: only once the replacement downloaded cleanly, so a failed upgrade keeps the old sets.
	replaceSetIDs := queueItem.ReplaceSetIDs
	if len(fileErrors) > 0 && len(replaceSetIDs) > 0 {
		fileWarnings = append(fileWarnings, "Kept the replaced sets because the new set didn't download cleanly")
		replaceSetIDs = nil
	}
	for _, setID := range replaceSetIDs {
		if slices.ContainsFunc(queueItem.PosterSets, func(set models.DBPosterSetDetail) bool { return set.ID == setID }) {
			continue
		}
		if Err := database.DeletePosterSetForMediaItem(ctx, queueItem.MediaItem.TMDB_ID, queueItem.MediaItem.LibraryTitle, queueItem.MediaItem.Edition, setID); Err.Message != "" {
			fileWarnings = append(fileWarnings, fmt.Sprintf("Failed to remove the replaced set %s: %s", setID, Err.Message))
		}
	}

	finalize()

	// Handle any labels and tags asynchronously
	go func() {
		defer logging.RecoverPanic("Download Queue Labels and Tags")
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Download Queue - Labels and Tags Handling")
		logAction := ld.AddAction("Handle Labels and Tags for Added Item", logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()
		selectedTypes := models.SelectedTypes{}
		for _, posterSet := range queueItem.PosterSets {
			selectedTypes.Poster = selectedTypes.Poster || posterSet.SelectedTypes.Poster
			selectedTypes.Backdrop = selectedTypes.Backdrop || posterSet.SelectedTypes.Backdrop
			selectedTypes.SeasonPoster = selectedTypes.SeasonPoster || posterSet.SelectedTypes.SeasonPoster
			selectedTypes.SpecialSeasonPoster = selectedTypes.SpecialSeasonPoster || posterSet.SelectedTypes.SpecialSeasonPoster
			selectedTypes.Titlecard = selectedTypes.Titlecard || posterSet.SelectedTypes.Titlecard
		}

		if queueItem.Source == models.SourcePlexRefresh {
			selectedTypes = appliedImageTypes(appliedImages)
		}

		mediaserver.AddLabelToMediaItem(ctx, queueItem.MediaItem, selectedTypes)
		sonarr_radarr.HandleTags(ctx, queueItem.MediaItem, selectedTypes)
	}()
}

// applyCollectionImages applies a collection's own images to the media server collection, and returns the errors
func applyCollectionImages(ctx, stop context.Context, images *models.QueuedCollectionImages, source string, progress *jobProgress) (errors []string, stopped bool) {
	collection := images.Collection
	event := models.NewCollectionDownloadEvent(collection, images.Set, source)
	defer func() { database.RecordDownloadEvent(ctx, event) }()
	for _, r := range mediaserver.ApplyCollectionImages(ctx, stop, collection, images.Images, progress.update) {
		if r.Stopped {
			stopped = true
			continue
		}
		if r.Err.Message != "" {
			errors = append(errors, fmt.Sprintf("%s %s: %s", collection.Title, r.Image.Type, r.Err.Message))
		}
		event.AddImage(r.Image, r.Err.Message == "")
	}
	return errors, stopped || stop.Err() != nil
}

// recordDownloadHistory keeps a set's failed download in the history. A set that downloaded without failures clears its earlier ones instead.
func recordDownloadHistory(ctx context.Context, source string, mediaItem models.MediaItem, posterSet models.DBPosterSetDetail, imageResults []models.ImageDownloadResult, warningCount int) {
	succeeded := 0
	failedImages := []models.ImageDownloadResult{}
	for _, r := range imageResults {
		if r.Success {
			succeeded++
		} else {
			failedImages = append(failedImages, r)
		}
	}

	if succeeded == 0 && len(failedImages) == 0 {
		// Nothing was actually attempted for this set (e.g. all images filtered out); skip history.
		return
	}

	// Saved Sets shows the successful downloads, the history only keeps failures
	if len(failedImages) == 0 {
		if deleteErr := database.DeleteDownloadHistoryForSet(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition, posterSet.ID); deleteErr.Message != "" {
			logging.LOGGER.Error().Timestamp().Str("error", deleteErr.Message).Msg("Failed to clear earlier Download History failures")
		}
		return
	}

	entry := database.DownloadHistoryEntry{
		TMDB_ID:         mediaItem.TMDB_ID,
		LibraryTitle:    mediaItem.LibraryTitle,
		Edition:         mediaItem.Edition,
		MediaItemTitle:  mediaItem.Title,
		MediaItemYear:   mediaItem.Year,
		SetID:           posterSet.ID,
		SetTitle:        posterSet.Title,
		SetCreator:      posterSet.UserCreated,
		SelectedTypes:   posterSet.SelectedTypes,
		WarningCount:    warningCount,
		ImagesSucceeded: succeeded,
		ImagesFailed:    len(failedImages),
		FailedImages:    failedImages,
		Source:          source,
	}
	// A job without a source was added by the user with Add to Queue
	if entry.Source == "" {
		entry.Source = models.SourceDownloadQueue
	}

	if insertErr := database.InsertDownloadHistoryEntry(ctx, entry); insertErr.Message != "" {
		logging.LOGGER.Error().Timestamp().Str("error", insertErr.Message).Msg("Failed to insert Download History entry")
	}
}

func recordDownloadHistoryFailure(ctx context.Context, source string, mediaItem models.MediaItem, posterSet models.DBPosterSetDetail, reason string) {
	recordDownloadHistory(ctx, source, mediaItem, posterSet, []models.ImageDownloadResult{
		{FailureReason: reason},
	}, 0)
}

// jobImages is the images a job downloads, in the order they're downloaded, skipping the same sets and images as processQueueJob
func jobImages(queueItem models.DBSavedItem) (images []models.ImageFile) {
	images = []models.ImageFile{}
	for _, posterSet := range queueItem.PosterSets {
		if posterSet.ID == "" || posterSet.Type == "" || posterSet.Title == "" {
			continue
		}
		for _, image := range models.SortImagesForApply(posterSet.Images) {
			if models.IsKnownImageType(image.Type) && models.ImageIsSelected(queueItem.MediaItem, posterSet.SelectedTypes, image) && posterSet.Downloads(image) {
				images = append(images, image)
			}
		}
	}
	if queueItem.HasCollectionImages() {
		images = append(images, queueItem.CollectionImages.Images...)
	}
	return images
}

// countJobImages counts the images a job downloads
func countJobImages(queueItem models.DBSavedItem) int {
	return len(jobImages(queueItem))
}

// downloadKind is what a job from the source counts as in the statistics
func downloadKind(source string) string {
	switch source {
	case models.SourceAutoDownload:
		return models.DownloadKindUpdate
	case models.SourceSonarrWebhook, models.SourcePlexRefresh:
		return models.DownloadKindReapply
	}
	return models.DownloadKindDownload
}

// savedImagesBySet is the images saved for the item now, by set ID and image
func savedImagesBySet(ctx context.Context, item models.MediaItem) map[string]map[string]models.ImageFile {
	bySet := map[string]map[string]models.ImageFile{}
	saved, Err := getSavedSets(ctx, models.DBFilter{ItemTMDB_ID: item.TMDB_ID, ItemLibraryTitle: item.LibraryTitle, ItemsPerPage: -1})
	if Err.Message != "" {
		return bySet
	}
	for _, savedItem := range saved.Items {
		if savedItem.MediaItem.Edition != item.Edition {
			continue
		}
		for _, set := range savedItem.PosterSets {
			images := map[string]models.ImageFile{}
			for _, image := range set.Images {
				images[imageKey(image)] = image
			}
			bySet[set.ID] = images
		}
	}
	return bySet
}

// imagesToSave advances metadata only for successful downloads, keeping previous metadata for everything else.
func imagesToSave(setImages []models.ImageFile, results []mediaserver.ImageResult, previous map[string]models.ImageFile) []models.ImageFile {
	succeeded := map[string]bool{}
	for _, result := range results {
		if result.Err.Message == "" && !result.Stopped {
			succeeded[imageKey(result.Image)] = true
		}
	}
	images := make([]models.ImageFile, 0, len(setImages))
	for _, image := range setImages {
		if succeeded[imageKey(image)] {
			images = append(images, image)
			continue
		}
		if old, ok := previous[imageKey(image)]; ok {
			images = append(images, old)
		}
	}
	return images
}

// appliedImageTypes keeps refresh labels scoped to images that actually reached Plex.
func appliedImageTypes(images []models.ImageFile) (selected models.SelectedTypes) {
	for _, image := range images {
		switch image.Type {
		case "poster":
			selected.Poster = true
		case "backdrop":
			selected.Backdrop = true
		case "season_poster":
			if image.SeasonNumber != nil && *image.SeasonNumber == 0 {
				selected.SpecialSeasonPoster = true
			} else {
				selected.SeasonPoster = true
			}
		case "titlecard":
			selected.Titlecard = true
		}
	}
	return selected
}

func imageKey(image models.ImageFile) string {
	return image.Type + "|" + image.ID
}
