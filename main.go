package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"qq-custom-face-unpacker-go/internal/db"
	"qq-custom-face-unpacker-go/internal/eif"
	"qq-custom-face-unpacker-go/internal/extractor"
)

func main() {
	inputFile := flag.String("input", "", "Input file path (EIF or CustomFace.db)")
	outputDir := flag.String("output", "", "Output directory path")
	flat := flag.Bool("flat", false, "Extract all files to a single directory without subdirectories")
	use7z := flag.Bool("7z", false, "Use 7-zip for extraction (requires 7z in PATH)")
	flag.Parse()

	// If input is not provided, check positional arguments
	if *inputFile == "" && flag.NArg() > 0 {
		*inputFile = flag.Arg(0)
	}
	if *outputDir == "" && flag.NArg() > 1 {
		*outputDir = flag.Arg(1)
	}

	// Validate input
	if *inputFile == "" {
		printUsage()
		os.Exit(1)
	}

	// Check if input file exists
	if _, err := os.Stat(*inputFile); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: input file does not exist: %s\n", *inputFile)
		os.Exit(1)
	}

	// Set default output directory if not specified
	if *outputDir == "" {
		baseName := strings.TrimSuffix(filepath.Base(*inputFile), filepath.Ext(*inputFile))
		*outputDir = baseName + "_extracted"
	}

	// Detect format
	format := detectFormat(*inputFile)
	if format == "" {
		fmt.Fprintf(os.Stderr, "Error: unsupported file format. Supported formats: .eif, .db\n")
		os.Exit(1)
	}

	// Use 7z extraction if requested
	if *use7z {
		fmt.Printf("Extracting with 7-zip: %s\n", *inputFile)
		
		// First extract to a temp directory
		tempDir := *outputDir + "_temp"
		_, err := extractor.ExtractWith7z(*inputFile, tempDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error extracting with 7z: %v\n", err)
			os.Exit(1)
		}

		// Then process the extracted files
		count, err := extractor.ProcessExtractedFiles(tempDir, *outputDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing extracted files: %v\n", err)
			os.Exit(1)
		}

		// Clean up temp directory
		os.RemoveAll(tempDir)
		
		fmt.Printf("\nDone! Extracted %d stickers to %s\n", count, *outputDir)
		return
	}

	// Use native Go extraction
	var groups []extractor.Group
	var err error

	switch format {
	case "eif":
		fmt.Printf("Parsing EIF file: %s\n", *inputFile)
		eifGroups, parseErr := eif.ParseEIF(*inputFile)
		if parseErr != nil {
			err = parseErr
		} else {
			groups = convertEIFGroups(eifGroups)
		}
	case "db":
		fmt.Printf("Parsing CustomFace.db: %s\n", *inputFile)
		dbGroups, parseErr := db.ParseDB(*inputFile)
		if parseErr != nil {
			err = parseErr
		} else {
			groups = convertDBGroups(dbGroups)
		}
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing file: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nTip: Try using -7z flag for 7-zip extraction\n")
		os.Exit(1)
	}

	if len(groups) == 0 {
		fmt.Println("No stickers found in the input file.")
		os.Exit(0)
	}

	fmt.Printf("Found %d groups with stickers\n", len(groups))

	// Extract
	opts := extractor.ExtractOptions{
		OutputDir: *outputDir,
		Flat:      *flat,
	}

	if err := extractor.Extract(groups, opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting stickers: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "QQ Custom Face Unpacker\n\n")
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  qq-custom-face-unpacker -input <file> -output <dir> [-flat] [-7z]\n")
	fmt.Fprintf(os.Stderr, "  qq-custom-face-unpacker <file> [<dir>]\n\n")
	fmt.Fprintf(os.Stderr, "Supported formats:\n")
	fmt.Fprintf(os.Stderr, "  .eif  - QQ exported sticker pack\n")
	fmt.Fprintf(os.Stderr, "  .db   - CustomFace.db (QQ sticker database)\n\n")
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
}

func detectFormat(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".eif":
		return "eif"
	case ".db":
		return "db"
	default:
		return ""
	}
}

func convertEIFGroups(eifGroups []eif.StickerGroup) []extractor.Group {
	groups := make([]extractor.Group, len(eifGroups))
	for i, g := range eifGroups {
		stickers := make([]extractor.StickerData, len(g.Stickers))
		for j, s := range g.Stickers {
			stickers[j] = extractor.StickerData{
				Name:   s.Name,
				Data:   s.Data,
				Format: s.Format,
			}
		}
		groups[i] = extractor.Group{
			Name:     g.Name,
			Stickers: stickers,
		}
	}
	return groups
}

func convertDBGroups(dbGroups []db.StickerGroup) []extractor.Group {
	groups := make([]extractor.Group, len(dbGroups))
	for i, g := range dbGroups {
		stickers := make([]extractor.StickerData, len(g.Stickers))
		for j, s := range g.Stickers {
			stickers[j] = extractor.StickerData{
				Name:   s.Name,
				Data:   s.Data,
				Format: s.Format,
			}
		}
		groups[i] = extractor.Group{
			Name:     g.Name,
			Stickers: stickers,
		}
	}
	return groups
}
