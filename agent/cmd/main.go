package main

import (
	"fmt"

	"github.com/scinca/Kosmos/internal/version"
)

func main() {
	fmt.Printf("Starting application v%s\n", version.Version)
}
