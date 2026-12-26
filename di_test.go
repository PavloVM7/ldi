// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"errors"
	"fmt"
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
		t.Fatalf("expected 1 provider, but got %d", di.providers.Len())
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

func TestDi_no_providers(t *testing.T) {
	parent := New()
	di := NewWithParent(parent).MustProvide(GetITest).MustProvide("some string")
	err := di.Invoke(func(iTest ITest) error {
		if iTest == nil {
			return fmt.Errorf("expected non nil, but got nil")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	pln := di.parent.providers.Len()
	if pln != 0 {
		t.Fatalf("expected 0 parent providers, but got %d", pln)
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

func arrayEquals[T comparable](t *testing.T, actual []T, expected []T) {
	t.Helper()
	if len(actual) != len(expected) {
		t.Fatal("expected array length to be equal", len(expected), "!=", len(actual))
	}
	for i := 0; i < len(actual); i++ {
		if actual[i] != expected[i] {
			t.Fatal("expected array value to be equal", expected[i], "!=", actual[i])
		}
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
