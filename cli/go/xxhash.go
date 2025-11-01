package main

import (
	"fmt"
	"io"
	"os"

	"github.com/OneOfOne/xxhash"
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

		hasher := xxhash.New64()
		if _, err := io.Copy(hasher, file); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", filename, err)
			continue
		}

		fmt.Printf("%016x  %s\n", hasher.Sum64(), filename)
	}
}
