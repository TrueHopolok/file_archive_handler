// Small script to run and test some basic features

package main

import (
	"fah/core/index/mapindex"
	"fmt"
)

func main() {
	i := mapindex.MapIndex{
		"a":   mapindex.MapIndexEntry{Pos: 1, Size: 2},
		"bcd": mapindex.MapIndexEntry{Pos: 20, Size: 30},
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
