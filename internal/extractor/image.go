package extractor

import "bytes"

// ImageFormat represents an image file format
type ImageFormat string

const (
	FormatGIF  ImageFormat = "gif"
	FormatPNG  ImageFormat = "png"
	FormatJPG  ImageFormat = "jpg"
	FormatBMP  ImageFormat = "bmp"
	FormatWEBP ImageFormat = "webp"
	FormatUnknown ImageFormat = ""
)

// DetectImageFormat detects the image format from the first bytes of data
func DetectImageFormat(data []byte) ImageFormat {
	if len(data) < 4 {
		return FormatUnknown
	}

	// GIF: 47 49 46 38 (GIF8)
	if bytes.HasPrefix(data, []byte{0x47, 0x49, 0x46, 0x38}) {
		return FormatGIF
	}

	// PNG: 89 50 4E 47 0D 0A 1A 0A
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return FormatPNG
	}

	// JPG: FF D8 FF
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return FormatJPG
	}

	// BMP: 42 4D (BM)
	if bytes.HasPrefix(data, []byte{0x42, 0x4D}) {
		return FormatBMP
	}

	// WEBP: RIFF....WEBP
	if len(data) >= 12 &&
		bytes.HasPrefix(data, []byte{0x52, 0x49, 0x46, 0x46}) &&
		bytes.HasPrefix(data[8:12], []byte{0x57, 0x45, 0x42, 0x50}) {
		return FormatWEBP
	}

	return FormatUnknown
}

// GetExtension returns the file extension for an image format
func GetExtension(format ImageFormat) string {
	switch format {
	case FormatGIF:
		return ".gif"
	case FormatPNG:
		return ".png"
	case FormatJPG:
		return ".jpg"
	case FormatBMP:
		return ".bmp"
	case FormatWEBP:
		return ".webp"
	default:
		return ""
	}
}

// IsImage checks if the data is a recognized image format
func IsImage(data []byte) bool {
	return DetectImageFormat(data) != FormatUnknown
}
