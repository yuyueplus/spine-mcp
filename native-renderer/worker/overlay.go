package worker

import (
	"errors"
	"math"
	"strings"
)

// VideoOverlay preserves a complete local performance on the output frame
// clock. A lossless greyscale mask supplies alpha; source audio is not mapped.
type VideoOverlay struct {
	File       string  `json:"file"`
	Mask       string  `json:"mask"`
	SourceFPS  float64 `json:"sourceFps"`
	Frames     int     `json:"frames"`
	CropX      int     `json:"cropX"`
	CropY      int     `json:"cropY"`
	CropWidth  int     `json:"cropWidth"`
	CropHeight int     `json:"cropHeight"`
	X          int     `json:"x"`
	Y          int     `json:"y"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
}

func (v VideoOverlay) validate(c Config) error {
	for _, file := range []string{v.File, v.Mask} {
		if file == "" || strings.Contains(file, "://") || strings.HasPrefix(file, "pipe:") {
			return errors.New("video foreground requires explicit local video and mask files")
		}
	}
	if math.IsNaN(v.SourceFPS) || math.IsInf(v.SourceFPS, 0) || math.Abs(v.SourceFPS-c.FPS) > 1e-7 || v.Frames < 1 || c.Frames < 1 || c.Frames > v.Frames {
		return errors.New("foreground frames and FPS must cover the finite output timeline")
	}
	if v.CropX < 0 || v.CropY < 0 || v.CropWidth < 2 || v.CropHeight < 2 || v.CropX+v.CropWidth > 8192 || v.CropY+v.CropHeight > 8192 || v.Width < 2 || v.Width > 4096 || v.Height < 2 || v.Height > 4096 || v.X < -8192 || v.X > 8192 || v.Y < -8192 || v.Y > 8192 {
		return errors.New("invalid foreground crop or placement")
	}
	return nil
}
