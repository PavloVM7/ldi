// Copyright (c) 2025 Pavlo Moisieienko. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// license which can be found in the LICENSE file.

// Package ldi implements lightweight dependency injection.
//
// Values and factory functions are registered with Provide, or bound to an
// interface type with ProvideAs, and resolved with Invoke. Single
// dependencies can be pulled with Get; Has, Remove and Len inspect the
// container.
//
// Function providers are lazy singletons: a factory runs at most once, on
// the first resolution of any of its outputs, and its results are cached for
// later resolutions.
//
// Dependencies are resolved through reflection, so wiring mistakes such as
// unknown parameter types surface at Invoke or Get time rather than at
// compile time. The package-level generics (ProvideAs, Get, Has, Remove)
// recover part of that safety by tying resolution to static types.
//
// A Di may have a parent container. Resolution walks the parent chain, so a
// container finds its own providers first and only then those of its
// ancestors. A function provider's own parameters are resolved starting from
// the container that requested it, so a child can supply or override the
// dependencies a parent factory needs. Clear and Remove affect only the
// container itself, never its ancestors.
//
// Failures are reported as errors wrapping the sentinels ErrCircularDependency,
// ErrProviderNotFound and ErrDuplicateProvider; use errors.Is to branch on
// them programmatically.
//
// A Di is not safe for concurrent use: resolution lazily evaluates function
// providers and mutates their cached state.
package ldi

import (
	"errors"
	"fmt"
	"reflect"
)

// Sentinel errors for programmatic error handling via errors.Is.
var (
	ErrCircularDependency = errors.New("circular dependency detected")
	ErrProviderNotFound   = errors.New("provider not found")
	ErrDuplicateProvider  = errors.New("provider already exists")
)

// errNilContainer is returned by the package-level helpers when no container
// is given.
var errNilContainer = errors.New("nil container")

// New creates new Di
func New() *Di {
	return NewWithParent(nil)
}

// NewWithParent creates new Di with parent
func NewWithParent(parent *Di) *Di {
	return &Di{
		providers: make(providers),
		parent:    parent,
		resolving: make(map[reflect.Type]struct{}),
	}
}

// Di provides dependency injection. The zero value is an empty, usable
// container.
type Di struct {
	providers providers
	parent    *Di
	// track in-flight provider resolutions to detect circular dependencies
	resolving map[reflect.Type]struct{}
}

// initProviders lazily creates the provider map so the zero value of Di is
// usable, exactly like a container returned by New. It is called by the
// entry points that register providers; the providers map is only ever
// written through them.
func (d *Di) initProviders() {
	if d.providers == nil {
		d.providers = make(providers)
	}
}

// MustInvoke calls the provided functions and panics with context if any
// of them fails.
func (d *Di) MustInvoke(functions ...any) *Di {
	if err := d.Invoke(functions...); err != nil {
		panic(fmt.Errorf("ldi: MustInvoke: %w", err))
	}
	return d
}

// Invoke calls the provided functions in order and returns after the first
// one fails, so later functions are not called. Each function is either a
// func value or a reflect.Value wrapping a func. A variadic parameter receives
// the registered slice of its element type when one is present, otherwise
// the function is called with zero variadic arguments. A provider may call
// Invoke re-entrantly while it is being resolved; resolution state is
// shared, so circular dependencies are still detected.
func (d *Di) Invoke(functions ...any) error {
	for _, function := range functions {
		_, err := d.innerInvoke(function)
		if err != nil {
			return err
		}
	}
	return nil
}

// MustProvide adds a new provider for the provided value and panics with
// context if it fails.
func (d *Di) MustProvide(provide any) *Di {
	if err := d.Provide(provide); err != nil {
		panic(fmt.Errorf("ldi: MustProvide: %w", err))
	}
	return d
}

