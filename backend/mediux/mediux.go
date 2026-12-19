package mediux

import (
	"aura/config"
	"path"
)

type ImageQuality string

const (
	ImageQualityOriginal  ImageQuality = "original"
	ImageQualityOptimized ImageQuality = "optimized"
	ImageQualityThumb     ImageQuality = "thumb"
)

var ThumbsTempImageFolder string
var OptimizedTempImageFolder string
var FullTempImageFolder string

func init() {
	ThumbsTempImageFolder = path.Join(config.ConfigPath, "temp-images", "mediux", "thumbs")
	OptimizedTempImageFolder = path.Join(config.ConfigPath, "temp-images", "mediux", "optimized")
	FullTempImageFolder = path.Join(config.ConfigPath, "temp-images", "mediux", "full")
}

// SetUser is still needed to read legacy SQLite snapshots.
type SetUser struct {
	Username string `json:"username"`
}
