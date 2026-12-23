package index

import (
	"encoding"

	"github.com/TrueHopolok/fah/core/index/mapindex"
)

type FilesIndex interface {
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler

	// List returns a sorted slice of all entries in the index.
	List() (entries []string)

	// Search returns all entries that satisfy the query.
	//
	// Requirement for satisfaction is prefix equality.
	// 	satisfy = entry[:len(query)] == query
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
	// Additionally returns the size of deleted entry for auto compact feature.
	Delete(entry string) (int64, error)
}

func GetCurrentIndex() FilesIndex {
	return &mapindex.MapIndex{}
}
