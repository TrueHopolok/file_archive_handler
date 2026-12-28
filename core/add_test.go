package core_test

import (
	"math/rand/v2"
	"testing"

	"github.com/TrueHopolok/fah/core"
)

func TestAdd(t *testing.T) {
	const FilesAmount = 100
	const MaxFileSize = 200_000 // 200 KB
	const MinFileSize = 1_000   // 1 KB

	compactFlags := map[string]int{
		"fast":    core.CFlagForceFast,
		"compact": core.CFlagAutomaticCompact,
		"auto":    core.CFlagForceCompact,
	}

	for name, flag := range compactFlags {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			arch := core.CreateOpenArchive(t)
			defer func() {
				core.CheckCloseError(t, arch.Close())
			}()

			storedNames := make([]string, 0, FilesAmount)

			for range FilesAmount {
				data := make([]byte, rand.Int()%(MaxFileSize-MinFileSize)+MinFileSize)
				for i := range len(data) {
					data[i] = byte(rand.Int() % 256)
				}
				file := core.CreateOpenFile(t, data)

				_, err := arch.Add(core.AddEntryOptions{
					FileStream:  file,
					EntryName:   file.Name(),
					FileName:    file.Name(),
					CompactFlag: flag,
				})
				if err != nil {
					t.Fatal(err)
				}
				storedNames = append(storedNames, file.Name())

				err = file.Close()
				if err != nil {
					t.Fatal(err)
				}

				for _, entryName := range storedNames {
					if !arch.CheckEntryExistence(t, entryName) {
						t.Fatalf("stored entry not found: %s", entryName)
					}
				}
			}
		})
	}
}
