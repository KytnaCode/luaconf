package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

type WithInvalidTag struct {
	MyField string `luaconf:"too,many,parts,in,struct,tag"`
}

func main() {
	c := luaconf.New(gopher.New())

	var root string

	nonFunc := 42

	var invalidTag WithInvalidTag

	c.ExposeVal("", &root)                   // Cannot set a value for root path. Should return [ErrKindNoRootNode].
	c.ExposeFunc("my_func", nonFunc)         // Not function. Should return [luaconf.ErrKindExpectedFunction]
	c.ExposeObj("invalid", &invalidTag, nil) // Invalid tag. Should return [luaconf.ErrKindInvalidTag].

	err := c.Source(strings.NewReader(""))

	// Get errors struct.
	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok && err != nil {
		panic(err)
	}

	// Iterate over errors.
	for _, err := range errs.Errors {
		// Most errors are expose errors, they contain information about which object caused the error and why.
		exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
		if ok {
			fmt.Printf(
				"ERROR: kind=%v path=%v value=%v: %v\n",
				exposeErr.Kind,
				exposeErr.Path,
				exposeErr.Value,
				exposeErr.Err,
			)

			continue
		}

		// Errors occurred by executing files or source configuration are not expose errors.
		fmt.Printf("ERROR: %v\n", err)
	}
}
