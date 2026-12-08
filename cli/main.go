package main

import (
	"fah/cli/cmdutil"
	"fmt"
	"log/slog"
	"os"
)

const LogFilePath = "logs/cli.log"

func main() {
	// Open file for logs
	file, err := os.Create(LogFilePath)
	if err != nil {
		slog.Error("unable to create log file", "nav", "cli", "path", LogFilePath, "err", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("cli: close error", "err", err)
			fmt.Printf("Closing file error\nerror: %s", err)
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
			slog.Error("cli: recovered from panic", "panic", p)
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
