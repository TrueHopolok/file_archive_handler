package core_test

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/TrueHopolok/fah/core"
	"github.com/TrueHopolok/fah/core/byteio"
)

func TestExtract(t *testing.T) {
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
			nameToData := make(map[string][]byte)

			for range FilesAmount {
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
				nameToData[file.Name()] = data

				err = file.Close()
				if err != nil {
					t.Fatal(err)
				}

				// for _, entryName := range storedNames {
				entryName := storedNames[rand.Int()%len(storedNames)]
				writer := &byteio.WriteSeeker{}
				err = arch.Extract(writer, entryName)
				if err != nil {
					t.Log(entryName)
					t.Fatal(err)
				}
				if !bytes.Equal(nameToData[entryName], writer.Bytes()) {
					t.Fatalf("stored and extracted results differ\nlen(data)=%d len(extracted)=%d", len(nameToData[entryName]), len(writer.Bytes()))
				}
				// }
			}
		})
	}
}
