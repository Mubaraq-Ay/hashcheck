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
		fmt.Println("       hashcheck save <filename>")
		return
	}

	if os.Args[1] == "save" {
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "Usage: hashcheck save <filename>")
			os.Exit(1)
		}

		saveHash(os.Args[2])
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

func saveHash(filename string) {
	hash := hashFile(filename)
	checksumPath := filename + ".sha256"
	checksumFile, err := os.OpenFile(checksumPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not create the checksum file:", err)
		os.Exit(1)
	}

	_, writeErr := fmt.Fprintf(checksumFile, "%x\n", hash)
	closeErr := checksumFile.Close()
	if writeErr != nil || closeErr != nil {
		if writeErr == nil {
			writeErr = closeErr
		}
		fmt.Fprintln(os.Stderr, "Could not save the checksum:", writeErr)
		if err := os.Remove(checksumPath); err != nil {
			fmt.Fprintln(os.Stderr, "Could not remove the incomplete checksum file:", err)
		}
		os.Exit(1)
	}

	fmt.Println("Saved checksum to", checksumPath)
}
