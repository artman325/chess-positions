package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Fprintf(os.Stderr, "%s: under development\n", filepath.Base(os.Args[0]))

	os.Exit(1)
}
