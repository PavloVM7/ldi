# ldi

[![Release](https://img.shields.io/github/v/release/PavloVM7/ldi)](https://github.com/PavloVM7/ldi/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/PavloVM7/ldi/go.yml?branch=master)](https://github.com/PavloVM7/ldi/actions/workflows/go.yml)

Lightweight dependency injection

__Not thread safe__: a `Di` must not be used from multiple goroutines
concurrently — resolution lazily evaluates function providers and mutates
their cached state.

## Features

- Dependency injection with function and value providers
- Interface bindings via `ProvideAs[IFace]`
- Resolve a single dependency with `Get[T]`; inspect the container with `Has[T]`, `Remove[T]` and `Len`
- Parent-child container support
- Circular dependency detection
- Sentinel errors (`ErrProviderNotFound`, `ErrCircularDependency`, `ErrDuplicateProvider`) for `errors.Is`
- Resource management with the Clear() method

## Why ldi?

Go has several DI approaches; ldi deliberately takes the smallest one:

- **`google/wire`** — compile-time, code-generated injectors. Fully type-safe
  with no runtime cost, but wiring changes require regenerating code.
- **`uber-go/fx`** / **`samber/do`** — runtime containers bundled with an
  application framework: lifecycle management, modules, health checks,
  graceful shutdown. More capable, more conventions to learn.
- **`ldi`** — a minimal runtime container: `Provide`, `ProvideAs`, `Get`,
  `Invoke`, parent-child containers, circular-dependency detection and
  sentinel errors. No code generation, no lifecycle management; wiring
  mistakes surface at runtime through reflection.

Reach for ldi when you want a small container for a service, tool or test
rather than an application framework.

## Usage

```go
di := New().
	MustProvide("config value").
	MustProvide(func(cfg string) Database {
        return NewDatabase(cfg)
    })

err := di.Invoke(func(db Database) {
    // use database
})
```

`Database` is an interface, so it cannot be registered as a plain value —
it must come from a factory function like above, or be bound with
`ProvideAs` (see [Interface bindings](#interface-bindings)).

### Interface bindings

`Provide` registers values under their **concrete** type. To resolve a
dependency by interface type, bind it with `ProvideAs`, or register a factory
function whose return type is the interface (the only way for values you do
not own):

```go
// Bind an existing value to an interface type.
if err := ProvideAs[Database](di, NewDatabase(cfg)); err != nil {
    // handle error
}

// Or register a factory returning the interface.
di.MustProvide(func(cfg string) Database { return NewDatabase(cfg) })

err := di.Invoke(func(db Database) {
    // use database
})
```

### Pulling a single dependency

```go
db, err := Get[Database](di)
```

## Error handling

Registration and resolution failures wrap the sentinel errors
`ErrProviderNotFound`, `ErrCircularDependency` and `ErrDuplicateProvider`,
so callers can branch programmatically with `errors.Is`:

```go
if _, err := Get[Database](di); err != nil {
	switch {
	case errors.Is(err, ErrProviderNotFound):
		// nothing registered for Database in this container or its ancestors
	case errors.Is(err, ErrCircularDependency):
		// a provider (indirectly) depends on itself
	default:
		// duplicate registration, invalid argument, provider failure, ...
	}
}
```

Failures outside registration and resolution (e.g. passing a non-function
to `Invoke`) are plain errors without a sentinel.

## Semantics

- **Lazy singletons.** A function provider runs at most once: on the first
  resolution of any of its outputs its results are cached and reused, so a
  factory behaves as a per-container singleton.
- **Reflection.** Dependencies are resolved through reflection, so unknown
  parameter types surface at `Invoke`/`Get` time, not at compile time. The
  package-level generics (`ProvideAs`, `Get`, `Has`, `Remove`) recover part
  of that type safety.
- **Variadic parameters.** An `Invoke` function may end in `...T`: it
  receives the registered `[]T` provider when one is present, otherwise it
  runs with zero variadic arguments instead of failing.
- **Child overrides.** A function provider's parameters are resolved from
  the container you call `Invoke`/`Get` on, walking up the parent chain —
  so a child can supply or override the dependencies a parent factory needs.

## Memory Management

Resolution tracking is cleaned up automatically after every invocation, even if
a provider panics. `Clear()` removes all providers from a container and resets
its state; parent containers are not affected, so clear those explicitly when
tearing down a chain.
