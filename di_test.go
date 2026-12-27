// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestDi_Clear(t *testing.T) {
	const (
		parent1ProvidedValue = "test string"
		parent2ProvidedValue = 123
	)
	parent1 := New().MustProvide(parent1ProvidedValue)
	parent2 := NewWithParent(parent1).MustProvide(parent2ProvidedValue)
	di := NewWithParent(parent2).MustProvide(GetITest)
	err := di.Invoke(func(
		iParam int,
		ts ITest,
	) {
		if iParam != parent2ProvidedValue {
			t.Fatalf("expected %d, but got %d", parent2ProvidedValue, iParam)
		}
		if ts.GetString() != parent1ProvidedValue {
			t.Fatalf("expected '%s', but got '%s'", parent1ProvidedValue, ts.GetString())
		}
	})
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if di.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", di.providers.Len())
	}
	if parent1.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", parent1.providers.Len())
	}
	if parent2.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", parent2.providers.Len())
	}
	// Clear is local to a container: tear the chain down one node at a time.
	di.Clear()
	if di.providers.Len() != 0 {
		t.Fatalf("expected 0 provider, but got %d", di.providers.Len())
	}
	if parent2.providers.Len() != 1 {
		t.Fatalf("expected parent2 to keep 1 provider, but got %d", parent2.providers.Len())
	}
	parent2.Clear()
	parent1.Clear()
	if parent1.providers.Len() != 0 {
		t.Fatalf("expected 0 provider, but got %d", parent1.providers.Len())
	}
	if parent2.providers.Len() != 0 {
		t.Fatalf("expected 0 provider, but got %d", parent2.providers.Len())
	}
}

func TestDi_Clear_shared_parent_siblings_stay_intact(t *testing.T) {
	parent := New().MustProvide("shared")
	childA := NewWithParent(parent)
	childB := NewWithParent(parent)

	childA.Clear()

	err := childB.Invoke(func(s string) {
		if s != "shared" {
			t.Fatalf("expected 'shared', but got %q", s)
		}
	})
	if err != nil {
		t.Fatalf("clearing one child must not affect its sibling: %v", err)
	}
	if parent.providers.Len() != 1 {
		t.Fatalf("expected parent to keep its provider, but got %d", parent.providers.Len())
	}
}

func TestDi_sentinel_errors(t *testing.T) {
	t.Run("provider not found", func(t *testing.T) {
		di := New()
		err := di.Invoke(func(s string) {})
		if !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound, got %v", err)
		}
	})
	t.Run("duplicate provider", func(t *testing.T) {
		di := New()
		if err := di.Provide("a"); err != nil {
			t.Fatal(err)
		}
		err := di.Provide("b")
		if !errors.Is(err, ErrDuplicateProvider) {
			t.Fatalf("expected ErrDuplicateProvider, got %v", err)
		}
	})
	t.Run("circular dependency", func(t *testing.T) {
		di := New()
		if err := di.Provide(func(b InterfaceB) InterfaceA { return &testA{b: b} }); err != nil {
			t.Fatal(err)
		}
		if err := di.Provide(func(a InterfaceA) InterfaceB { return &testB{a: a} }); err != nil {
			t.Fatal(err)
		}
		err := di.Invoke(func(a InterfaceA) {})
		if !errors.Is(err, ErrCircularDependency) {
			t.Fatalf("expected ErrCircularDependency, got %v", err)
		}
	})
}

func TestDi_Len(t *testing.T) {
	di := New().MustProvide(1).MustProvide("a")
	if di.Len() != 2 {
		t.Fatalf("expected 2 providers, but got %d", di.Len())
	}
	child := NewWithParent(di).MustProvide(true)
	if child.Len() != 1 {
		t.Fatalf("expected 1 local provider, but got %d", child.Len())
	}
	di.Clear()
	if di.Len() != 0 {
		t.Fatalf("expected 0 providers after Clear, but got %d", di.Len())
	}
	// Len counts registered types, not functions: a function with two
	// non-error outputs contributes two providers.
	multi := New().MustProvide(func() (int, string) { return 1, "a" })
	if multi.Len() != 2 {
		t.Fatalf("expected 2 (one per output type), but got %d", multi.Len())
	}
}

