package mapindex

import (
	"errors"
	"maps"
	"slices"
	"sort"
)

type MapIndexEntry struct {
	Pos  int64
	Size int64
}

type MapIndex map[string]MapIndexEntry

func (i *MapIndex) List() []string {
	entries := slices.Collect(maps.Keys(*i))
	sort.Strings(entries)
	return entries
}

func (i *MapIndex) Search(query string) []string {
	entries := i.List()
	qLen := len(query)
	if qLen == 0 {
		return entries
	}

	result := []string{}
	for _, entry := range entries {
		if len(entry) < qLen {
			continue
		}
		if query == entry[:qLen] {
			result = append(result, entry)
		}
	}
	return result
}

func (i *MapIndex) Extract(entry string) (int64, int64, bool) {
	val, exist := (*i)[entry]
	return val.Pos, val.Size, exist
}

func (i *MapIndex) Exist(entry string) bool {
	_, exist := (*i)[entry]
	return exist
}

func (i *MapIndex) Add(entry string, pos int64, size int64) error {
	if _, found := (*i)[entry]; found {
		return errors.New("MapIndex.Add(): entry in the map index already exists")
	}
	(*i)[entry] = MapIndexEntry{
		Pos:  pos,
		Size: size,
	}
	return nil
}

func (i *MapIndex) Delete(entry string) (int64, error) {
	val, found := (*i)[entry]
	if !found {
		return 0, errors.New("MapIndex.Delete(): entry in the map index does not exist")
	}
	delete((*i), entry)
	return val.Size, nil
}
