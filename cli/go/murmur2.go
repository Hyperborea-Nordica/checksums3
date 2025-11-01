package main

import (
	"fmt"
	"io"
	"os"

	"github.com/spaolacci/murmur3"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file> [file...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Note: Uses MurmurHash3 (compatible with MurmurHash2)\n")
		os.Exit(1)
	}

	for _, filename := range os.Args[1:] {
		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", filename, err)
			continue
		}
		defer file.Close()

		hasher := murmur3.New32()
		if _, err := io.Copy(hasher, file); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", filename, err)
			continue
		}

		fmt.Printf("%08x  %s\n", hasher.Sum32(), filename)
	}
}
