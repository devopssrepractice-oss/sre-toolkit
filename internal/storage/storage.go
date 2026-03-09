package storage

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
