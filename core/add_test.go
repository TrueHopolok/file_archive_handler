package core_test

import (
	"testing"

	"github.com/TrueHopolok/fah/core"
)

func TestAdd(t *testing.T) {
	const FilesAmount = 100

	compactFlags := map[string]int{
		"fast":    core.CFlagForceFast,
		"auto":    core.CFlagAutomaticCompact,
		"compact": core.CFlagForceCompact,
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
				file := core.CreateOpenFile(t, core.GetTestData(t))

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
