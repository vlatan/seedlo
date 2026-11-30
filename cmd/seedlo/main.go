package main

import (
	"fmt"
	"os"

	"github.com/vlatan/seedlo/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
