package mapindex_test

import (
	"math/rand"
	"sort"
	"testing"
)

var (
	// existing entries taken from `data_test.go`
	realEntries = []string{
		".txt",
		"file.txt",
		"/abc/",
		"/abc/file.bin",
	}

	// non-existing entries checked in `data_test.go`
	fakeEntries = []string{
		"-.txt",
		"file.txt ",
		"//",
		"/abc/file.bun",
	}
)

func TestList(t *testing.T) {
	// Manual collection of all entries, since it is map
	want := make([]string, 0)
	for entry := range TestData {
		want = append(want, entry)
	}
	sort.Strings(want)

	got := TestData.List()
	if len(want) != len(got) {
		t.Fatal("lengths differ")
	}

	for i := range want {
		if want[i] != got[i] {
			t.Fatal("contents differ")
		}
	}
}

// Currently it repeats the `TestExtract`
func TestSearch(t *testing.T) {
	for _, entry := range realEntries {
		got := TestData.Search(entry)
		if len(got) < 1 {
			t.Fatalf("did not found real entry or found too many\nwant: %s\n got: %v", entry, got[:min(len(got), 10)])
		}
	}

	for _, entry := range fakeEntries {
		got := TestData.Search(entry)
		if len(got) > 0 {
			t.Fatalf("found fake entry or entries\nwant: %s\n got: %v", entry, got[:min(len(got), 10)])
		}
	}
}

func TestExtract(t *testing.T) {
	for _, entry := range realEntries {
		_, _, found := TestData.Extract(entry)
		if !found {
			t.Fatalf("did not found real entry: %s", entry)
		}
	}

	for _, entry := range fakeEntries {
		_, _, found := TestData.Extract(entry)
		if found {
			t.Fatalf("found fake entry: %s", entry)
		}
	}
}

func TestExist(t *testing.T) {
	for _, entry := range realEntries {
		found := TestData.Exist(entry)
		if !found {
			t.Fatalf("did not found real entry: %s", entry)
		}
	}

	for _, entry := range fakeEntries {
		found := TestData.Exist(entry)
		if found {
			t.Fatalf("found fake entry: %s", entry)
		}
	}
}

// Also checks `MapIndex.Extract` method by checking inserted and received results
func TestAdd(t *testing.T) {
	for _, entry := range fakeEntries {
		_, _, found := TestData.Extract(entry)
		if found {
			t.Fatalf("found fake entry: %s", entry)
		}
		wantPos := rand.Int63()
		wantSize := rand.Int63()
		err := TestData.Add(entry, wantPos, wantSize)
		if err != nil {
			t.Fatalf("insertion error: %s", err)
		}

		gotPos, gotSize, found := TestData.Extract(entry)
		if !found {
			t.Fatalf("did not found real entry: %s", entry)
		}
		if gotPos != wantPos || gotSize != wantSize {
			t.Fatalf("inserted and extracted values differ\nwant:  pos=%d  size=%d\n got: pos=%d  size=%d",
				wantPos,
				wantSize,
				gotPos,
				gotSize,
			)
		}
	}
}

func TestDelete(t *testing.T) {
	for _, entry := range realEntries {
		_, _, found := TestData.Extract(entry)
		if !found {
			t.Fatalf("did not found real entry: %s", entry)
		}

		_, err := TestData.Delete(entry)
		if err != nil {
			t.Fatalf("deletion error: %s", err)
		}

		_, _, found = TestData.Extract(entry)
		if found {
			t.Fatalf("found fake entry: %s", entry)
		}
	}
}
