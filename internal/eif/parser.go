package eif

import (
	"fmt"

	"qq-custom-face-unpacker-go/internal/cfb"
	"qq-custom-face-unpacker-go/internal/extractor"
)

// StickerGroup represents a group of stickers in an EIF file
type StickerGroup struct {
	Name     string
	Stickers []Sticker
}

// Sticker represents a single sticker image
type Sticker struct {
	Name   string
	Data   []byte
	Format extractor.ImageFormat
}

// ParseEIF parses an EIF file and returns the sticker groups
func ParseEIF(path string) ([]StickerGroup, error) {
	reader, err := cfb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open EIF file: %w", err)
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
			format := extractor.DetectImageFormat(stream.Data)
			if format == extractor.FormatUnknown {
				continue
			}

			sticker := Sticker{
				Name:   stream.Name,
				Data:   stream.Data,
				Format: format,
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
