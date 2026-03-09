//go:build integration

package storage

import (
	"os"
	"testing"
)

func TestPostgresStore(t *testing.T) {
	dsn := os.Getenv("SRE_TOOLKIT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("SRE_TOOLKIT_TEST_POSTGRES_DSN not set")
	}

	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("NewPostgresStore: %v", err)
	}
	defer store.Close()

	const collection = "test_collection"
	const key = "test_key"
	data := []byte(`{"name":"test","value":42}`)

	// Save
	if err := store.Save(collection, key, data); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Load
	got, err := store.Load(collection, key)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if string(got) != string(data) {
		t.Errorf("Load = %s, want %s", got, data)
	}

	// List
	keys, err := store.List(collection)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(keys) == 0 || keys[0] != key {
		t.Errorf("List = %v, want [%s]", keys, key)
	}

	// Update (upsert)
	updated := []byte(`{"name":"test","value":99}`)
	if err := store.Save(collection, key, updated); err != nil {
		t.Fatalf("Save (upsert): %v", err)
	}
	got, err = store.Load(collection, key)
	if err != nil {
		t.Fatalf("Load after upsert: %v", err)
	}
	if string(got) != string(updated) {
		t.Errorf("Load after upsert = %s, want %s", got, updated)
	}

	// Delete
	if err := store.Delete(collection, key); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	// Load after delete should fail
	_, err = store.Load(collection, key)
	if err == nil {
		t.Error("Load after Delete should fail")
	}
}
