package welcome

import (
	"fmt"
)

type WelcomeCommand struct{}

// Name is "" only, because it is a welcome command.
func (c WelcomeCommand) Name() string {
	return ""
}

// Aliases stores only "".
func (c WelcomeCommand) Aliases() []string {
	return []string{
		"",
	}
}

// Brief ignored in welcome command.
func (c WelcomeCommand) Brief() string {
	return ""
}

// Usage ignored in welcome command.
func (c WelcomeCommand) Usage() string {
	return ""
}

func (c WelcomeCommand) Execute() {
	const WelcomeText = `File Archive Handler CLI

Tool to combine compression and searching algorithms into portable archives.

Usage:
	fah <command> [arguments]

For more infomation use "fah help".
`
	fmt.Printf(WelcomeText)
}
