# ldi
Lightweight dependency injection

__not thread safe__

## Features

- Dependency injection with function and value providers
- Interface bindings via `ProvideAs[IFace]`
- Resolve a single dependency with `Get[T]`; inspect the container with `Has[T]`, `Remove[T]` and `Len`
- Parent-child container support
- Circular dependency detection
- Sentinel errors (`ErrProviderNotFound`, `ErrCircularDependency`, `ErrDuplicateProvider`) for `errors.Is`
- Resource management with the Clear() method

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

## Semantics

- **Lazy singletons.** A function provider runs at most once: on the first
  resolution of any of its outputs its results are cached and reused, so a
  factory behaves as a per-container singleton.
- **Reflection.** Dependencies are resolved through reflection, so unknown
  parameter types surface at `Invoke`/`Get` time, not at compile time. The
  package-level generics (`ProvideAs`, `Get`, `Has`, `Remove`) recover part
  of that type safety.

## Memory Management

Resolution tracking is cleaned up automatically after every invocation, even if
a provider panics. `Clear()` removes all providers from a container and resets
its state; parent containers are not affected, so clear those explicitly when
tearing down a chain.