// Provide adds a new provider for the provided value or function.
// Values are registered under their concrete dynamic type; use ProvideAs to
// bind a value to an interface type. Function providers are lazy: the
// function runs on the first resolution of any of its outputs and the
// results are cached, so each function provider behaves as a per-container
// singleton. A reflect.Value argument is unwrapped, so the value it wraps is
// provided rather than the reflect.Value itself.
func (d *Di) Provide(anything any) error {
	d.initProviders()
	if rv, ok := anything.(reflect.Value); ok {
		if !rv.IsValid() {
			return fmt.Errorf("can't provide invalid value '%v'", anything)
		}
		anything = rv.Interface()
	}
	val := reflect.ValueOf(anything)
	if val.Kind() == reflect.Invalid {
		return fmt.Errorf("can't provide invalid value '%v'", anything)
	}
	if val.Kind() == reflect.Func {
		if val.IsNil() {
			return fmt.Errorf("can't provide function: '%v', type: '%v'", anything, val.Type())
		}
		return d.provideFunction(anything)
	}
	return d.provideValue(val)
}

// ProvideAs registers value as a provider for the interface type I, so that
// it can be resolved by that interface with Invoke or Get. The compiler
// guarantees that the dynamic type of value implements I. I must be an
// interface type; use Provide for concrete types.
func ProvideAs[I any](di *Di, value I) error {
	if di == nil {
		return errNilContainer
	}
	di.initProviders()
	tp := reflect.TypeFor[I]()
	if tp.Kind() != reflect.Interface {
		return fmt.Errorf("can't use ProvideAs with non-interface type '%s'", tp)
	}
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return fmt.Errorf("can't provide nil value for interface '%s'", tp)
	}
	if err := rejectErrorType(tp); err != nil {
		return err
	}
	return di.providers.addValue(tp, v)
}

// MustProvideAs registers value as a provider for the interface type I and
// panics with context if it fails.
func MustProvideAs[I any](di *Di, value I) *Di {
	if err := ProvideAs[I](di, value); err != nil {
		panic(fmt.Errorf("ldi: MustProvideAs: %w", err))
	}
	return di
}

// Get resolves the value registered for type T and returns it. The lookup
// follows the parent chain; function providers are resolved and cached like
// with Invoke.
func Get[T any](di *Di) (T, error) {
	var zero T
	if di == nil {
		return zero, errNilContainer
	}
	tp := reflect.TypeFor[T]()
	v, err := di.provideParameter(di, tp)
	if err != nil {
		return zero, err
	}
	if v.Kind() == reflect.Interface && v.IsNil() {
		// A provider may legitimately resolve to a nil interface value.
		return zero, nil
	}
	resolved, ok := v.Interface().(T)
	if !ok {
		return zero, fmt.Errorf("ldi: resolved value of type '%s' is not assignable to '%s'", v.Type(), tp)
	}
	return resolved, nil
}

// Has reports whether a provider for type T is registered in di or any of
// its ancestors. It does not resolve anything.
func Has[T any](di *Di) bool {
	if di == nil {
		return false
	}
	tp := reflect.TypeFor[T]()
	for c := di; c != nil; c = c.parent {
		if c.providers.contains(tp) {
			return true
		}
	}
	return false
}

// Remove deletes the provider registered for type T from di itself;
// ancestors are not affected. It returns ErrProviderNotFound if di has no
// provider for T.
func Remove[T any](di *Di) error {
	if di == nil {
		return errNilContainer
	}
	return di.providers.remove(reflect.TypeFor[T]())
}

func (d *Di) provideFunction(function any) error {
	funcType := reflect.TypeOf(function)
	added := make([]reflect.Type, 0, funcType.NumOut())
	for i := 0; i < funcType.NumOut(); i++ {
		out := funcType.Out(i)
		if isError(out) {
			// Error outputs are the failure channel of a function, never a
			// registered service.
			continue
		}
		if err := d.providers.addFunction(function, out); err != nil {
			// A rejected function must not leave partial registrations behind.
			d.rollbackRegistrations(added)
			return fmt.Errorf("failed to add function '%s' as provider: %w", funcType, err)
		}
		added = append(added, out)
	}
	if len(added) == 0 {
		return fmt.Errorf("function '%s' must return at least one non-error value", funcType)
	}
	return nil
}

// rollbackRegistrations deletes the given types from the container, undoing
// the partial registration of a function that Provide rejected.
func (d *Di) rollbackRegistrations(types []reflect.Type) {
	for _, tp := range types {
		delete(d.providers, tp)
	}
}

func (d *Di) provideValue(value reflect.Value) error {
	valueType := value.Type()
	if err := rejectErrorType(valueType); err != nil {
		return err
	}
	return d.providers.addValue(valueType, value)
}

