package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func tempStore(t *testing.T) *FileStore {
	t.Helper()
	dir := t.TempDir()
	store, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	return store
}

func TestNewFileStore_CreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "data")
	store, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("expected directory")
	}
	_ = store
}

func TestSaveAndLoad(t *testing.T) {
	store := tempStore(t)

	data := []byte(`{"id":"inc-123","title":"test incident"}`)

	if err := store.Save("incidents", "inc-123", data); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := store.Load("incidents", "inc-123")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if string(got) != string(data) {
		t.Errorf("Load returned %q, want %q", got, data)
	}
}

func TestLoad_NotFound(t *testing.T) {
	store := tempStore(t)

	_, err := store.Load("incidents", "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent key")
	}
}

func TestList_EmptyCollection(t *testing.T) {
	store := tempStore(t)

	keys, err := store.List("empty-collection")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(keys) != 0 {
		t.Errorf("expected 0 keys, got %d", len(keys))
	}
}

func TestList_MultipleItems(t *testing.T) {
	store := tempStore(t)

	for _, key := range []string{"a", "b", "c"} {
		if err := store.Save("col", key, []byte("data-"+key)); err != nil {
			t.Fatalf("Save %s: %v", key, err)
		}
	}

	keys, err := store.List("col")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}

	keySet := map[string]bool{}
	for _, k := range keys {
		keySet[k] = true
	}
	for _, want := range []string{"a", "b", "c"} {
		if !keySet[want] {
			t.Errorf("missing key %q", want)
		}
	}
}

func TestDelete(t *testing.T) {
	store := tempStore(t)

	if err := store.Save("col", "key1", []byte("val")); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := store.Delete("col", "key1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := store.Load("col", "key1")
	if err == nil {
		t.Fatal("expected error after delete")
	}

	keys, _ := store.List("col")
	if len(keys) != 0 {
		t.Errorf("expected 0 keys after delete, got %d", len(keys))
	}
}

func TestDelete_Nonexistent(t *testing.T) {
	store := tempStore(t)

	// Should not error
	if err := store.Delete("col", "nope"); err != nil {
		t.Fatalf("Delete nonexistent: %v", err)
	}
}

func TestSave_OverwritesExistingKey(t *testing.T) {
	store := tempStore(t)

	if err := store.Save("col", "k", []byte("v1")); err != nil {
		t.Fatalf("Save v1: %v", err)
	}
	if err := store.Save("col", "k", []byte("v2")); err != nil {
		t.Fatalf("Save v2: %v", err)
	}

	got, err := store.Load("col", "k")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if string(got) != "v2" {
		t.Errorf("expected v2, got %q", got)
	}
}

func TestSave_MultipleCollections(t *testing.T) {
	store := tempStore(t)

	store.Save("incidents", "a", []byte("inc"))
	store.Save("toil", "b", []byte("toil"))

	keys1, _ := store.List("incidents")
	keys2, _ := store.List("toil")

	if len(keys1) != 1 || keys1[0] != "a" {
		t.Errorf("incidents: got %v", keys1)
	}
	if len(keys2) != 1 || keys2[0] != "b" {
		t.Errorf("toil: got %v", keys2)
	}
}

func TestSanitizeKey(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"simple", "simple"},
		{"with/slash", "with_slash"},
		{"with\\backslash", "with_backslash"},
		{"../etc/passwd", "__etc_passwd"},
		{"", "_"},
		{".", "_"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeKey(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeKey(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot get home dir")
	}

	got := expandHome("~/test")
	want := filepath.Join(home, "test")
	if got != want {
		t.Errorf("expandHome(~/test) = %q, want %q", got, want)
	}

	// Non-tilde path should be unchanged
	got2 := expandHome("/tmp/data")
	if got2 != "/tmp/data" {
		t.Errorf("expandHome(/tmp/data) = %q", got2)
	}
}
