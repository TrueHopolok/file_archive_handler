package cmdutil

import (
	"fmt"
	"os"
)

func UnknownCommand() {
	if len(os.Args) <= 1 {
		return
	}
	const UnknownCommandText = `%s: is unknown command
Run "fah help" for command list.`
	fmt.Printf(UnknownCommandText, "fah "+os.Args[1])
}
