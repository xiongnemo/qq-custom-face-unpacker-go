package db

import (
	"fmt"

	"qq-custom-face-unpacker-go/internal/cfb"
	"qq-custom-face-unpacker-go/internal/extractor"
)

// StickerGroup represents a group of stickers in CustomFace.db
type StickerGroup struct {
	Name     string
	Stickers []Sticker
}

// Sticker represents a single sticker image
type Sticker struct {
	Name   string
	Data   []byte
	Format extractor.ImageFormat
	Size   int64
}

// ParseDB parses a CustomFace.db file and returns the sticker groups
func ParseDB(path string) ([]StickerGroup, error) {
	reader, err := cfb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open CustomFace.db: %w", err)
	}
	defer reader.Close()

	// Get all first-level storages (groups)
	storages := reader.GetFirstLevelStorages()

	var groups []StickerGroup

	for _, storage := range storages {
		group := StickerGroup{
			Name: storage.Name,
		}

		// Get all streams (stickers) in this storage
		streams := reader.GetStreamsFromStorage(storage)

		for _, stream := range streams {
			// Filter out thumbnails - they are typically small (around 1544 bytes)
			if len(stream.Data) < 1024 {
				continue
			}

			format := extractor.DetectImageFormat(stream.Data)
			if format == extractor.FormatUnknown {
				continue
			}

			sticker := Sticker{
				Name:   stream.Name,
				Data:   stream.Data,
				Format: format,
				Size:   stream.Size,
			}
			group.Stickers = append(group.Stickers, sticker)
		}

		if len(group.Stickers) > 0 {
			groups = append(groups, group)
		}
	}

	return groups, nil
}

// GetOutputFilename generates the output filename for a sticker
func GetOutputFilename(sticker Sticker, index int) string {
	ext := extractor.GetExtension(sticker.Format)
	return fmt.Sprintf("%03d%s", index+1, ext)
}
