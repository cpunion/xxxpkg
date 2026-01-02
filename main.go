package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("runtime/debug.ReadBuildInfo: not available (binary built without module support)")
		return
	}

	version := info.Main.Version
	if version == "" {
		version = "(devel)"
	}

	fmt.Printf("module: %s\n", info.Main.Path)
	fmt.Printf("version: %s\n", version)
}
