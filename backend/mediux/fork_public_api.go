package mediux

import (
	"aura/logging"
	"aura/models"
	"aura/tmdb"
	"context"
)

func SearchTMDBIDByTVDBID(ctx context.Context, id, kind string) (string, bool, logging.LogErrorInfo) {
	return tmdb.TMDBIDFromTVDBID(ctx, id, kind)
}

// Fork: following and hiding require a new OAuth grant. Legacy tokens cannot be exchanged.
func GetUserFollowingAndHiding(context.Context) ([]models.MediuxUserInfo, logging.LogErrorInfo) {
	return []models.MediuxUserInfo{}, logging.LogErrorInfo{}
}

func ConstructImageUrl(ctx context.Context, id, _ string, q ImageQuality) (string, logging.LogErrorInfo) {
	return ImageURL(ctx, models.ImageFile{ID: id}, q)
}
