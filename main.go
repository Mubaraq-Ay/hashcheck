package main

import (
	"crypto/sha256"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: hashcheck <filename>")
		fmt.Println("       hashcheck compare <first-file> <second-file>")
		return
	}

	if os.Args[1] == "compare" {
		if len(os.Args) != 4 {
			fmt.Fprintln(os.Stderr, "Usage: hashcheck compare <first-file> <second-file>")
			os.Exit(1)
		}

		firstHash := hashFile(os.Args[2])
		secondHash := hashFile(os.Args[3])
		if firstHash == secondHash {
			fmt.Println("Files match.")
		} else {
			fmt.Println("Files differ.")
		}
		return
	}

	hash := hashFile(os.Args[1])
	fmt.Printf("%x\n", hash)
}

func hashFile(filename string) [sha256.Size]byte {
	contents, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not read the file:", err)
		os.Exit(1)
	}

	return sha256.Sum256(contents)
}
