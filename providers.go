// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"fmt"
	"reflect"
)

var errTp = reflect.TypeFor[error]()

type provider struct {
	value     reflect.Value
	function  any
	providers providers
}

type providers map[reflect.Type]*provider

func (ps providers) contains(tp reflect.Type) bool {
	_, ok := ps[tp]
	return ok
}

func (ps providers) getProvider(tp reflect.Type) (*provider, bool) {
	p, ok := ps[tp]
	return p, ok
}

func (ps providers) addFunction(function any, parameterType reflect.Type) error {
	return ps.addProvider(parameterType, newFunctionProvider(function, ps))
}

// addValue registers value under tp. tp normally equals value.Type(), but
// ProvideAs registers a concrete value under an interface type.
func (ps providers) addValue(tp reflect.Type, value reflect.Value) error {
	return ps.addProvider(tp, newValueProvider(value))
}

// remove deletes the provider registered for tp. It returns
// ErrProviderNotFound if ps has no provider for tp.
func (ps providers) remove(tp reflect.Type) error {
	if _, ok := ps[tp]; !ok {
		return fmt.Errorf("%w for type '%s'", ErrProviderNotFound, tp)
	}
	delete(ps, tp)
	return nil
}

func (ps providers) addProvider(tp reflect.Type, prov *provider) error {
	if _, exists := ps[tp]; exists {
		return fmt.Errorf("%w for type '%s'", ErrDuplicateProvider, tp)
	}
	ps[tp] = prov
	return nil
}

// setFunctionProvidersValues caches each result value in the function
// provider of the same type. Matching by type is sound because ps holds at
// most one provider per type (addProvider rejects duplicates), so a value of
// type T can only belong to the provider registered for T. Every non-error
// output of a registered function provider is itself registered in ps, so at
// least one value always matches. Value providers are skipped: their value
// never changes after registration.
func (ps providers) setFunctionProvidersValues(values []reflect.Value) {
	for i := 0; i < len(values); i++ {
		if pr, ok := ps.getProvider(values[i].Type()); ok && !pr.isValueProvider() {
			pr.value = values[i]
		}
	}
}

func (ps providers) Len() int {
	return len(ps)
}

func (p *provider) provide(di *Di) (reflect.Value, error) {
	if p.isValueProvider() {
		return p.value, nil
	}
	if p.value.IsValid() {
		return p.value, nil
	}

	values, err := di.innerInvoke(p.function)
	if err != nil {
		return reflect.Value{}, err
	}

	// cache function results so the function is not invoked again
	p.providers.setFunctionProvidersValues(values)

	return p.value, nil
}

// isValueProvider reports whether p holds a value registered directly rather
// than a function to be invoked lazily. A function provider's value is the
// invalid zero value until its function has run and its results are cached.
func (p *provider) isValueProvider() bool {
	return p.function == nil
}

func newFunctionProvider(function any, providers providers) *provider {
	return &provider{
		function:  function,
		providers: providers,
	}
}

func newValueProvider(value reflect.Value) *provider {
	return &provider{
		value: value,
	}
}

func isError(tp reflect.Type) bool {
	return tp.Implements(errTp)
}

func functionCall(fnc reflect.Value, args []reflect.Value) ([]reflect.Value, error) {
	var results []reflect.Value
	if fnc.Type().IsVariadic() {
		// CallSlice assigns the last argument directly to the variadic slice
		// parameter. Call would instead treat trailing arguments as individual
		// elements and reject the slice with a type mismatch.
		results = fnc.CallSlice(args)
	} else {
		results = fnc.Call(args)
	}
	if err := extractCallError(results); err != nil {
		// if an error occurs when calling a function, we are not interested in other results
		return nil, err
	}
	return results, nil
}

// extractCallError returns the error result of a function call, following the
// Go convention that the error, if any, is the last return value. Earlier
// results are ignored even if their type implements error. A nil result —
// including a typed nil such as (*myErr)(nil) — is not an error.
func extractCallError(results []reflect.Value) error {
	if len(results) == 0 {
		return nil
	}
	last := results[len(results)-1]
	if !isError(last.Type()) || isNilValue(last) {
		return nil
	}
	err, ok := last.Interface().(error)
	if !ok {
		return nil
	}
	return err
}

// isNilValue reports whether v is nil, unwrapping one level of interface so
// that a typed nil stored in an error interface is detected as well.
func isNilValue(v reflect.Value) bool {
	if !isNilable(v) {
		return false
	}
	if v.IsNil() {
		return true
	}
	if v.Kind() == reflect.Interface {
		elem := v.Elem()
		return elem.IsValid() && isNilable(elem) && elem.IsNil()
	}
	return false
}

func isNilable(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map,
		reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return true
	default:
		return false
	}
}
