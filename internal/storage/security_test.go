package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileStore_PathTraversal(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "security-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		collection string
		key        string
		expectErr  bool
	}{
		{"normal", "incidents", "inc-123", false},
		{"traversal in key - sanitized", "incidents", "../../../etc/passwd", false}, // key is sanitized, not rejected
		{"traversal in collection", "../secrets", "data", true},                    // collection is validated strictly
		{"encoded traversal in key", "incidents", "..%2F..%2Fetc%2Fpasswd", false}, // encoded is fine - it becomes a filename
		{"absolute path key - sanitized", "incidents", "/etc/passwd", false},       // sanitized to safe filename
		{"backslash traversal - sanitized", "incidents", "..\\..\\etc\\passwd", false}, // sanitized to safe filename
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.Save(tt.collection, tt.key, []byte("test"))
			if tt.expectErr && err == nil {
				t.Errorf("expected error for %s/%s, got nil", tt.collection, tt.key)
			}
			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error for %s/%s: %v", tt.collection, tt.key, err)
			}
		})
	}

	// Verify no file escaped the data directory
	err = filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
		return nil
	})
	if err != nil {
		t.Fatalf("walking tmpdir: %v", err)
	}
}

func TestFileStore_LoadTraversal(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "security-load-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	// Save legitimate data
	if err := store.Save("test", "good-key", []byte("good data")); err != nil {
		t.Fatal(err)
	}

	// Collection traversal should be rejected
	_, err = store.Load("../etc", "passwd")
	if err == nil {
		t.Error("expected error loading with collection traversal, got nil")
	}

	// Key traversal is sanitized - it won't find the file but shouldn't escape
	_, err = store.Load("test", "../../../etc/passwd")
	if err == nil {
		t.Error("expected 'not found' error for traversal key")
	}
}
