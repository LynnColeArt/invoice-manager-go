package storage

// Store is the root interface for persistence.
// In a real implementation, this might manage the DB connection.
type Store interface {
	Close() error
}
