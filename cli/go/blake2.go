package main

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/blake2b"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file> [file...]\n", os.Args[0])
		os.Exit(1)
	}

	for _, filename := range os.Args[1:] {
		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", filename, err)
			continue
		}
		defer file.Close()

		hasher, err := blake2b.New256(nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create BLAKE2 hasher: %v\n", err)
			continue
		}

		if _, err := io.Copy(hasher, file); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", filename, err)
			continue
		}

		fmt.Printf("%x  %s\n", hasher.Sum(nil), filename)
	}
}
