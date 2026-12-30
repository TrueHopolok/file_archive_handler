package cmdutil

import (
	"fmt"
	"log/slog"
	"os"
)

// no log
func FailArgsAmount() {
	const InvalidArgsAmountText = `fah %s: invalid args amount
Run "fah help %s" for usage.`
	fmt.Printf(InvalidArgsAmountText, os.Args[1], os.Args[1])
	os.Exit(1)
}

// no log
func FailUnknownCommand() {
	if len(os.Args) <= 1 {
		return
	}
	const UnknownCommandText = `fah %s: is unknown command
Run "fah help" for command list.`
	fmt.Printf(UnknownCommandText, os.Args[1])
	os.Exit(1)
}

func AssertFileCreate(logger *slog.Logger, fileName string, err error) {
	if err != nil {
		if logger == nil {
			logger = slog.Default()
		}
		if os.IsExist(err) {
			logger.Warn("creating file failed", "err", err)
		} else {
			logger.Error("creating file failed", "err", err)
		}
		fmt.Printf("Failed to create %s.\nerror: %s", fileName, err)
		os.Exit(1)
	}
}

func AssertFileOpen(logger *slog.Logger, fileName string, shouldExist bool, err error) {
	if err != nil {
		if logger == nil {
			logger = slog.Default()
		}
		if (shouldExist && os.IsNotExist(err)) || (!shouldExist && os.IsExist(err)) {
			logger.Warn("opening file failed", "err", err)
		} else {
			logger.Error("opening file failed", "err", err)
		}
		fmt.Printf("Failed to open %s.\nerror: %s", fileName, err)
		os.Exit(1)
	}
}

func AssertFileClose(logger *slog.Logger, fileName string, err error) {
	if err != nil {
		if logger == nil {
			logger = slog.Default()
		}
		logger.Error("closing file failed", "err", err)
		fmt.Printf("Failed to close %s.\nerror: %s", fileName, err)
		os.Exit(1)
	}
}

func HandleDeadSpace(deadRate float64) {
	if deadRate == 0 {
		fmt.Print("\nArchive is compressed now")
	} else if deadRate > 0.3 {
		fmt.Printf(`

Dead space takes up %2.3f%% of the total archive size
Be aware that insertion and deletion may cause compact operation to automatically trigger`, deadRate*100)
	}
}
