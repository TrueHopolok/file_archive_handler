package mapindex_test

import (
	"sort"
	"testing"
)

func TestList(t *testing.T) {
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

func TestSearch(t *testing.T) {
	//
}

func TestExtract(t *testing.T) {
	//
}

func TestAdd(t *testing.T) {
	//
}

func TestDelete(t *testing.T) {
	//
}