func (d *Di) innerInvoke(function any) ([]reflect.Value, error) {
	var functionType reflect.Type
	funcValue, ok := function.(reflect.Value)
	if ok && funcValue.IsValid() {
		functionType = funcValue.Type()
	} else {
		functionType = reflect.TypeOf(function)
		funcValue = reflect.ValueOf(function)
	}
	if functionType == nil || functionType.Kind() != reflect.Func {
		return nil, fmt.Errorf("can't invoke a non-function: %s", functionType)
	}

	parameterValues := make([]reflect.Value, 0, functionType.NumIn())
	for i := 0; i < functionType.NumIn(); i++ {
		paramValue, err := d.invokeParameter(functionType, i)
		if err != nil {
			return nil, err
		}
		parameterValues = append(parameterValues, paramValue)
	}
	return functionCall(funcValue, parameterValues)
}

// invokeParameter resolves the i-th parameter of functionType. A missing
// provider for a variadic parameter's slice type is not an error: Go allows
// calling the function with zero variadic arguments, so such a parameter
// resolves to a zero slice instead.
func (d *Di) invokeParameter(functionType reflect.Type, i int) (reflect.Value, error) {
	paramType := functionType.In(i)
	paramValue, err := d.provideParameter(d, paramType)
	if err == nil {
		return paramValue, nil
	}
	optional := functionType.IsVariadic() && i == functionType.NumIn()-1 && errors.Is(err, ErrProviderNotFound)
	if !optional {
		return reflect.Value{}, fmt.Errorf("function '%s' parameter[%d]: %w", functionType, i, err)
	}
	return reflect.Zero(paramType), nil
}

func (d *Di) provideParameter(di *Di, parameterType reflect.Type) (reflect.Value, error) {
	if _, resolving := d.resolving[parameterType]; resolving {
		return reflect.Value{}, fmt.Errorf("%w for type '%s'", ErrCircularDependency, parameterType)
	}

	prov, ok := d.providers.getProvider(parameterType)
	if !ok {
		if d.parent != nil {
			return d.parent.provideParameter(di, parameterType)
		}
		return reflect.Value{}, fmt.Errorf("%w for type '%s'", ErrProviderNotFound, parameterType)
	}

	// Lazily initialize the tracking map for a zero-value Di; this is its only
	// write site.
	if d.resolving == nil {
		d.resolving = make(map[reflect.Type]struct{})
	}
	d.resolving[parameterType] = struct{}{}
	// Clean up resolution tracking even if prov.provide panics.
	defer delete(d.resolving, parameterType)

	return prov.provide(di)
}

// Len returns the number of providers registered in di itself, excluding
// those of ancestor containers. Each registered type counts once, so a
// function returning several non-error values contributes one provider per
// output type.
func (d *Di) Len() int {
	return d.providers.Len()
}

// Clear removes all providers and resets the DI container state.
// It does not affect parent containers; clear those explicitly.
func (d *Di) Clear() {
	d.clearProvidersResolving()
}

func (d *Di) clearProvidersResolving() {
	d.providers = make(providers)
	d.resolving = make(map[reflect.Type]struct{})
}

// rejectErrorType returns an error if tp implements error: error types are
// the failure channel of function providers and are never registered as
// services. Duplicate registration is rejected in one place,
// providers.addProvider, so no other check is needed before adding.
func rejectErrorType(tp reflect.Type) error {
	if isError(tp) {
		return fmt.Errorf("couldn't provide value of type '%s'", tp)
	}
	return nil
}

