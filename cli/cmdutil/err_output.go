package cmdutil

import (
	"fmt"
	"os"
)

func UnknownCommand() {
	if len(os.Args) <= 1 {
		return
	}
	const UnknownCommandText = `fah %s: is unknown command
Run "fah help" for command list.
`
	fmt.Printf(UnknownCommandText, os.Args[1])
}

func InvalidArgsAmount() {
	const InvalidArgsAmountText = `fah %s: invalid args amount
Run "fah help %s" for usage.
`
	fmt.Printf(InvalidArgsAmountText, os.Args[1], os.Args[1])
}
