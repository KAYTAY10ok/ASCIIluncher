//go:build !darwin

package main

import (
	"fmt"
	"os"
)

func cmdWatch([]string) int {
	fmt.Fprintln(os.Stderr, "asciilauncher: « watch » ne sert que sur macOS")
	return 2
}
