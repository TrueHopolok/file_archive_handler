package core_test

import (
	"bytes"
	"testing"

	"github.com/TrueHopolok/fah/core"
	"github.com/TrueHopolok/fah/core/byteio"
)

// TestCompact is already tested by other tests via compact flag parameter
// in `core.Archive.Add` and `core.Archive.Delete`. See their respective tests.
func TestCompact(t *testing.T) {
	arch := core.CreateOpenArchive(t)
	defer func() {
		core.CheckCloseError(t, arch.Close())
	}()

	storedNames := make([]string, 0, core.FilesAmountTesting)
	nameToData := make(map[string][]byte)

	for range core.FilesAmountTesting {
		data := core.GetTestData(t)
		file := core.CreateOpenFile(t, data)

		_, err := arch.Add(core.AddEntryOptions{
			FileStream:  file,
			EntryName:   file.Name(),
			FileName:    file.Name(),
			CompactFlag: core.CFlagForceFast,
		})
		if err != nil {
			t.Fatal(err)
		}
		storedNames = append(storedNames, file.Name())
		nameToData[file.Name()] = data

		err = file.Close()
		if err != nil {
			t.Fatal(err)
		}
	}

	err := arch.Compact()
	if err != nil {
		t.Fatal(err)
	}

	for _, entryName := range storedNames {
		writer := &byteio.WriteSeeker{}
		err = arch.Extract(writer, entryName)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(nameToData[entryName], writer.Bytes()) {
			t.Fatalf("stored and extracted results differ\nlen(data)=%d len(extracted)=%d", len(nameToData[entryName]), len(writer.Bytes()))
		}
	}
}
