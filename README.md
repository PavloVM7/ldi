# ldi
Lightweight dependency injection

__not thread safe__

## Features

- Dependency injection with function and value providers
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

## Memory Management

Resolution tracking is cleaned up automatically after every invocation, even if
a provider panics. `Clear()` removes all providers from a container and resets
its state; parent containers are not affected, so clear those explicitly when
tearing down a chain.
