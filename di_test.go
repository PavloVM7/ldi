// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"errors"
	"reflect"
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

func TestDi_Invoke_private(t *testing.T) {
	parent1 := New().MustProvide("private test string")
	di := NewWithParent(parent1).MustProvide(getIPrivate)
	err := di.Invoke(func(ts iPrivate) {
		if ts.GetStringValue() != "private test string" {
			t.Fatalf("expected 'private test string', but got '%s'", ts.GetStringValue())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestDi_Invoke_two_parents(t *testing.T) {
	parent1 := New().MustProvide("test string")
	parent2 := NewWithParent(parent1).MustProvide(123)
	di := NewWithParent(parent2).MustProvide(GetITest)
	err := di.Invoke(func(ts ITest, vInt int) {
		if vInt != 123 {
			t.Fatalf("expected 123, but got %d", vInt)
		}
		if ts.GetString() != "test string" {
			t.Fatalf("expected 'test string', but got '%s'", ts.GetString())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestDi_Invoke_parent(t *testing.T) {
	parent1 := New().MustProvide("test string").MustProvide(123)
	di := NewWithParent(parent1).MustProvide(GetITest)
	err := di.Invoke(func(ts ITest, vInt int) {
		if vInt != 123 {
			t.Fatalf("expected 123, but got %d", vInt)
		}
		if ts.GetString() != "test string" {
			t.Fatalf("expected 'test string', but got '%s'", ts.GetString())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestDi_Invoke_function(t *testing.T) {
	di := New().MustProvide(GetITest).MustProvide("test string")
	err := di.Invoke(func(ts ITest) {
		if ts.GetString() != "test string" {
			t.Fatalf("expected 'test string', but got '%s'", ts.GetString())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestDi_Invoke(t *testing.T) {
	di := New().MustProvide("test string")
	err := di.Invoke(GetITest)
	if err != nil {
		t.Fatal(err)
	}
}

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

func TestDi_reentrant_invoke_detects_circular_dependency(t *testing.T) {
	di := New()
	var nestedErr error
	if err := di.Provide(func() string {
		nestedErr = di.Invoke(func(s string) {})
		return "value"
	}); err != nil {
		t.Fatal(err)
	}
	err := di.Invoke(func(s string) {
		if s != "value" {
			t.Fatalf("expected 'value', but got %q", s)
		}
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !errors.Is(nestedErr, ErrCircularDependency) {
		t.Fatalf("expected nested invoke to detect circular dependency, got %v", nestedErr)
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

func TestDi_MustInvoke_nil_slice(t *testing.T) {
	f := func() ([]int, []string) {
		return nil, nil
	}
	di := New().MustProvide(f)
	err := di.Invoke(func(ints []int) {
		if ints != nil {
			t.Fatalf("expected nil, but got %v", ints)
		}
	})
	if err != nil {
		t.Fatalf("expected nil, but got %v", err)
	}
}

func TestDi_function_many_results_parent(t *testing.T) {
	expectedInt := []int{1, 2, 3}
	expectedStr := []string{"a", "b", "c"}
	count := 0
	f := func() ([]int, []string) {
		count++
		return expectedInt, expectedStr
	}
	var (
		actualInt1 []int
		actualStr1 []string
		actualInt2 []int
		actualStr2 []string
	)

	parent := New().MustProvide(f)
	di := NewWithParent(parent).
		MustInvoke(func(ints []int, strings []string) {
			actualInt1 = ints
			actualStr1 = strings
		}).
		MustInvoke(func(ints []int) {
			actualInt2 = ints
		}).MustInvoke(func(strings []string) {
		actualStr2 = strings
	})
	if di == nil {
		t.Fatal("di expected non nil, but got nil")
	}
	if di.parent == nil {
		t.Fatal("parent expected non nil, but got nil")
	}
	arrayEquals(t, actualInt1, expectedInt)
	arrayEquals(t, actualStr1, expectedStr)
	arrayEquals(t, actualInt2, expectedInt)
	arrayEquals(t, actualStr2, expectedStr)
	if count != 1 {
		t.Fatal("expected count to be 1, but got:", count)
	}
}
func TestDi_function_many_results(t *testing.T) {
	expectedInt := []int{1, 2, 3}
	expectedStr := []string{"a", "b", "c"}
	count := 0
	f := func() ([]int, []string) {
		count++
		return expectedInt, expectedStr
	}
	var (
		actualInt1 []int
		actualStr1 []string
		actualInt2 []int
		actualStr2 []string
	)
	New().MustProvide(f).
		MustInvoke(func(ints []int, strings []string) {
			actualInt1 = ints
			actualStr1 = strings
		}).
		MustInvoke(func(ints []int) {
			actualInt2 = ints
		}).MustInvoke(func(strings []string) {
		actualStr2 = strings
	})

	arrayEquals(t, actualInt1, expectedInt)
	arrayEquals(t, actualStr1, expectedStr)
	arrayEquals(t, actualInt2, expectedInt)
	arrayEquals(t, actualStr2, expectedStr)
	if count != 1 {
		t.Fatal("expected count to be 1, but got:", count)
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

func TestDi_parent_provider_failure(t *testing.T) {
	t.Run("error from parent factory propagates to child", func(t *testing.T) {
		parent := New().MustProvide(func() (string, error) {
			return "", errors.New("boom")
		})
		di := NewWithParent(parent)
		err := di.Invoke(func(s string) {
			t.Fatal("should not reach here due to provider error")
		})
		if err == nil {
			t.Fatal("expected error, but got nil")
		}
		if !strings.Contains(err.Error(), "boom") {
			t.Fatalf("expected error containing 'boom', but got: %s", err.Error())
		}
	})
	t.Run("error from grandparent factory propagates to leaf", func(t *testing.T) {
		grandparent := New().MustProvide(func() (int, error) {
			return 0, errors.New("root cause")
		})
		di := NewWithParent(NewWithParent(grandparent))
		err := di.Invoke(func(i int) {
			t.Fatal("should not reach here due to provider error")
		})
		if err == nil || !strings.Contains(err.Error(), "root cause") {
			t.Fatalf("expected error containing 'root cause', but got: %v", err)
		}
	})
	t.Run("missing provider reported after walking the whole chain", func(t *testing.T) {
		grandparent := New()
		parent := NewWithParent(grandparent)
		di := NewWithParent(parent).MustProvide(42)
		err := di.Invoke(func(b bool) {
			t.Fatal("should not reach here due to missing provider")
		})
		if !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound, got %v", err)
		}
	})
	t.Run("failed parent resolution does not poison the parent", func(t *testing.T) {
		attempts := 0
		parent := New().MustProvide(func() (string, error) {
			attempts++
			if attempts == 1 {
				return "", errors.New("transient")
			}
			return "recovered", nil
		})
		di := NewWithParent(parent)
		if err := di.Invoke(func(string) {}); err == nil {
			t.Fatal("expected error on first invoke")
		}
		if err := di.Invoke(func(s string) {
			if s != "recovered" {
				t.Fatalf("expected 'recovered', but got %q", s)
			}
		}); err != nil {
			t.Fatalf("parent must stay usable after a failed resolution: %v", err)
		}
	})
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

func TestDi_circular_dependency_detection(t *testing.T) {
	di := New()

	// Provide function that creates A requiring B
	err := di.Provide(func(b InterfaceB) InterfaceA {
		return &testA{b: b}
	})
	if err != nil {
		t.Fatal(err)
	}

	// Provide function that creates B requiring A (circular)
	err = di.Provide(func(a InterfaceA) InterfaceB {
		return &testB{a: a}
	})
	if err != nil {
		t.Fatal(err)
	}

	// Try to resolve A - should detect circular dependency
	err = di.Invoke(func(a InterfaceA) {
		t.Fatal("should not reach here due to circular dependency")
	})

	if err == nil {
		t.Fatal("expected circular dependency error, but got nil")
	}

	if !errors.Is(err, ErrCircularDependency) {
		t.Fatalf("expected ErrCircularDependency, got %v", err)
	}
}

func TestDi_provider_panic_does_not_poison_container(t *testing.T) {
	di := New().MustProvide(func() string {
		panic("boom")
	})

	// First invoke panics inside the provider; recover so the test can continue.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected provider panic on first invoke")
			}
		}()
		_ = di.Invoke(func(s string) {})
	}()

	// A panic must not leave resolution tracking behind: the second invoke
	// has to reproduce the provider panic instead of failing with a bogus
	// circular-dependency error.
	err := func() (err error) {
		defer func() {
			if recover() != nil {
				err = nil // provider panicked again — container stayed healthy
			}
		}()
		return di.Invoke(func(s string) {})
	}()
	if err != nil {
		t.Fatalf("container poisoned after provider panic: %v", err)
	}
}

type errStruct struct {
	msg string
}

func (e *errStruct) Error() string { return e.msg }

func TestDi_typed_nil_error_result_is_not_a_failure(t *testing.T) {
	di := New().MustProvide(func() (string, error) {
		var e *errStruct // typed nil stored in the error interface
		return "ok", e
	})
	err := di.Invoke(func(s string) {
		if s != "ok" {
			t.Fatalf("expected 'ok', but got %q", s)
		}
	})
	if err != nil {
		t.Fatalf("typed nil error must not fail invoke: %v", err)
	}
}

func TestDi_typed_nil_concrete_error_result_is_not_a_failure(t *testing.T) {
	di := New().MustProvide(func() (string, *errStruct) {
		return "ok", nil
	})
	err := di.Invoke(func(s string) {
		if s != "ok" {
			t.Fatalf("expected 'ok', but got %q", s)
		}
	})
	if err != nil {
		t.Fatalf("typed nil error must not fail invoke: %v", err)
	}
}

func TestDi_error_like_result_before_last_is_not_fatal(t *testing.T) {
	di := New().MustProvide(func() (*errStruct, string) {
		return &errStruct{msg: "not fatal"}, "value"
	})
	err := di.Invoke(func(s string) {
		if s != "value" {
			t.Fatalf("expected 'value', but got %q", s)
		}
	})
	if err != nil {
		t.Fatalf("error-like result before the last one must not fail invoke: %v", err)
	}
}

func TestDi_error_result_still_fails(t *testing.T) {
	di := New().MustProvide(func() (string, error) {
		return "", errors.New("boom")
	})
	err := di.Invoke(func(s string) {
		t.Fatal("should not reach here due to provider error")
	})
	if err == nil {
		t.Fatal("expected error, but got nil")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected error containing 'boom', but got: %s", err.Error())
	}
}

func TestDi_provider_function_nil_error_result(t *testing.T) {
	di := New().MustProvide(func() (int, error) { return 42, nil })
	err := di.Invoke(func(i int) {
		if i != 42 {
			t.Fatalf("expected 42, but got %d", i)
		}
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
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

func TestGet(t *testing.T) {
	t.Run("value provider", func(t *testing.T) {
		di := New().MustProvide("hello")
		got, err := Get[string](di)
		if err != nil {
			t.Fatal(err)
		}
		if got != "hello" {
			t.Fatalf("expected 'hello', but got %q", got)
		}
	})
	t.Run("function provider is a lazy singleton", func(t *testing.T) {
		calls := 0
		di := New().MustProvide(func() string {
			calls++
			return "lazy"
		})
		for i := 0; i < 3; i++ {
			got, err := Get[string](di)
			if err != nil {
				t.Fatal(err)
			}
			if got != "lazy" {
				t.Fatalf("expected 'lazy', but got %q", got)
			}
		}
		if calls != 1 {
			t.Fatalf("expected factory to run once, but ran %d times", calls)
		}
	})
	t.Run("interface binding", func(t *testing.T) {
		di := New()
		if err := ProvideAs[ITest](di, &testStruct{strValue: "bound"}); err != nil {
			t.Fatal(err)
		}
		got, err := Get[ITest](di)
		if err != nil {
			t.Fatal(err)
		}
		if got.GetString() != "bound" {
			t.Fatalf("expected 'bound', but got %q", got.GetString())
		}
	})
	t.Run("nil interface value", func(t *testing.T) {
		di := New().MustProvide(func() ITest { return nil })
		got, err := Get[ITest](di)
		if err != nil {
			t.Fatal(err)
		}
		if got != nil {
			t.Fatalf("expected nil, but got %v", got)
		}
	})
	t.Run("resolves through parent", func(t *testing.T) {
		parent := New().MustProvide(42)
		di := NewWithParent(parent)
		got, err := Get[int](di)
		if err != nil {
			t.Fatal(err)
		}
		if got != 42 {
			t.Fatalf("expected 42, but got %d", got)
		}
	})
	t.Run("missing provider", func(t *testing.T) {
		if _, err := Get[string](New()); !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound, got %v", err)
		}
	})
	t.Run("nil container", func(t *testing.T) {
		if _, err := Get[string](nil); err == nil {
			t.Fatal("expected error for nil container")
		}
	})
}

func TestHas(t *testing.T) {
	parent := New().MustProvide("parent-value")
	di := NewWithParent(parent).MustProvide(42)
	if !Has[string](di) {
		t.Fatal("expected Has to find the parent provider")
	}
	if !Has[int](di) {
		t.Fatal("expected Has to find the local provider")
	}
	if Has[bool](di) {
		t.Fatal("expected Has to report false for an unregistered type")
	}
	if Has[string](nil) {
		t.Fatal("expected Has to report false for a nil container")
	}
}

func TestRemove(t *testing.T) {
	parent := New().MustProvide(42)
	di := NewWithParent(parent).MustProvide("local")

	if err := Remove[string](di); err != nil {
		t.Fatal(err)
	}
	if err := di.Invoke(func(s string) {}); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("expected ErrProviderNotFound after removal, got %v", err)
	}
	// Removal is local: the parent's provider must still resolve.
	if got, err := Get[int](di); err != nil || got != 42 {
		t.Fatalf("parent provider must survive the local removal: got %d, %v", got, err)
	}
	// The freed key can be re-registered locally.
	if err := di.Provide("local again"); err != nil {
		t.Fatalf("expected the type to be re-registrable, got %v", err)
	}
	if err := Remove[bool](di); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("expected ErrProviderNotFound for unknown type, got %v", err)
	}
	if err := Remove[string](nil); err == nil {
		t.Fatal("expected error for nil container")
	}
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

func TestDi_Invoke_reflect_value(t *testing.T) {
	di := New().MustProvide("reflected")
	var got string
	fn := reflect.ValueOf(func(s string) { got = s })
	if err := di.Invoke(fn); err != nil {
		t.Fatal(err)
	}
	if got != "reflected" {
		t.Fatalf("expected 'reflected', but got %q", got)
	}
}

func TestDi_notFound_errorContext(t *testing.T) {
	t.Run("Get reports the type without parameter context", func(t *testing.T) {
		_, err := Get[string](New())
		if !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound, got %v", err)
		}
		if strings.Contains(err.Error(), "parameter") {
			t.Fatalf("Get error must not mention a parameter index: %v", err)
		}
		if !strings.Contains(err.Error(), "string") {
			t.Fatalf("Get error should name the missing type: %v", err)
		}
	})
	t.Run("Invoke keeps the parameter index", func(t *testing.T) {
		err := New().Invoke(func(s string) {})
		if !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound, got %v", err)
		}
		if !strings.Contains(err.Error(), "parameter[0]") {
			t.Fatalf("Invoke error should keep the parameter index: %v", err)
		}
	})
}

func TestDi_resolutionContext(t *testing.T) {
	type cfg struct{ v string }
	type derived struct{ v string }

	t.Run("child overrides a parent factory's input", func(t *testing.T) {
		parent := New().MustProvide(func(c cfg) derived {
			return derived{v: "factory saw " + c.v}
		})
		child := NewWithParent(parent).MustProvide(cfg{v: "child"})
		got, err := Get[derived](child)
		if err != nil {
			t.Fatal(err)
		}
		if got.v != "factory saw child" {
			t.Fatalf("expected factory to see the child's cfg, got %q", got.v)
		}
	})
	t.Run("falls back to an ancestor when the child has no override", func(t *testing.T) {
		parent := New().
			MustProvide(cfg{v: "parent"}).
			MustProvide(func(c cfg) derived {
				return derived{v: "factory saw " + c.v}
			})
		child := NewWithParent(parent)
		got, err := Get[derived](child)
		if err != nil {
			t.Fatal(err)
		}
		if got.v != "factory saw parent" {
			t.Fatalf("expected factory to see the parent's cfg, got %q", got.v)
		}
	})
}

func TestDi_Invoke_stopsAtFirstFailure(t *testing.T) {
	di := New().MustProvide("ok")
	later := false
	err := di.Invoke(
		func(s string) {},       // resolves
		func(missing int) {},    // no int provider -> fails
		func() { later = true }, // must not run
	)
	if !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("expected ErrProviderNotFound, got %v", err)
	}
	if later {
		t.Fatal("a function after the failing one must not run")
	}
}

func TestDi_threeOutputFactory_runsOnce(t *testing.T) {
	calls := 0
	di := New().MustProvide(func() (int, string, bool) {
		calls++
		return 1, "a", true
	})
	if err := di.Invoke(func(i int) {}); err != nil {
		t.Fatal(err)
	}
	if err := di.Invoke(func(s string) {}); err != nil {
		t.Fatal(err)
	}
	got, err := Get[bool](di)
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("expected true")
	}
	if calls != 1 {
		t.Fatalf("expected the factory to run once, but it ran %d times", calls)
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

func TestDi_Invoke_variadic(t *testing.T) {
	t.Run("no provider yields zero variadic args", func(t *testing.T) {
		di := New()
		var got []string
		called := false
		err := di.Invoke(func(ss ...string) {
			called = true
			got = ss
		})
		if err != nil {
			t.Fatalf("variadic invoke with no provider must succeed: %v", err)
		}
		if !called {
			t.Fatal("variadic function was not called")
		}
		if len(got) != 0 {
			t.Fatalf("expected zero variadic args, got %v", got)
		}
	})

	t.Run("registered slice is injected", func(t *testing.T) {
		di := New().MustProvide([]string{"a", "b"})
		var got []string
		err := di.Invoke(func(ss ...string) {
			got = ss
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, []string{"a", "b"}) {
			t.Fatalf("expected [a b], got %v", got)
		}
	})

	t.Run("fixed and variadic parameters", func(t *testing.T) {
		di := New().MustProvide(7).MustProvide([]string{"x", "y"})
		var (
			gotN  int
			gotSS []string
		)
		err := di.Invoke(func(n int, ss ...string) {
			gotN = n
			gotSS = ss
		})
		if err != nil {
			t.Fatal(err)
		}
		if gotN != 7 {
			t.Fatalf("expected n=7, got %d", gotN)
		}
		if !slices.Equal(gotSS, []string{"x", "y"}) {
			t.Fatalf("expected [x y], got %v", gotSS)
		}
	})

	t.Run("variadic parameters of a function provider", func(t *testing.T) {
		di := New().MustProvide(func(ss ...string) int {
			return len(ss)
		})
		got, err := Get[int](di)
		if err != nil {
			t.Fatal(err)
		}
		if got != 0 {
			t.Fatalf("expected 0 variadic args, got len %d", got)
		}
	})

	t.Run("resolution error for a variadic provider propagates", func(t *testing.T) {
		// Only a missing provider is tolerated for a variadic parameter; a real
		// failure while resolving its slice provider must surface.
		di := New().MustProvide(func() ([]string, error) {
			return nil, errors.New("boom")
		})
		err := di.Invoke(func(ss ...string) {
			t.Fatal("should not reach here due to provider error")
		})
		if err == nil || !strings.Contains(err.Error(), "boom") {
			t.Fatalf("expected the provider error to propagate, got %v", err)
		}
	})
}

func TestDi_MustInvoke_panics_with_context(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("expected an error panic value, got %T", r)
		}
		if !errors.Is(err, ErrProviderNotFound) {
			t.Fatalf("expected ErrProviderNotFound in panic, got %v", err)
		}
		if !strings.Contains(err.Error(), "MustInvoke") {
			t.Fatalf("expected panic to mention MustInvoke, got %v", err)
		}
	}()
	New().MustInvoke(func(s string) {})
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
