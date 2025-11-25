package main

import (
	"fmt"
	"os"
	cmd "example.com/go-git-test/cmd"
)

func main() {
	// repoURL := "https://github.com/go-git/go-git.git"
	// repoURL := "https://github.com/Dancoi/LibSerial.git"
	repoURL := "https://github.com/spf13/cobra.git"
	dir := ".tmp"

	if err := cmd.CloneRepo(repoURL, dir); err != nil {
		fmt.Fprintf(os.Stderr, "Error cloning repository: %v\n", err)
		os.Exit(1)
	}
}