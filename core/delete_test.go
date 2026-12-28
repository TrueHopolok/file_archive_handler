package core_test

import (
	"testing"

	"github.com/TrueHopolok/fah/core"
)

func TestDelete(t *testing.T) {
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
				data := core.GetTestData(t)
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
			}

			for i := range core.FilesAmountTesting {
				_, err := arch.Delete(core.DeleteEntryOptions{
					EntryName:   storedNames[i],
					CompactFlag: flag,
				})
				if err != nil {
					t.Fatal(err)
				}

				for j := range core.FilesAmountTesting {
					exist := arch.CheckEntryExistence(t, storedNames[j])
					// if j >= i then it should be deleted
					// else it should exist
					if exist != (i < j) {
						t.Fatalf("file either exist while shouldn't or is not found whilst should be\nexist=%v\npos=%v", exist, i < j)
					}
				}
			}
		})
	}
}
