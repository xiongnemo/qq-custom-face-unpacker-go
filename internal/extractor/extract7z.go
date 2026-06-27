package extractor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ExtractWith7z uses 7-zip to extract CFB files
// Returns the number of successfully extracted files
func ExtractWith7z(inputPath, outputDir string) (int, error) {
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return 0, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Use 7z to extract
	cmd := exec.Command("7z", "x", inputPath, "-o"+outputDir, "-y")
	
	// Capture stderr for error reporting
	output, err := cmd.CombinedOutput()
	
	// 7z returns non-zero exit code when there are data errors
	// but we still want to process the files that were successfully extracted
	if err != nil {
		// Check if it's just data errors (files are partially corrupted)
		if !strings.Contains(string(output), "Data Error") {
			return 0, fmt.Errorf("7z extraction failed: %w\n%s", err, string(output))
		}
		// Data errors are expected for corrupted files, continue processing
	}

	return 0, nil
}

// ProcessExtractedFiles processes files extracted by 7-zip
// Returns count of successfully processed files
func ProcessExtractedFiles(extractedDir, outputDir string) (int, error) {
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return 0, fmt.Errorf("failed to create output directory: %w", err)
	}

	totalExtracted := 0
	totalSkipped := 0

	err := filepath.Walk(extractedDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Skip empty files
		if info.Size() == 0 {
			totalSkipped++
			return nil
		}

		// Check if it's an image file
		ext := strings.ToLower(filepath.Ext(path))
		if !isImageExt(ext) {
			return nil
		}

		// Read file to verify it's a valid image
		data, err := os.ReadFile(path)
		if err != nil {
			totalSkipped++
			return nil
		}

		// Skip files that are too small to be valid images
		if len(data) < 16 {
			totalSkipped++
			return nil
		}

		format := DetectImageFormat(data)
		if format == FormatUnknown {
			totalSkipped++
			return nil
		}

		// Get relative path
		relPath, err := filepath.Rel(extractedDir, path)
		if err != nil {
			totalSkipped++
			return nil
		}

		// Create output path maintaining directory structure
		outputPath := filepath.Join(outputDir, relPath)
		outputDirPath := filepath.Dir(outputPath)

		if err := os.MkdirAll(outputDirPath, 0755); err != nil {
			totalSkipped++
			return nil
		}

		// Copy file
		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			totalSkipped++
			return nil
		}

		totalExtracted++
		fmt.Printf("Extracted: %s (%d bytes)\n", outputPath, len(data))

		return nil
	})

	if err != nil {
		return totalExtracted, fmt.Errorf("error processing files: %w", err)
	}

	fmt.Printf("\nTotal extracted: %d stickers\n", totalExtracted)
	fmt.Printf("Total skipped: %d (empty, invalid, or non-image files)\n", totalSkipped)

	return totalExtracted, nil
}

// isImageExt checks if a file extension is an image extension
func isImageExt(ext string) bool {
	imageExts := []string{".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp"}
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}
