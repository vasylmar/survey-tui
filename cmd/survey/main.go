package main

import (
	"os"
	"time"

	"github.com/vasylmar/survey-tui/internal/cli"
)

func main() {
	if err := cli.NewRoot(time.Now).Execute(); err != nil {
		os.Exit(1)
	}
}
