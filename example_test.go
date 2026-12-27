// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"errors"
	"fmt"
)

// greeter is a service interface resolved through the container.
type greeter interface {
	Greet() string
}

type englishGreeter struct{}

func (englishGreeter) Greet() string { return "hello" }

// Example shows the basic workflow: register values and factory functions
// with Provide, then resolve them inside Invoke.
func Example() {
	di := New().MustProvide("world")
	if err := di.Invoke(func(name string) {
		fmt.Println("hello,", name)
	}); err != nil {
		panic(err)
	}
	// Output: hello, world
}

// ExampleProvideAs binds a value to an interface type, so that it can be
// resolved by that interface with Invoke or Get.
func ExampleProvideAs() {
	di := New()
	if err := ProvideAs[greeter](di, englishGreeter{}); err != nil {
		panic(err)
	}
	if err := di.Invoke(func(g greeter) {
		fmt.Println(g.Greet())
	}); err != nil {
		panic(err)
	}
	// Output: hello
}

// ExampleGet pulls a single dependency without wrapping it in a function.
func ExampleGet() {
	di := New().MustProvide(42)
	answer, err := Get[int](di)
	if err != nil {
		panic(err)
	}
	fmt.Println("the answer is", answer)
	// Output: the answer is 42
}

// ExampleDi_Invoke shows error handling: failures wrap the package's
// sentinel errors, so errors.Is branches on them programmatically.
func ExampleDi_Invoke() {
	di := New()
	err := di.Invoke(func(g greeter) {
		fmt.Println(g.Greet())
	})
	if errors.Is(err, ErrProviderNotFound) {
		fmt.Println("no greeter registered")
	}
	// Output: no greeter registered
}
