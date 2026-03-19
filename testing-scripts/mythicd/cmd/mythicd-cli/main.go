package main

import (
	"os"

	"mythicd/internal/client"
)

func main() {
	if err := client.BuildRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
