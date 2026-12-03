package welcome

import (
	"fmt"
)

type WelcomeCommand struct{}

func (c WelcomeCommand) Execute() {
	const WelcomeText = `File Archive Handler CLI

Tool to combine compression and searching algorithms into portable archives.

Usage:
	fah <command> [arguments]

For more infomation use "fah help".
`
	fmt.Printf(WelcomeText)
}

func (c WelcomeCommand) Usage() string {
	return ""
}
