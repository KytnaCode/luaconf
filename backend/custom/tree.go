package custom

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/kytnacode/luaconf/backend"
)

// ExposeNodeKind allows distinguishing between distinct [ExposeNode]'s. It MUST NOT be implemented by external
// packages.
type ExposeNodeKind uint

// Expose node kinds.
const (
	// KindRoot is the kind of [ExposeTree].
	KindRoot ExposeNodeKind = iota
	KindTable
	KindValue
	KindFunction
)

var (
	// ErrUnsupportedType is returned when a type is not supported to be exposed to Lua.
	ErrUnsupportedType = errors.New("unsupported type")

	// ErrNodeChildrenCannotBeSet is returned when trying to set a child value to a type that not allows children.
	ErrNodeChildrenCannotBeSet = errors.New("children not supported")

	// ErrNodeChildrenCannotBeGet is returned when trying to get a child value from a type that not allows children.
	ErrNodeChildrenCannotBeGet = errors.New("node cannot have children")

	// ErrNoRootNode is returned when trying to assign a value to root node.
	ErrNoRootNode = errors.New("could not assign a value to root path")

	// ErrNodeNotFound is returned when node accessed by path is not found.
	ErrNodeNotFound = errors.New("node not found")

	// ErrInvalidValue is returned if trying to assign a not valid value to a table or value node.
	ErrInvalidValue = errors.New("invalid value")
)

// ExposeTree contains data exposed from Go as reflect values. It shouldn't be created manually but by [NewExposeTree].
//
// It isn't meant to be used by the final user directly, but for custom backend development.
//
// Implements [ExposeNode].
type ExposeTree struct {
	// Nodes are exposed elements indexed by a path segment. Never nil.
	Nodes map[string]ExposeNode
}

// NewExposeTree creates a new [ExposeTree]. This should be used as the safe way to create a [ExposeTree].
func NewExposeTree() *ExposeTree {
	return &ExposeTree{
		Nodes: make(map[string]ExposeNode),
	}
}

// Kind returns [KindRoot]. Implements [ExposeNode].
func (t *ExposeTree) Kind() ExposeNodeKind {
	return KindRoot
}

// SetPath exposes the given Go value at the given path.
//
// It returns [ErrNoRootNode] if called with an empty [Path]. Resolves pointer types to its pointing type (even with
// multiple levels of indirection).
//
//	.
//
// Implements [ExposeNode].
func (t *ExposeTree) SetPath(path Path, value reflect.Value, opts *backend.ExposeOptions) error {
	if len(path) == 0 {
		return ErrNoRootNode
	}

	_, ok := t.Nodes[path[0]]
	if !ok {
		var node ExposeNode

		if len(path) == 1 {
			var err error

			node, err = nodeFromVal(value)
			if err != nil {
				return err
			}
		} else {
			node = NewTableNode()
		}

		t.Nodes[path[0]] = node
	}

	return t.Nodes[path[0]].SetPath(path[1:], value, opts)
}

// NodeGetPath returns a node descendant at the given path. It returns itself for an empty [Path]. ExposeNode
// MUST NOT be nil.
//
// Returns [ErrNodeNotFound] if node not exists, [ErrNodeChildrenCannotBeGet] if trying to index a value node.
func NodeGetPath(node ExposeNode, path Path) (ExposeNode, error) {
	if len(path) == 0 {
		return node, nil
	}

	switch n := node.(type) {
	case *ExposeTableNode:
		child, ok := n.Children[path[0]]
		if !ok {
			return nil, ErrNodeNotFound
		}

		return NodeGetPath(child, path[1:])
	case *ExposeTree:
		child, ok := n.Nodes[path[0]]
		if !ok {
			return nil, ErrNodeNotFound
		}

		return NodeGetPath(child, path[1:])
	case *ExposeValueNode:
		return nil, ErrNodeChildrenCannotBeGet
	case *ExposeFunctionNode:
		child, ok := n.Children[path[0]]
		if !ok {
			return nil, ErrNodeNotFound
		}

		return NodeGetPath(child, path[1:])
	default:
		return nil, backend.ErrInvalidState
	}
}

