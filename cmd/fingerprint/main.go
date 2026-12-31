// Run from the repository root, even on a headless build host.
package main

import (
	"deskmate/internal/work"
	"log"
	"os"
)

func main() {
	b, err := work.JSON(os.DirFS("."))
	if err != nil {
		log.Fatal(err)
	}
	if _, err = os.Stdout.Write(b); err != nil {
		log.Fatal(err)
	}
}
