package binding

import (
	"testing"
)

func TestNewBindings(t *testing.T) {
	b := NewBindings()
	if b == nil {
		t.Fatal("NewBindings() returned nil interface")
	}
	// An empty bindings set must return an error for any name.
	_, err := b.Get("$any")
	if err == nil {
		t.Error("NewBindings().Get() expected error on empty bindings, got nil")
	}
}

func Test_bindings_Get(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() Bindings
		lookup   string
		wantVal  Binding
		wantErr  bool
	}{
		{
			name:    "empty bindings returns error",
			setup:   NewBindings,
			lookup:  "$root",
			wantErr: true,
		},
		{
			name: "registered name is found",
			setup: func() Bindings {
				return NewBindings().Register("$root", &binding{42.0})
			},
			lookup:  "$root",
			wantVal: &binding{42.0},
		},
		{
			name: "different name returns error",
			setup: func() Bindings {
				return NewBindings().Register("$foot", &binding{42.0})
			},
			lookup:  "$root",
			wantErr: true,
		},
		{
			name: "latest registration shadows earlier one",
			setup: func() Bindings {
				b := NewBindings().Register("$root", &binding{21.0})
				return b.Register("$root", &binding{42.0})
			},
			lookup:  "$root",
			wantVal: &binding{42.0},
		},
		{
			name: "earlier binding still accessible after new registration",
			setup: func() Bindings {
				return NewBindings().
					Register("$a", &binding{"first"}).
					Register("$b", &binding{"second"})
			},
			lookup:  "$a",
			wantVal: &binding{"first"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.setup()
			got, err := b.Get(tt.lookup)
			if (err != nil) != tt.wantErr {
				t.Errorf("Get(%q) error = %v, wantErr %v", tt.lookup, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				gotB, ok := got.(*binding)
				wantB, wantOk := tt.wantVal.(*binding)
				if !ok || !wantOk || gotB.value != wantB.value {
					t.Errorf("Get(%q) = %v, want %v", tt.lookup, got, tt.wantVal)
				}
			}
		})
	}
}

func Test_bindings_Register(t *testing.T) {
	tests := []struct {
		name      string
		initial   func() Bindings
		regName   string
		regValue  Binding
		lookupKey string
		wantVal   Binding
	}{
		{
			name:      "register into empty bindings",
			initial:   NewBindings,
			regName:   "$root",
			regValue:  &binding{42.0},
			lookupKey: "$root",
			wantVal:   &binding{42.0},
		},
		{
			name: "register overwrites existing name in new chain",
			initial: func() Bindings {
				return NewBindings().Register("$root", &binding{21.0})
			},
			regName:   "$root",
			regValue:  &binding{42.0},
			lookupKey: "$root",
			wantVal:   &binding{42.0},
		},
		{
			name:      "old chain is unaffected after Register",
			initial:   NewBindings,
			regName:   "$root",
			regValue:  &binding{42.0},
			lookupKey: "$root",
			wantVal:   &binding{42.0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.initial()
			got := b.Register(tt.regName, tt.regValue)
			val, err := got.Get(tt.lookupKey)
			if err != nil {
				t.Fatalf("Register then Get(%q) unexpected error: %v", tt.lookupKey, err)
			}
			gotB, ok1 := val.(*binding)
			wantB, ok2 := tt.wantVal.(*binding)
			if !ok1 || !ok2 || gotB.value != wantB.value {
				t.Errorf("Register then Get(%q) = %v, want %v", tt.lookupKey, val, tt.wantVal)
			}
		})
	}
}

// TestBindingsImmutability verifies that Register does not mutate the
// receiver — callers that saved the old Bindings must still see the old state.
func TestBindingsImmutability(t *testing.T) {
	base := NewBindings().Register("$x", &binding{1.0})
	extended := base.Register("$x", &binding{2.0})

	// base must still return 1.0
	v, err := base.Get("$x")
	if err != nil {
		t.Fatalf("base.Get($x) unexpected error: %v", err)
	}
	if b, ok := v.(*binding); !ok || b.value != 1.0 {
		t.Errorf("base.Get($x) = %v, want 1.0 (immutability violated)", v)
	}

	// extended must return 2.0
	v, err = extended.Get("$x")
	if err != nil {
		t.Fatalf("extended.Get($x) unexpected error: %v", err)
	}
	if b, ok := v.(*binding); !ok || b.value != 2.0 {
		t.Errorf("extended.Get($x) = %v, want 2.0", v)
	}
}
