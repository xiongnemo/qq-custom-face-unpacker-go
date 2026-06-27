package cfb

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/abemedia/go-cfb"
)

// Entry represents a single entry in a CFB file
type Entry struct {
	Name  string
	Path  string
	IsDir bool
	Size  int64
	Data  []byte
}

// Reader wraps go-cfb to provide a simpler interface
type Reader struct {
	file    *os.File
	reader  *cfb.Reader
}

// Open opens a CFB file and returns a Reader
func Open(path string) (*Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	reader, err := cfb.NewReader(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("failed to parse CFB: %w", err)
	}

	return &Reader{
		file:   f,
		reader: reader,
	}, nil
}

// Close closes the underlying file
func (r *Reader) Close() error {
	return r.file.Close()
}

// GetRootStorage returns the root storage
func (r *Reader) GetRootStorage() *cfb.Storage {
	return r.reader.Storage
}

// GetFirstLevelStorages returns all storage entries at the first level (direct children of root)
func (r *Reader) GetFirstLevelStorages() []*cfb.Storage {
	var storages []*cfb.Storage

	for _, entry := range r.reader.Entries {
		if storage, ok := entry.(*cfb.Storage); ok {
			storages = append(storages, storage)
		}
	}

	return storages
}

// GetStreamsFromStorage returns all stream entries within a specific storage
func (r *Reader) GetStreamsFromStorage(storage *cfb.Storage) []*StreamData {
	var streams []*StreamData

	for _, entry := range storage.Entries {
		if stream, ok := entry.(*cfb.Stream); ok {
			// Read stream content
			buf := &bytes.Buffer{}
			reader := stream.Open()
			io.Copy(buf, reader)

			streams = append(streams, &StreamData{
				Name: stream.Name,
				Size: stream.Size,
				Data: buf.Bytes(),
			})
		}
	}

	return streams
}

// StreamData represents a stream with its content
type StreamData struct {
	Name string
	Size int64
	Data []byte
}
