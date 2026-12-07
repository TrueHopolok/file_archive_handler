// You can edit this code!
// Click here and start typing.
package main

import (
	"fah/core/index"
	"fmt"
)

func main() {
	i := index.FilesIndex{
		"a": struct{}{},
		"b": struct{}{},
	}
	fmt.Println(i)
	raw, err := i.MarshalBinary()
	if err != nil {
		fmt.Println("marshal", err)
		return
	}
	err = i.UnmarshalBinary(raw)
	if err != nil {
		fmt.Println("UNmarshal", err)
		return
	}
	fmt.Println(i)
}