// The embedded mutate4go manifest below is machine-managed JSON that always
// exceeds the line-length limit; revive is disabled for it until end of file.
//revive:disable:line-length-limit

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-12-27T18:06:33+02:00","module_hash":"ad3a444a7fc336d3684b4ec58ef4c4041fe1d6ecf0a0648b989c3c50cf1d9141","functions":[{"id":"func/New","name":"New","line":54,"end_line":56,"hash":"9c1dffa74917df68c6ec97e5d34a69e9c7eff580cebd23a98124bdaaad4096ce"},{"id":"func/NewWithParent","name":"NewWithParent","line":59,"end_line":65,"hash":"40e33c3ac671b091636649d1f6dfc9d0a802ca33a5ded159eba7b25e87428d71"},{"id":"func/Di.initProviders","name":"Di.initProviders","line":80,"end_line":84,"hash":"6796443bf8bb0071e1bfba34f3ddc727b5ded0f740e7e8b75c10ade9b7d96417"},{"id":"func/Di.MustInvoke","name":"Di.MustInvoke","line":88,"end_line":93,"hash":"c0cf60c80cd2b52f5f0e98ac934799442c53fe83bdc133958075394814e30dcc"},{"id":"func/Di.Invoke","name":"Di.Invoke","line":102,"end_line":110,"hash":"2e583a9b4bebaec0d17d1c9865d30c4fc8497e33ab697bcdaf3031d85fd37d93"},{"id":"func/Di.MustProvide","name":"Di.MustProvide","line":114,"end_line":119,"hash":"a85224c45768576688e75a3df0f76cd5ede6ebc3440e9defebb1252d2bcca24e"},{"id":"func/Di.Provide","name":"Di.Provide","line":128,"end_line":147,"hash":"3cb9b7696acb9de1982a91d4f8193441b8b0b8647becd99f799ec04e3af09093"},{"id":"func/ProvideAs","name":"ProvideAs","line":153,"end_line":170,"hash":"b4499befa4e098ff017faeea9b205f5e300aec000edc88094649322b3ec1e569"},{"id":"func/MustProvideAs","name":"MustProvideAs","line":174,"end_line":179,"hash":"a5f8de0ee74a28c3d6a7798d734070aaf2f514a2a4ea9196a63e328ba318de42"},{"id":"func/Get","name":"Get","line":184,"end_line":203,"hash":"707126c9819811cbcf01f342c7bba92f730e9e11f67632cde0126f4008a4b89c"},{"id":"func/Has","name":"Has","line":207,"end_line":218,"hash":"7ce2cb48c0e6e06943072ef414243fa60c96247e063bf04d905711e9ae0ccb28"},{"id":"func/Remove","name":"Remove","line":223,"end_line":228,"hash":"7cce912ffc35a6a4e06023328c4c2af6ad24f42bf422d3fd760d24be1c1ee681"},{"id":"func/Di.provideFunction","name":"Di.provideFunction","line":230,"end_line":251,"hash":"eba8c32b88a325e4deba72fd9c8f002cfff75aa6ae7667ee0301940f44cfe633"},{"id":"func/Di.rollbackRegistrations","name":"Di.rollbackRegistrations","line":255,"end_line":259,"hash":"dd7865376a40392cf0d2a62133ebba4503aaf4350ee9cbe5a8254a1435d0d4b6"},{"id":"func/Di.provideValue","name":"Di.provideValue","line":261,"end_line":267,"hash":"4b7859777baba63ef7812f4db4f872713ff395502a62b41c880583203097f504"},{"id":"func/Di.innerInvoke","name":"Di.innerInvoke","line":269,"end_line":291,"hash":"faf7368ed90c4d64aa4a5713d82c13af42b49a3040d890a1e9b1bd4120ee144e"},{"id":"func/Di.invokeParameter","name":"Di.invokeParameter","line":297,"end_line":308,"hash":"dec89d2eb88e414011fcfa9fe2c4d13cb9f6e26650406a4e658e860091ee96dd"},{"id":"func/Di.provideParameter","name":"Di.provideParameter","line":310,"end_line":333,"hash":"00f900e7b0e6c1b9f01c5c321ecda7023e42594d95e284fb08a4753b5ff5a57b"},{"id":"func/Di.Len","name":"Di.Len","line":339,"end_line":341,"hash":"8ba1ee34263d6465469cfb6b6e0cb376ef97d9f6bf84a6c2747295a9d2e51c9b"},{"id":"func/Di.Clear","name":"Di.Clear","line":345,"end_line":347,"hash":"1b75c2908f2feb50d66fedc1c04273f887f6dbb7a1d05b30788000874af1a4f0"},{"id":"func/Di.clearProvidersResolving","name":"Di.clearProvidersResolving","line":349,"end_line":352,"hash":"7787a509e6ee11da1b48d1ce5420f3a40636a565b27ca344753c76b5df536c2b"},{"id":"func/rejectErrorType","name":"rejectErrorType","line":358,"end_line":363,"hash":"b75d581a88c5224d5729ff5fc67aa0b3e7adaaf9412e298bc994783fd2ff2e6e"}]}
// mutate4go-manifest-end