func TestDi_zeroValue(t *testing.T) {
	t.Run("provide and resolve a value", func(t *testing.T) {
		var di Di
		if err := di.Provide(42); err != nil {
			t.Fatal(err)
		}
		if di.Len() != 1 {
			t.Fatalf("expected 1 provider, got %d", di.Len())
		}
		got, err := Get[int](&di)
		if err != nil {
			t.Fatal(err)
		}
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})
	t.Run("resolve a function provider", func(t *testing.T) {
		var di Di
		di.MustProvide(func() string { return "zero" })
		got, err := Get[string](&di)
		if err != nil {
			t.Fatal(err)
		}
		if got != "zero" {
			t.Fatalf("expected 'zero', got %q", got)
		}
	})
	t.Run("inspection and removal are safe", func(t *testing.T) {
		var di Di
		if di.Len() != 0 {
			t.Fatal("expected 0 providers")
		}
		if Has[int](&di) {
			t.Fatal("expected Has to report false")
		}
		if err := Remove[int](&di); !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound, got %v", err)
		}
		di.Clear() // must not panic on a zero value
	})
}

func TestNilContainer_error(t *testing.T) {
	t.Run("package-level helpers report nil container", func(t *testing.T) {
		if _, err := Get[string](nil); err == nil || !strings.Contains(err.Error(), "nil container") {
			t.Fatalf("expected nil container error, got %v", err)
		}
		if err := Remove[string](nil); err == nil || !strings.Contains(err.Error(), "nil container") {
			t.Fatalf("expected nil container error, got %v", err)
		}
		if err := ProvideAs[ITest](nil, &testStruct{}); err == nil || !strings.Contains(err.Error(), "nil container") {
			t.Fatalf("expected nil container error, got %v", err)
		}
	})
	t.Run("MustProvideAs does not double-prefix", func(t *testing.T) {
		defer func() {
			r := recover()
			err, ok := r.(error)
			if !ok {
				t.Fatalf("expected an error panic, got %v", r)
			}
			msg := err.Error()
			if n := strings.Count(msg, "ldi:"); n != 1 {
				t.Fatalf("expected exactly one 'ldi:' prefix, got %d in %q", n, msg)
			}
			if !strings.Contains(msg, "MustProvideAs") {
				t.Fatalf("expected panic to mention MustProvideAs, got %q", msg)
			}
		}()
		MustProvideAs[ITest](nil, &testStruct{})
	})
}

type InterfaceA interface{ DoA() }

type InterfaceB interface{ DoB() }

type testA struct {
	b InterfaceB
}

func (t *testA) DoA() {}

type testB struct {
	a InterfaceA
}

func (t *testB) DoB() {}

type errStruct struct {
	msg string
}

func (e *errStruct) Error() string { return e.msg }

func arrayEquals[T comparable](t *testing.T, actual []T, expected []T) {
	t.Helper()
	if !slices.Equal(actual, expected) {
		t.Fatalf("expected slices to be equal: %v != %v", expected, actual)
	}
}

type ITest interface {
	GetString() string
}

func GetITest(s string) ITest {
	return &testStruct{strValue: s}
}

func func1() {
	// do nothing
}

type testStruct struct {
	strValue string
}

func (t *testStruct) GetString() string {
	return t.strValue
}

func getIPrivate(s string) iPrivate {
	return &privateStruct{strValue: s}
}

type iPrivate interface {
	GetStringValue() string
}

type privateStruct struct {
	strValue string
}

func (t *privateStruct) GetStringValue() string {
	return t.strValue
}
