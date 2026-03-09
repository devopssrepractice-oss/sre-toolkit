package storage

import "fmt"

// Store defines the interface for persisting toolkit data.
type Store interface {
	// Save persists data under the given collection and key.
	Save(collection, key string, data []byte) error

	// Load retrieves data by collection and key.
	Load(collection, key string) ([]byte, error)

	// List returns all keys in a collection.
	List(collection string) ([]string, error)

	// Delete removes data by collection and key.
	Delete(collection, key string) error
}

// NewStore creates a Store based on the given type and configuration.
// Supported types: "file" (default), "postgres".
func NewStore(storeType, path, dsn string) (Store, error) {
	switch storeType {
	case "", "file":
		return NewFileStore(path)
	case "postgres":
		return NewPostgresStore(dsn)
	default:
		return nil, fmt.Errorf("unsupported storage type: %q (supported: file, postgres)", storeType)
	}
}
