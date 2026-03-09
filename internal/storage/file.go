package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FileStore implements Store using the local filesystem.
type FileStore struct {
	basePath string
}

// safeNamePattern restricts collection names and keys to safe characters.
var safeNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

// sanitizeCollection validates and sanitizes a collection name to prevent path traversal.
func sanitizeCollection(collection string) (string, error) {
	if collection == "" {
		return "", fmt.Errorf("collection name cannot be empty")
	}
	if !safeNamePattern.MatchString(collection) {
		return "", fmt.Errorf("invalid collection name %q: must be alphanumeric with hyphens, underscores, or dots", collection)
	}
	if strings.Contains(collection, "..") {
		return "", fmt.Errorf("invalid collection name %q: must not contain '..'", collection)
	}
	return collection, nil
}

// NewFileStore creates a file-based store at the given path.
// Supports ~ for home directory expansion.
func NewFileStore(basePath string) (*FileStore, error) {
	path := expandHome(basePath)

	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, fmt.Errorf("creating storage directory: %w", err)
	}

	return &FileStore{basePath: path}, nil
}

func (s *FileStore) Save(collection, key string, data []byte) error {
	col, err := sanitizeCollection(collection)
	if err != nil {
		return err
	}
	dir := filepath.Join(s.basePath, col)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating collection directory: %w", err)
	}

	file := filepath.Join(dir, sanitizeKey(key)+".json")
	return os.WriteFile(file, data, 0600)
}

func (s *FileStore) Load(collection, key string) ([]byte, error) {
	col, err := sanitizeCollection(collection)
	if err != nil {
		return nil, err
	}
	file := filepath.Join(s.basePath, col, sanitizeKey(key)+".json")
	data, err := os.ReadFile(file) // #nosec G304 -- path built from sanitized collection and key
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("not found: %s/%s", collection, key)
		}
		return nil, err
	}
	return data, nil
}

func (s *FileStore) List(collection string) ([]string, error) {
	col, err := sanitizeCollection(collection)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(s.basePath, col)

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var keys []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			keys = append(keys, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	return keys, nil
}

func (s *FileStore) Delete(collection, key string) error {
	col, err := sanitizeCollection(collection)
	if err != nil {
		return err
	}
	file := filepath.Join(s.basePath, col, sanitizeKey(key)+".json")
	err = os.Remove(file)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}

// sanitizeKey ensures the key is safe for use as a filename.
func sanitizeKey(key string) string {
	// Replace path separators and other unsafe characters
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		"..", "_",
		"\x00", "",
	)
	sanitized := replacer.Replace(key)
	sanitized = filepath.Base(sanitized)
	if sanitized == "." || sanitized == "" {
		return "_"
	}
	return sanitized
}
