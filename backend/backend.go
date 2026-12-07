// Package backends implements luaconf backend and contains types for implementing your own.
package backend

import "io"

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
