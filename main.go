package main

import (
	"fmt"
	"os"

	lua "github.com/Shopify/go-lua"
	"github.com/lcrownover/goluaplay/internal/core"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <path/to/script.lua>")
		os.Exit(1)
	}
	script := os.Args[1]

	L := lua.NewState()
	lua.OpenLibraries(L)

	// Build the core table
	L.NewTable()

	L.PushGoFunction(core.DebugModuleFunc)
	L.SetField(-2, "debug")
	L.PushGoFunction(core.FileModuleFunc)
	L.SetField(-2, "file")
	coreIdx := L.AbsIndex(-1) // track the core table index

	// caravel.core = core
	L.NewTable()
	L.PushValue(coreIdx)
	L.SetField(-2, "core")
	L.SetGlobal("caravel")

	// cleanup the core table from the stack
	L.Pop(1)

	if err := lua.DoFile(L, script); err != nil {
		fmt.Println("lua error:", err)
		os.Exit(1)
	}
}
