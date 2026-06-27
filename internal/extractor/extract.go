package extractor

import (
	"fmt"
	"os"
	"path/filepath"
)

// Group represents a group of stickers to extract
type Group struct {
	Name     string
	Stickers []StickerData
}

// StickerData represents a sticker to extract
type StickerData struct {
	Name   string
	Data   []byte
	Format ImageFormat
}

// ExtractOptions contains options for extraction
type ExtractOptions struct {
	OutputDir string
	Flat      bool // If true, don't create subdirectories
}

// Extract extracts stickers to the output directory
func Extract(groups []Group, opts ExtractOptions) error {
	// Create output directory
	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	totalExtracted := 0

	for _, group := range groups {
		groupDir := opts.OutputDir

		// Create group subdirectory unless flat mode
		if !opts.Flat && group.Name != "" {
			groupDir = filepath.Join(opts.OutputDir, sanitizeFilename(group.Name))
			if err := os.MkdirAll(groupDir, 0755); err != nil {
				return fmt.Errorf("failed to create group directory %s: %w", groupDir, err)
			}
		}

		for i, sticker := range group.Stickers {
			ext := GetExtension(sticker.Format)
			if ext == "" {
				continue
			}

			filename := fmt.Sprintf("%03d%s", i+1, ext)
			outputPath := filepath.Join(groupDir, filename)

			if err := os.WriteFile(outputPath, sticker.Data, 0644); err != nil {
				return fmt.Errorf("failed to write file %s: %w", outputPath, err)
			}

			totalExtracted++
			fmt.Printf("Extracted: %s\n", outputPath)
		}
	}

	fmt.Printf("\nTotal extracted: %d stickers\n", totalExtracted)
	return nil
}

// sanitizeFilename removes or replaces characters that are invalid in filenames
func sanitizeFilename(name string) string {
	// Replace invalid characters with underscore
	invalidChars := []byte{'/', '\\', ':', '*', '?', '"', '<', '>', '|'}
	result := []byte(name)
	for i, b := range result {
		for _, invalid := range invalidChars {
			if b == invalid {
				result[i] = '_'
				break
			}
		}
	}
	return string(result)
}
