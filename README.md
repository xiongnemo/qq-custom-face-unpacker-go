# QQ Custom Face Unpacker (Go)

A tool to extract stickers from QQ's EIF and CustomFace.db files.

## Supported Formats

- **EIF (.eif)** - QQ exported sticker pack
- **CustomFace.db (.db)** - QQ sticker database

## Installation

```bash
go build -o qq-custom-face-unpacker.exe .
```

## Usage

```bash
# Using 7-zip extraction (recommended for large files)
./qq-custom-face-unpacker -input <file> -output <dir> -7z

# Positional arguments
./qq-custom-face-unpacker <file> [<dir>] -7z
```

## Options

- `-input` - Input file path (EIF or CustomFace.db)
- `-output` - Output directory path (default: `<input>_extracted`)
- `-flat` - Extract all files to a single directory without subdirectories
- `-7z` - Use 7-zip for extraction (requires 7z in PATH)

## How It Works

Both EIF and CustomFace.db files use Microsoft's Compound File Binary Format (CFBF/OLE2). The tool:

1. Uses 7-zip to extract the CFBF structure
2. Filters out empty files and invalid images
3. Validates image formats (PNG, JPG, GIF, BMP, WEBP) by examining file headers
4. Preserves the group directory structure

## Output Structure

```
output/
├── 0/
│   ├── image1.png
│   └── image2.gif
├── 1/
│   └── ...
├── 2/
│   └── ...
└── ...
```

## Technical Details

### File Format

Both EIF and CustomFace.db are CFBF files with:
- **Root Entry** - Top-level container
- **Numeric directories** - Directories representing sticker groups (0, 1, 2, ...)
- **Streams** - Individual sticker images with encoded filenames

### Image Detection

Images are identified by their magic bytes:
- PNG: `89 50 4E 47 0D 0A 1A 0A`
- JPG: `FF D8 FF`
- GIF: `47 49 46 38` (GIF8)
- BMP: `42 4D` (BM)
- WEBP: `RIFF....WEBP`

### Filtering

The tool filters out:
- Empty files (0 bytes)
- Files smaller than 16 bytes
- Files with invalid image headers
- Non-image file extensions

## Example Output

```
Extracting with 7-zip: 我的收藏.eif
Extracted: output\1\$2[P0YLA)CH(QWK9`KT_TKI.png (15994 bytes)
Extracted: output\1\$3OXD4928RNY36BDQ5)NBYT.jpg (16271 bytes)
...

Total extracted: 1965 stickers
Total skipped: 51529 (empty, invalid, or non-image files)

Done! Extracted 1965 stickers to ./output
```

## Dependencies

- 7-zip (required) - Must be in PATH

## Notes

- Some files in the QQ database may be corrupted or have data errors
- The tool extracts all valid images, skipping corrupted ones
- Filename encoding is preserved as-is from the original files
- Group directories are numeric (0, 1, 2, ...) corresponding to QQ's internal group IDs

## License

MIT