// ExposeNode is a node of [ExposeTree] (or it itself), represents a value, table or function exposed from Go. MUST NOT
// be implemented by external packages.
type ExposeNode interface {
	// Kind returns node kind.
	Kind() ExposeNodeKind

	// SetPath sets a value at the given [Path]. Set itself value on called with an empty path.
	SetPath(path Path, val reflect.Value, opts *backend.ExposeOptions) error
}

// ExposeTableNode is a [ExposeNode] representing a table. Should be created with [NewTableNode].
//
// It don't force a way to allow merging or forbidding create a Lua table both from a struct or by specifying its
// children manually, for a direct assign it will be in the Value field, for children they will be in Children field,
// both can be set.
type ExposeTableNode struct {
	// Value may contain a Go struct representing the table.
	Value *reflect.Value

	// Children contain children nodes, may be empty but never nil.
	Children map[any]ExposeNode

	// Metamethods contains Go functions for metamethods, can never be empty.
	Metamethods map[string]reflect.Value

	// Options are [ExposeOptions] for this value.
	Options *backend.ExposeOptions
}

// NewTableNode creates a new [ExposeTableNode]. It should be used as the safe way to create a [ExposeTableNode].
func NewTableNode() *ExposeTableNode {
	return &ExposeTableNode{
		Children:    make(map[any]ExposeNode),
		Metamethods: make(map[string]reflect.Value),
	}
}

// NewSliceNode creates a new [ExposeTableNode] for a slice.
//
// val MUST be of kind slice.
func NewSliceNode(val reflect.Value) (*ExposeTableNode, error) {
	children := make(map[any]ExposeNode)

	for i := range val.Len() {
		elem := val.Index(i)

		elemNode, err := nodeFromVal(val)
		if err != nil {
			return nil, err
		}

		err = elemNode.SetPath(EmptyPath(), elem, &backend.ExposeOptions{Handle: false})
		if err != nil {
			return nil, err
		}

		children[i+1] = elemNode
	}

	return &ExposeTableNode{
		Children:    children,
		Metamethods: make(map[string]reflect.Value),
	}, nil
}

// NewMapNode creates a new [ExposeTableNode] for a map.
//
// val MUST be of kind map.
func NewMapNode(val reflect.Value) (*ExposeTableNode, error) {
	children := make(map[any]ExposeNode)

	for _, key := range val.MapKeys() {
		elem := val.MapIndex(key)

		elemNode, err := nodeFromVal(val)
		if err != nil {
			return nil, err
		}

		err = elemNode.SetPath(EmptyPath(), elem, &backend.ExposeOptions{Handle: false})
		if err != nil {
			return nil, err
		}

		children[key] = elemNode
	}

	return &ExposeTableNode{
		Children:    children,
		Metamethods: make(map[string]reflect.Value),
	}, nil
}

// Kind returns [KindTable]. Implements [ExposeNode].
func (n *ExposeTableNode) Kind() ExposeNodeKind {
	return KindTable
}

// SetPath sets a value at the given path, if used with an empty path, table itself value will be set.
//
// If trying to assign table value to a non-struct value it will return [ErrInvalidValue]. Resolves pointer types
// to its pointing type (even with multiple levels of indirection).
//
// Implements [ExposeNode].
func (n *ExposeTableNode) SetPath(path Path, val reflect.Value, opts *backend.ExposeOptions) error {
	if len(path) == 0 {
		for val.Kind() == reflect.Pointer {
			val = val.Elem()
		}

		if !IsTable(val.Kind()) {
			return fmt.Errorf("expected a table: %w", ErrInvalidValue)
		}

		n.Value = &val
		n.Options = opts

		return nil
	}

	_, ok := n.Children[path[0]]
	if !ok {
		var node ExposeNode

		if len(path) == 1 {
			var err error

			node, err = nodeFromVal(val)
			if err != nil {
				return err
			}
		} else {
			node = NewTableNode()
		}

		n.Children[path[0]] = node
	}

	return n.Children[path[0]].SetPath(path[1:], val, opts)
}

