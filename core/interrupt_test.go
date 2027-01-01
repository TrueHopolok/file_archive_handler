package core

import (
	"slices"
	"sort"
	"testing"
)

func TestInterrupt(t *testing.T) {
	arch := CreateOpenArchive(t)
	archName := arch.file.Name()
	defer func() {
		CheckCloseError(t, arch.Close())
	}()

	var storedNames []string
	for range FilesAmountTesting {
		file := CreateOpenFile(t, GetTestData(t))
		name := file.Name()
		_, err := arch.Add(AddEntryOptions{
			FileStream:  file,
			EntryName:   name,
			FileName:    name,
			CompactFlag: CFlagAutomaticCompact,
		})
		if err != nil {
			t.Fatal(err)
		}
		err = file.Close()
		if err != nil {
			t.Fatal(err)
		}
		storedNames = append(storedNames, name)
	}
	sort.Strings(storedNames)

	// Save old header
	header := make([]byte, len(emptyHeader))
	_, err := arch.file.ReadAt(header, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Add some file
	file := CreateOpenFile(t, GetTestData(t))
	name := file.Name()
	_, err = arch.Add(AddEntryOptions{
		FileStream:  file,
		EntryName:   name,
		FileName:    name,
		CompactFlag: CFlagForceFast,
	})
	if err != nil {
		t.Fatal(err)
	}
	err = file.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Delete some file
	_, err = arch.Delete(DeleteEntryOptions{
		EntryName:   storedNames[0],
		CompactFlag: CFlagForceFast,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Write old header and reopen archive
	_, err = arch.file.WriteAt(header, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = arch.Close()
	if err != nil {
		t.Fatal(err)
	}
	arch, err = Open(archName)
	if err != nil {
		t.Fatal(err)
	}

	// Check that previous version survived
	list, err := arch.List()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(storedNames, list) {
		t.Fatal("lists differ")
	}
}
