package main

import (
	"fmt"
	"hash/crc32"
	"io"
	"os"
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

		hash := crc32.NewIEEE()
		if _, err := io.Copy(hash, file); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", filename, err)
			continue
		}

		fmt.Printf("%08x  %s\n", hash.Sum32(), filename)
	}
}
