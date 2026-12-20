package main

import (
	"fmt"
	"log/slog"
	"os"
	"sort"

	"github.com/TrueHopolok/fah/cli/cmdutil"
)

type HelpCommand struct{}

// Name is "help" only, because it is a help command.
func (c HelpCommand) Name() string {
	return "help"
}

// Aliases stores only "help".
func (c HelpCommand) Aliases() []string {
	return []string{
		"help",
		"",
	}
}

// Brief ignored in help command.
func (c HelpCommand) Brief() string {
	return ""
}

// Usage ignored in help command.
func (c HelpCommand) Usage() string {
	return ""
}

// Description ignored in help command.
func (c HelpCommand) Description() string {
	return ""
}

func (c HelpCommand) Execute() {
	if len(os.Args) <= 2 {
		executeGeneralHelp()
	} else {
		executeSpecificHelp()
	}
}

func executeGeneralHelp() {
	const HeaderText = `File Archive Handler CLI

Tool to combine compression and searching algorithms into portable archives.

Usage:
	fah <command> [arguments]

The commands are:`
	fmt.Print(HeaderText)

	longestName := 1
	originalCommandNames := []string{}
	helpOriginalName := HelpCommand{}.Name()

	for _, command := range CommandList {
		name := command.Name()
		if name == helpOriginalName { // exclusion
			continue
		}
		if longestName < len(name) {
			longestName = len(name)
		}
		originalCommandNames = append(originalCommandNames, name)
	}

	sort.Strings(originalCommandNames)

	for _, name := range originalCommandNames {
		fmt.Printf("\n\t%-*s  %s", longestName, name, NameToCommand[name].Brief())
	}

	const FooterText = "\n\nRun \"fah help <command>\" for usage of specific command."
	fmt.Print(FooterText)
}

func executeSpecificHelp() {
	logger := slog.With("cmd", os.Args[1])

	if err := cmdutil.AssertArgsAmount(1); err != nil {
		logger.Warn("invalid args amount", "err", err)
		const InvalidArgsAmountText = `fah %s: invalid args amount
Run "fah help" for command list.`
		fmt.Printf(InvalidArgsAmountText, os.Args[1])
		return
	}

	name := os.Args[2]
	command, found := NameToCommand[name]
	if !found || command.Name() == "help" { // exclusion
		slog.Warn("unknown command", "cmd", name)
		if len(os.Args) <= 1 {
			return
		}
		const UnknownCommandText = `fah help %s: is unknown command
Run "fah help" for command list.`
		fmt.Printf(UnknownCommandText, name)
		return
	}

	const SpecificText = "aliases: %v\nusage: fah %s %s\n\n%s"
	fmt.Printf(SpecificText, command.Aliases(), command.Name(), command.Usage(), command.Description())
}
