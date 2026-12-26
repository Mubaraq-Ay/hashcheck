package main

import (
	"crypto/sha256"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: hashcheck <filename>")
		return
	}

	filename := os.Args[1]
	contents, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not read the file:", err)
		os.Exit(1)
	}

	hash := sha256.Sum256(contents)
	fmt.Printf("%x\n", hash)
}
