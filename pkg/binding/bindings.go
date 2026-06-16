package binding

import "fmt"

// Bindings stores let expression bindings by name.
type Bindings interface {
	// Get returns the binding for a given name.
	Get(string) (Binding, error)
	// Register registers a binding associated with a given name, it returns a new binding
	Register(string, Binding) Bindings
}

// bindings is an immutable singly-linked list (cons-cell).
//
// Compared to the previous copy-on-write map approach, this eliminates the
// O(n) map copy and map allocation on every Register call.  Register is now
// O(1) and allocates exactly one small struct.  Get is O(k) where k is the
// number of bound variables — in practice 1–3 for let-expressions.
//
// A nil *bindings is the empty binding set and is a valid receiver for both
// Get and Register, so NewBindings() can return (*bindings)(nil) without any
// allocation.
type bindings struct {
	name  string
	value Binding
	prev  *bindings
}

// NewBindings returns an empty Bindings set.
func NewBindings() Bindings {
	return (*bindings)(nil)
}

func (b *bindings) Get(name string) (Binding, error) {
	for n := b; n != nil; n = n.prev {
		if n.name == name {
			return n.value, nil
		}
	}
	return nil, fmt.Errorf("variable not defined: %s", name)
}

// Register prepends a new name→binding node, returning the updated Bindings.
// The previous chain is left unchanged, so callers that saved a reference to
// the old Bindings can still use it (needed by ASTLetExpression restore).
func (b *bindings) Register(name string, value Binding) Bindings {
	return &bindings{name: name, value: value, prev: b}
}
