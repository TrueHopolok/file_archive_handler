package cmdutil

import (
	"fmt"
	"os"
)

func InvalidArgsAmount() {
	const InvalidArgsAmountText = `fah %s: invalid args amount
Run "fah help %s" for usage.`
	fmt.Printf(InvalidArgsAmountText, os.Args[1], os.Args[1])
}

func UnknownCommand() {
	if len(os.Args) <= 1 {
		return
	}
	const UnknownCommandText = `fah %s: is unknown command
Run "fah help" for command list.`
	fmt.Printf(UnknownCommandText, os.Args[1])
}

func FailedToCreate(argName string, err error) {
	fmt.Printf("Failed to create an %s.\nerror: %s", argName, err)
}

func FailedToOpen(argName string, err error) {
	fmt.Printf("Failed to open an %s.\nerror: %s", argName, err)
}

func FailedToClose(err error) {
	fmt.Printf("Closing file error.\nerror: %s", err)
}
