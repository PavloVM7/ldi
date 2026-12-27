// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi_test

import (
	"testing"

	"github.com/PavloVM7/ldi"
)

const benchValue = "benchmark"

// BenchmarkInvoke_valueProvider measures the steady-state cost of resolving
// a registered value: reflection-based parameter matching plus map lookup.
func BenchmarkInvoke_valueProvider(b *testing.B) {
	di := ldi.New().MustProvide(benchValue)
	fn := func(string) {}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := di.Invoke(fn); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkInvoke_functionProvider measures resolving a function provider
// after its lazy singleton cache is populated: the factory itself runs only
// once, outside the loop.
func BenchmarkInvoke_functionProvider(b *testing.B) {
	di := ldi.New().MustProvide(func() string { return benchValue })
	fn := func(string) {}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := di.Invoke(fn); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkInvoke_parentChain measures resolution through a three-level
// parent chain where the provider lives at the root.
func BenchmarkInvoke_parentChain(b *testing.B) {
	root := ldi.New().MustProvide(benchValue)
	middle := ldi.NewWithParent(root)
	leaf := ldi.NewWithParent(middle)
	fn := func(string) {}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := leaf.Invoke(fn); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkGet measures the typed Get surface, including the generic
// instantiation and the value assertion.
func BenchmarkGet(b *testing.B) {
	di := ldi.New().MustProvide(42)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := ldi.Get[int](di); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkProvide measures container creation plus value registration.
func BenchmarkProvide(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := ldi.New().Provide(benchValue); err != nil {
			b.Fatal(err)
		}
	}
}
