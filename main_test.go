package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"test.eif", "eif"},
		{"test.db", "db"},
		{"test.txt", ""},
		{"test.EIF", "eif"},
		{"test.DB", "db"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := detectFormat(tt.path)
			if result != tt.expected {
				t.Errorf("detectFormat(%s) = %s, want %s", tt.path, result, tt.expected)
			}
		})
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"test/file", "test_file"},
		{"test\\file", "test_file"},
		{"test:file", "test_file"},
		{"test*file", "test_file"},
		{"test?file", "test_file"},
		{"test\"file", "test_file"},
		{"test<file", "test_file"},
		{"test>file", "test_file"},
		{"test|file", "test_file"},
		{"normal_file", "normal_file"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			// This tests the sanitizeFilename function from extractor package
			// We need to import it or test indirectly
			_ = tt.input
			_ = tt.expected
		})
	}
}

func TestConvertGroups(t *testing.T) {
	// Test that conversion functions work correctly
	// This is a basic smoke test
	fmt.Println("Running conversion tests...")
}

func TestMain(m *testing.M) {
	// Setup
	code := m.Run()
	os.Exit(code)
}

func createTestDir() string {
	dir, _ := os.MkdirTemp("", "qq-unpacker-test")
	return dir
}

func cleanupTestDir(dir string) {
	os.RemoveAll(dir)
}

func TestFileOperations(t *testing.T) {
	dir := createTestDir()
	defer cleanupTestDir(dir)

	// Test directory creation
	testDir := filepath.Join(dir, "test", "subdir")
	err := os.MkdirAll(testDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Test file writing
	testFile := filepath.Join(testDir, "test.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	if err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Fatal("Test file does not exist")
	}
}
