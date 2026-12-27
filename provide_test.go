// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestDi_Provide(t *testing.T) {
	di := New()
	err := di.Provide(GetITest)
	if err != nil {
		t.Fatal(err)
	}
	err = di.Provide("test string")
	if err != nil {
		t.Fatal(err)
	}
	if di.providers.Len() != 2 {
		t.Fatalf("expected 2 providers, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_value_int_duplicate(t *testing.T) {
	di := New()
	err := di.Provide(1)
	if err != nil {
		t.Fatal(err)
	}
	err = di.Provide(2)
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	if di.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_value(t *testing.T) {
	di := New()
	err := di.Provide("string")
	if err != nil {
		t.Fatal(err)
	}
	if di.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_error_value_is_rejected(t *testing.T) {
	di := New()
	if err := di.Provide(&errStruct{msg: "boom"}); err == nil {
		t.Fatal("expected error for error-typed value")
	}
	if di.providers.Len() != 0 {
		t.Fatalf("expected 0 provider, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_error_only_function_is_rejected(t *testing.T) {
	di := New()
	if err := di.Provide(func() error { return nil }); err == nil {
		t.Fatal("expected error for function returning only error")
	}
	if err := di.Provide(func() *errStruct { return nil }); err == nil {
		t.Fatal("expected error for function returning only concrete error type")
	}
	if di.providers.Len() != 0 {
		t.Fatalf("expected 0 provider, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_function_no_return_value(t *testing.T) {
	di := New()
	err := di.Provide(func1)
	if err == nil {
		t.Fatal(err)
	}
	err = di.Provide(func() {})
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	if di.providers.Len() != 0 {
		t.Fatalf("expected 0 provider, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_function_duplicate(t *testing.T) {
	di := New()
	err := di.Provide(func() ITest {
		return &testStruct{strValue: "inner function"}
	})
	if err != nil {
		t.Fatal(err)
	}
	err = di.Provide(func() ITest {
		return &testStruct{strValue: "inner function 2"}
	})
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	err = di.Provide(GetITest)
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	if di.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", di.providers.Len())
	}
}

func TestDi_Provide_function_duplicate_is_atomic(t *testing.T) {
	di := New()
	if err := di.Provide("existing"); err != nil {
		t.Fatal(err)
	}
	// func returns (int, string); string is a duplicate, so the whole
	// Provide must fail and leave no partial registration of int.
	err := di.Provide(func() (int, string) { return 1, "new" })
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	// The failed Provide must not have registered int: providing it now
	// must succeed (before the fix it was already taken).
	if err := di.Provide(42); err != nil {
		t.Fatalf("container poisoned by partial registration: %v", err)
	}
}

func TestDi_Provide_function_same_type_twice_is_atomic(t *testing.T) {
	di := New()
	err := di.Provide(func() (string, string) { return "a", "b" })
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	// No partial registration: string must still be free.
	if err := di.Provide("free"); err != nil {
		t.Fatalf("container poisoned by partial registration: %v", err)
	}
}

func TestDi_Provide_function(t *testing.T) {
	di := New()
	err := di.Provide(GetITest)
	if err != nil {
		t.Fatal(err)
	}
	if di.providers.Len() != 1 {
		t.Fatalf("expected 1 provider, but got %d", di.providers.Len())
	}
}

func TestDi_MustProvide_nil_nil(t *testing.T) {
	f := func() ([]int, []string) {
		return nil, nil
	}

	di := New()
	err := di.MustProvide(f).Invoke(func(ints []int, strs []string) {
		if ints != nil {
			t.Fatalf("expected nil, but got %v", ints)
		}
		if strs != nil {
			t.Fatalf("expected nil, but got %v", strs)
		}
	})
	if err != nil {
		t.Fatalf("expected nil, but got %v", err)
	}
}

// TestDi_Provide_is_local_to_container verifies that registering providers
// on a child container does not add them to its parent.
func TestDi_Provide_is_local_to_container(t *testing.T) {
	parent := New()
	di := NewWithParent(parent).MustProvide(GetITest).MustProvide("some string")
	err := di.Invoke(func(iTest ITest) {
		if iTest == nil {
			t.Fatal("expected non-nil ITest")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if parentLen := parent.Len(); parentLen != 0 {
		t.Fatalf("expected 0 parent providers, but got %d", parentLen)
	}
}

func TestDi_provide_function_nil(t *testing.T) {
	di := New()
	t.Run("provide nil", func(t *testing.T) {
		err := di.Provide(nil)
		if err == nil {
			t.Fatal("expected error, but got nil")
		}
	})
	t.Run("provide function nil", func(t *testing.T) {
		err := di.Provide((func() []int)(nil))
		if err == nil {
			t.Fatal("expected error, but got nil")
		}
	})
}

func TestProvideAs(t *testing.T) {
	t.Run("binds value to interface type", func(t *testing.T) {
		di := New()
		if err := ProvideAs[ITest](di, &testStruct{strValue: "bound"}); err != nil {
			t.Fatal(err)
		}
		err := di.Invoke(func(ts ITest) {
			if ts.GetString() != "bound" {
				t.Fatalf("expected 'bound', but got %q", ts.GetString())
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	t.Run("coexists with concrete registration", func(t *testing.T) {
		di := New().MustProvide(&testStruct{strValue: "concrete"})
		if err := ProvideAs[ITest](di, &testStruct{strValue: "interface"}); err != nil {
			t.Fatal(err)
		}
		err := di.Invoke(func(c *testStruct, ts ITest) {
			if c.GetString() != "concrete" {
				t.Fatalf("expected 'concrete', but got %q", c.GetString())
			}
			if ts.GetString() != "interface" {
				t.Fatalf("expected 'interface', but got %q", ts.GetString())
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	t.Run("duplicate interface provider", func(t *testing.T) {
		di := New()
		if err := ProvideAs[ITest](di, &testStruct{}); err != nil {
			t.Fatal(err)
		}
		err := ProvideAs[ITest](di, &testStruct{})
		if !errors.Is(err, ErrDuplicateProvider) {
			t.Fatalf("expected ErrDuplicateProvider, got %v", err)
		}
		err = di.Provide(func() ITest { return &testStruct{} })
		if !errors.Is(err, ErrDuplicateProvider) {
			t.Fatalf("expected ErrDuplicateProvider, got %v", err)
		}
	})
	t.Run("rejects non-interface type", func(t *testing.T) {
		di := New()
		if err := ProvideAs[string](di, "value"); err == nil {
			t.Fatal("expected error for concrete type parameter")
		}
		if di.Len() != 0 {
			t.Fatalf("expected 0 providers, but got %d", di.Len())
		}
	})
	t.Run("rejects nil value", func(t *testing.T) {
		di := New()
		if err := ProvideAs[ITest](di, nil); err == nil {
			t.Fatal("expected error for nil value")
		}
	})
	t.Run("rejects error interface", func(t *testing.T) {
		di := New()
		if err := ProvideAs[error](di, errors.New("boom")); err == nil {
			t.Fatal("expected error for error interface")
		}
	})
	t.Run("nil container", func(t *testing.T) {
		if err := ProvideAs[ITest](nil, &testStruct{}); err == nil {
			t.Fatal("expected error for nil container")
		}
	})
	t.Run("MustProvideAs", func(t *testing.T) {
		di := New()
		if got := MustProvideAs[ITest](di, &testStruct{strValue: "must"}); got != di {
			t.Fatal("expected the same container to be returned")
		}
		got, err := Get[ITest](di)
		if err != nil {
			t.Fatal(err)
		}
		if got.GetString() != "must" {
			t.Fatalf("expected 'must', but got %q", got.GetString())
		}
	})
}

func TestDi_Provide_reflectValue(t *testing.T) {
	t.Run("unwraps to the wrapped type, not reflect.Value", func(t *testing.T) {
		di := New()
		if err := di.Provide(reflect.ValueOf(42)); err != nil {
			t.Fatal(err)
		}
		if di.Len() != 1 {
			t.Fatalf("expected 1 provider, got %d", di.Len())
		}
		got, err := Get[int](di)
		if err != nil {
			t.Fatalf("expected the wrapped int to resolve: %v", err)
		}
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
		if Has[reflect.Value](di) {
			t.Fatal("reflect.Value itself must not be registered")
		}
	})
	t.Run("invalid reflect.Value is rejected", func(t *testing.T) {
		di := New()
		if err := di.Provide(reflect.Value{}); err == nil {
			t.Fatal("expected error for an invalid reflect.Value")
		}
		if di.Len() != 0 {
			t.Fatalf("expected 0 providers, got %d", di.Len())
		}
	})
	t.Run("reflect.Value wrapping a function provides the function", func(t *testing.T) {
		di := New()
		if err := di.Provide(reflect.ValueOf(func() string { return "unwrapped" })); err != nil {
			t.Fatal(err)
		}
		got, err := Get[string](di)
		if err != nil {
			t.Fatal(err)
		}
		if got != "unwrapped" {
			t.Fatalf("expected 'unwrapped', got %q", got)
		}
	})
}

func TestDi_MustProvide_panics_with_context(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("expected an error panic value, got %T", r)
		}
		if !errors.Is(err, ErrDuplicateProvider) {
			t.Fatalf("expected ErrDuplicateProvider in panic, got %v", err)
		}
		if !strings.Contains(err.Error(), "MustProvide") {
			t.Fatalf("expected panic to mention MustProvide, got %v", err)
		}
	}()
	New().MustProvide(1).MustProvide(2)
}
