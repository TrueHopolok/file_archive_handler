package index

import "encoding"

type FilesIndex interface {
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler

	// List returns a sorted slice of all entries in the index.
	List() (entries []string)

	// Search returns all entries that satisfy the query.
	//
	// Query should satisfy single entry search.
	// Other requirements are depend on index used.
	//
	// NOTE: Currently method is ignored, due to different indexes
	// having different implementations and usages.
	Search(query string) (entries []string)

	// Extract works similarly to Search, but
	// returns position and size of a given entry.
	// If not found returns both arguments as zero and a false boolean.
	Extract(entry string) (pos int64, size int64, found bool)

	// Exist returns whether or not given entry exist in the index.
	Exist(entry string) bool

	// Add inserts new entry into the index with given pos and size.
	//
	// Returns an error if something went wrong or such entry already exists.
	Add(entry string, pos int64, size int64) error

	// Delete removes entry from the index.
	//
	// Returns an error if something went wrong or such entry does not exist.
	Delete(entry string) error
}
