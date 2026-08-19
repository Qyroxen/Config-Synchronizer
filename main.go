package main

import (
	"fmt"
	"os"
)

// config_synchronizer - Sync configs across envs
func config_synchronizer(path string) {
	fmt.Println("========================================")
	fmt.Println("  Config-Synchronizer")
	fmt.Println("  Sync configs across envs")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	config_synchronizer(path)
}
