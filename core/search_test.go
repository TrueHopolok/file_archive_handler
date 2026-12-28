package core_test

import (
	"slices"
	"testing"

	"github.com/TrueHopolok/fah/core"
)

func TestSearch(t *testing.T) {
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

			storedNames := make([]string, 0, core.FilesAmountTesting)

			for range core.FilesAmountTesting {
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
					list, err := arch.Search(entryName)
					if err != nil {
						t.Fatal(err)
					}
					if !slices.Contains(list, entryName) {
						t.Fatal("given list do not contain an entry")
					}
				}
			}
		})
	}
}
