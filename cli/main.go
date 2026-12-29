package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/TrueHopolok/fah/build"
	"github.com/TrueHopolok/fah/cli/cmdutil"
)

const LogFileDirs = "logs/"
const LogFileName = "cli.log"
const LogFilePath = LogFileDirs + LogFileName

const MaxLogFileSize = 1 * 1024 * 1024 // 1 MB

func main() {
	err := os.MkdirAll(LogFileDirs, os.ModePerm)
	if err != nil {
		slog.Error("ensuring directories for logs exist", "path", LogFileDirs, "err", err)
		fmt.Printf("Failed to get log file stats.\nerror: %s", err)
		return
	}

	// Potentially truncate log file if too large
	info, err := os.Stat(LogFilePath)
	if err != nil && !os.IsNotExist(err) {
		slog.Error("getting log file stats failed", "file", LogFilePath, "err", err)
		fmt.Printf("Failed to get log file stats.\nerror: %s", err)
		return
	}
	openingFlags := os.O_WRONLY | os.O_APPEND | os.O_CREATE
	if err == nil && (build.ShortLogs || info.Size() > MaxLogFileSize) {
		openingFlags |= os.O_TRUNC
	}

	// Open file for logs
	file, err := os.OpenFile(LogFilePath, openingFlags, 0664)
	cmdutil.AssertFileCreate(nil, "log file", err)
	defer func() {
		cmdutil.AssertFileClose(nil, "log file", file.Close())
	}()

	// Set default output channel for logs
	logger := slog.New(
		slog.NewTextHandler(file, &slog.HandlerOptions{
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if build.ShortLogs && a.Key == slog.TimeKey && len(groups) == 0 {
					return slog.Attr{}
				}
				return a
			},
			Level: slog.LevelDebug,
		}),
	)
	slog.SetDefault(logger)

	// Add panic catcher for logs purposes
	defer func() {
		if p := recover(); p != nil {
			slog.Error("recovered from panic", "panic", p)
			os.Exit(2) // differs from regular failures
		}
	}()

	// Read command name
	name := "" // default: general help command
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	// Check if such command exists and execute it
	command, found := NameToCommand[name]
	slog.Info("finished reading command", "cmd", name, "args", os.Args[1:])
	defer func() {
		slog.Info("finished executing command", "cmd", name, "args", os.Args[1:])
		fmt.Println()
	}()
	if !found {
		slog.Warn("unknown command", "cmd", name)
		cmdutil.FailUnknownCommand()
		return
	}
	command.Execute()
}
