package main

import (
	"fah/cli/cmdutil"
	"fmt"
	"log/slog"
	"os"
)

const LogFilePath = "logs/cli.log"

const MaxLogFileSize = 1 * 1024 * 1024 // 1 MB

func main() {
	// Potentially truncate log file if too large
	info, err := os.Stat(LogFilePath)
	if err != nil && !os.IsNotExist(err) {
		slog.Error("getting log file stats failed", "err", err)
		fmt.Printf("Failed to get log file information.\nerror: %s", err)
		os.Exit(0)
	}
	openingFlags := os.O_APPEND | os.O_CREATE
	if err == nil && info.Size() > MaxLogFileSize {
		openingFlags |= os.O_TRUNC
	}

	// Open file for logs
	file, err := os.OpenFile(LogFilePath, openingFlags, 0664)
	if err != nil {
		slog.Error("unable to create log file", "nav", "cli", "path", LogFilePath, "err", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("closing log file failed", "err", err)
			cmdutil.FailedToClose(err)
			os.Exit(0)
		}
	}()

	// Set default output channel for logs
	logger := slog.New(
		slog.NewTextHandler(file, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}),
	)
	slog.SetDefault(logger)

	// Add panic catcher for logs purposes
	defer func() {
		if p := recover(); p != nil {
			slog.Error("recovered from panic", "panic", p)
			os.Exit(0)
		}
	}()

	// Read command name
	name := "" // default: general help command
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	// Check if such command exists and execute it
	command, found := NameToCommand[name]
	slog.Info("read command", "cmd", name)
	defer fmt.Println()
	if !found {
		slog.Warn("unknown command", "cmd", name)
		cmdutil.UnknownCommand()
		return
	}
	command.Execute()
}
