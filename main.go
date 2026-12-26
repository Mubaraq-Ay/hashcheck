package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: hashcheck <filename>")
		return
	}

	filename := os.Args[1]
	fmt.Println(filename)
}
