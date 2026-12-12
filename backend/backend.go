// Package backends implements luaconf backend and contains types for implementing your own.
package backend

import (
	"errors"
	"io"
)

// ErrInvalidState indicates a bug in this library or backend or some invariant violated by unsafe code.
var ErrInvalidState = errors.New("backend reached an invalid impossible state cause a bug or use of unsafe code")

// ExposeOptions is an internal backend options, you should only interact with it if you are developing a custom [Backend].
type ExposeOptions struct {
	AsClass bool
}

type luaExecutor interface {
	Do(io.Reader) error
}

type exposer interface {
	Expose(path string, value any, opts *ExposeOptions) error
}

type sourcer interface {
	Source(mainFile io.Reader) error
}

// Backend is a Lua backend.
//
// TODO(docs): Improve docs.
type Backend interface {
	luaExecutor
	exposer
	sourcer
}
