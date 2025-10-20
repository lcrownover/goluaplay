package core

import (
	"errors"

	"github.com/Shopify/go-lua"
)

func DebugModuleFunc(L *lua.State) int {
	var output string
	var err error
	L.NewTable()

	input, ok := L.ToString(1) // Get arg #1 as string (empty if not provided)
	if !ok {
		err = errors.New("invalid input")
	} else {
		output = input
	}

	L.PushString(output)
	L.SetField(-2, "output")

	if err != nil {
		L.PushString(err.Error())
		L.SetField(-2, "error")
	} else {
		L.PushNil()
		L.SetField(-2, "error")
	}
	return 1
}
