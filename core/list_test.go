package core_test

import (
	"slices"
	"sort"
	"testing"

	"github.com/TrueHopolok/fah/core"
)

func TestList(t *testing.T) {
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

				sort.Strings(storedNames)
				list, err := arch.List()
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(storedNames, list) {
					t.Fatalf("mismatch;\nstored=%v\n  list=%v", storedNames, list)
				}
			}
		})
	}
}