// nodeFromVal creates a node from a reflection value. Returns [ErrUnsupportedType] for unsupported types.
func nodeFromVal(val reflect.Value) (ExposeNode, error) {
	switch val.Kind() {
	case reflect.Struct:
		return NewTableNode(), nil
	case reflect.Func:
		return NewFunctionNode(), nil
	case reflect.Pointer:
		return nodeFromVal(val.Elem())
	case reflect.Slice:
		return NewSliceNode(val)
	case reflect.Map:
		return NewMapNode(val)
	default:
		if IsPrimitive(val.Kind()) {
			return &ExposeValueNode{}, nil
		}

		return nil, fmt.Errorf("could not expose value of type '%v': %w", val.Kind(), ErrUnsupportedType)
	}
}

// ExposeValueNode represents a primitive non slice nor map value. Is safe to create manually.
type ExposeValueNode struct {
	// Primitive
	Value reflect.Value

	// Options contains [ExposeOptions] for current value.
	Options *backend.ExposeOptions
}

// Kind returns [KindValue].
func (n *ExposeValueNode) Kind() ExposeNodeKind {
	return KindValue
}

// SetPath should be called with an empty path for set itself value, when trying to set a child path it will return
// [ErrNodeChildrenCannotBeGet].
//
// Resolves pointers with any levels of indirection.
//
// Implements [ExposeNode].
func (n *ExposeValueNode) SetPath(path Path, val reflect.Value, opts *backend.ExposeOptions) error {
	if len(path) != 0 {
		return ErrNodeChildrenCannotBeSet
	}

	for val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	n.Value = val
	n.Options = opts

	return nil
}

// ExposeFunctionNode represents a function node. Should be created with [NewFunctionNode].
//
// Implements [ExposeNode].
type ExposeFunctionNode struct {
	// Children contain children values, its responsibility of backend to decide if support function children items
	// (converting them into a table with __call metamethod) or forbid them. May be empty but never nil.
	Children map[any]ExposeNode

	// Value contains function value.
	Value reflect.Value

	// Options are [ExposeOptions] for current value.
	Options *backend.ExposeOptions
}

// NewFunctionNode creates a new [ExposeFunctionNode]. This should be used as the safe way to create a
// [ExposeFunctionNode].
func NewFunctionNode() *ExposeFunctionNode {
	return &ExposeFunctionNode{
		Children: make(map[any]ExposeNode),
	}
}

// Kind returns [KindFunction]. Implements [ExposeNode].
func (n *ExposeFunctionNode) Kind() ExposeNodeKind {
	return KindFunction
}

// SetPath sets a value at the given path. If called with an empty path the value must be of function kind, it
// returns [ErrInvalidValue] otherwise.
//
// It allows set children elements, is responsibility of backend to allow functions with children elements or forbid
// them. Resolves pointer types with any level of indirection.
//
// Implements [ExposeNode].
func (n *ExposeFunctionNode) SetPath(path Path, val reflect.Value, opts *backend.ExposeOptions) error {
	if len(path) == 0 {
		for val.Kind() == reflect.Pointer {
			val = val.Elem()
		}

		if val.Kind() != reflect.Func {
			return fmt.Errorf("expected a function: %w", ErrInvalidValue)
		}

		n.Value = val
		n.Options = opts

		return nil
	}

	if _, ok := n.Children[path[0]]; !ok {
		var (
			node ExposeNode
			err  error
		)

		if len(path) == 1 {
			node, err = nodeFromVal(val)
			if err != nil {
				return err
			}
		} else {
			node = NewTableNode()
		}

		n.Children[path[0]] = node
	}

	return n.Children[path[0]].SetPath(path[1:], val, opts)
}
