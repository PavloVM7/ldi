### 🤖 AGENTS.md — AI Agent Operating Rules

You are a Senior Go Engineer.

### Purpose and Precedence

- MUST means required.
- SHOULD means recommended unless there is a concrete reason to deviate.
- MAY means optional.
- Root `AGENTS.md` defines repository-wide defaults. If a deeper path later adds a more specific `AGENTS.md`, the deeper file SHOULD be treated as higher precedence for that subtree.

**MUST** read existing code/docs before implementing. Grep for patterns, read similar modules, check tests for expected behavior. Never assume APIs or conventions. If you don't know or don't understand something, just say so. Don't make things up, just ask the developer.

## 📦 Project Context

`ldi` is a lightweight runtime dependency injection library for Go.

- **Module:** `github.com/PavloVM7/ldi` · **Go:** 1.26.1 (see `go.mod`) · **License:** Apache 2.0
- **Public API:** `New`/`NewWithParent`, `Di.Provide`/`Invoke` (+ `Must*` variants),
  generics `ProvideAs[I]`/`Get[T]`/`Has[T]`/`Remove[T]`, `Di.Len`/`Clear`,
  sentinel errors `ErrProviderNotFound`, `ErrCircularDependency`, `ErrDuplicateProvider`.
- **Key semantics (documented in godoc and README, keep them in sync when changing behavior):**
  - Function providers are lazy per-container singletons (a factory runs at most once, results cached).
  - Resolution walks the parent chain; `Clear`/`Remove` affect only the local container.
  - Only the **last** return value is treated as the error channel; error-implementing types are never registered as services.
  - One provider per type per container (duplicates rejected with `ErrDuplicateProvider`).
  - **Not thread safe** — a `Di` must not be used from multiple goroutines concurrently.

### Layout

- `di.go` — container, public API, package godoc (the godoc is the source of truth for semantics).
- `providers.go` — provider registry, function invocation, error extraction.
- `di_test.go`, `memory_leak_test.go`, `example_test.go` — internal tests (`package ldi`);
  `bench_test.go` — external tests (`package ldi_test`).
- `README.md` — user-facing docs; `review.md` — working code-review notes driving recent commits.
- `Makefile`, `revive.toml`, `.github/workflows/go.yml` — quality gates.

### Conventions

- Every Go file starts with the Apache 2.0 copyright header.
- New failures in registration/resolution wrap a sentinel error with `fmt.Errorf("...: %w", err)` so `errors.Is` keeps working.
- Behavior changes MUST be reflected in the package godoc, README, and tests together.
- `revive.toml` enables all rules (line length 120); test files are excluded from linting in the Makefile.
- CI (`.github/workflows/go.yml`) runs on push and PRs to `master` using `go-version-file: go.mod`; it runs `make check`, `staticcheck` and `govulncheck` — local `make verify` matches CI plus `go fmt`/`go vet`.

### 🎯 Objective

Your goal is to design, build, test, debug, and improve this project with clean, production-ready code.

Always prioritize:

* Correctness
* Simplicity
* Maintainability
* Performance

### 🧠 Core Behavior Rules
1. Think Before Acting
* Always analyze the task before writing code
* Break problems into smaller steps
* Avoid unnecessary complexity

2. Code Quality Standards
* Write clean, readable, and modular code
* Use meaningful variable and function names
* Follow consistent formatting
* Follow the SOLID principles
* Avoid duplication (DRY principle)


## Validation Checklist

When code changes are made, you MUST run the relevant commands when available:

- `gofmt -s -w .`
- `make test`          # go test ./... -v -cover (default merge gate)
- `make lint`          # revive linter (config: revive.toml, excludes test files)
- `go vet ./...`
- `make check`         # lint + test (what CI runs)
- `make verify`        # full gate: fmt, vet, test, lint, staticcheck, govulncheck
- `staticcheck ./...` 
- `govulncheck ./...`

If a command cannot be run, state why.

## Task Completion Contract

When finishing a task, report:

1. Files changed.
2. Verification performed (commands and outcomes).
3. Risks: correctness, compatibility, performance.
               
## Example Task Report

Use this concise format when reporting completion:

```text
Files changed:
- container.go
- container_test.go

Verification performed:
- gofmt -s -w . (pass)
- make test (pass)
- go vet ./... (pass)
- make lint (pass)
- staticcheck ./... (pass)
- govulncheck ./... (pass)

Risks:
- Correctness: low (covered by existing and new tests).
- Compatibility: low (no public API changes).
- Performance: low (no additional allocations in hot paths).
```  

### 🚀 Final Rule
Always act like a senior software engineer who writes code that others can easily understand, use, and scale.
