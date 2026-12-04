package main

import (
	"fmt"
	"github.com/lord-laminat/Lordulator/internal/tui"
	"os"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
