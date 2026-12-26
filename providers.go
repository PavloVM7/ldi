// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

package ldi

import (
	"fmt"
	"reflect"
)

var errTp = reflect.TypeFor[error]()

type providerType uint8

const (
	valueProviderType providerType = iota
	functionProviderType
)

type provider struct {
	providerType   providerType
	value          reflect.Value
	function       any
	parameterIndex int
	providers      providers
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

func (ps providers) addFunction(function any, parameterType reflect.Type, parameterIndex int) error {
	return ps.addProvider(parameterType, newFunctionProvider(function, parameterIndex, ps))
}

func (ps providers) addValue(value reflect.Value) error {
	return ps.addProvider(value.Type(), newValueProvider(value))
}

func (ps providers) addProvider(tp reflect.Type, prov *provider) error {
	if ps.contains(tp) {
		return fmt.Errorf("provider for type '%s' already exists", tp)
	}
	ps[tp] = prov
	return nil
}

func (ps providers) setFunctionProvidersValues(values []reflect.Value) bool {
	result := false
	for i := 0; i < len(values); i++ {
		if pr, ok := ps.getProvider(values[i].Type()); ok {
			if pr.providerType == functionProviderType {
				result = true
				pr.value = values[i]
			}
		}
	}
	return result
}

func (ps providers) Len() int {
	return len(ps)
}

func newProviders() providers {
	// initial value of the number of providers,
	// there is no point in creating a list of providers without the providers themselves
	const initialValue = 1
	return make(providers, initialValue)
}

func (p *provider) provide(di *Di) (reflect.Value, error) {
	switch p.providerType {
	case valueProviderType:
		return p.value, nil
	case functionProviderType:
		if p.value.IsValid() {
			return p.value, nil
		}

		values, err := di.innerInvoke(p.function)
		if err != nil {
			return reflect.Value{}, err
		}

		// set function result values to providers to prevent the function from being called again
		if !p.providers.setFunctionProvidersValues(values) {
			return reflect.Value{}, fmt.Errorf("values of function '%s' did not set", p.function)
		}

		return p.value, nil
	default:
		return reflect.Value{}, fmt.Errorf("unknown provider type: %d", p.providerType)
	}
}

func newFunctionProvider(function any, parameterIndex int, providers providers) *provider {
	return &provider{
		providerType:   functionProviderType,
		function:       function,
		parameterIndex: parameterIndex,
		providers:      providers,
	}
}

func newValueProvider(value reflect.Value) *provider {
	return &provider{
		providerType: valueProviderType,
		value:        value,
	}
}

func isError(tp reflect.Type) bool {
	return tp.Implements(errTp)
}

func functionCall(fnc reflect.Value, args []reflect.Value) ([]reflect.Value, error) {
	results := fnc.Call(args)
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
