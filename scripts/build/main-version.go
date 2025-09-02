package main

import (
	"fmt"
	packageVersion "windows-safe-fifo/version"
)

func main() {
	fmt.Printf("%v\n", packageVersion.Version)
}
