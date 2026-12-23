package create

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/TrueHopolok/fah/cli/cmdutil"
	"github.com/TrueHopolok/fah/core"
)

const DefaultArchiveFileExtension = "fah"

type CreateCommand struct{}

func (c CreateCommand) Name() string {
	return "create"
}

func (c CreateCommand) Aliases() []string {
	return []string{
		"create",
		"init",
	}
}

func (c CreateCommand) ArgsAmount() int {
	return 1
}

func (c CreateCommand) Brief() string {
	return "creates a new empty archive"
}

func (c CreateCommand) Usage() string {
	return "<archive>"
}

func (c CreateCommand) Description() string {
	return `Given the archive path, create a new file.
Fills it with default metadata. For it it be used by the system later.`
}

func (c CreateCommand) Execute() {
	logger := slog.With("cmd", os.Args[1])

	if !cmdutil.AssertMinimumOSArgsAmount(logger, c) {
		return
	}
	args := os.Args[2:]
	if !cmdutil.AssertArgsAmount(logger, c, args) {
		return
	}

	filePath := args[0]
	fileParts := strings.Split(filePath, ".")
	if partsCount := len(fileParts); fileParts[partsCount-1] != DefaultArchiveFileExtension {
		filePath = filePath + "." + DefaultArchiveFileExtension
	}

	if cmdutil.CheckFileCreate(logger, "archive", core.Create(filePath)) {
		return
	}
	fmt.Printf("Successfully created archive: %s", filePath)
}
