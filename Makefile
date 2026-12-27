.PHONY: lint
lint:
	revive -config ./revive.toml -formatter friendly \
	    -exclude di_test.go \
		-exclude provide_test.go \
		-exclude resolve_test.go \
		-exclude memory_leak_test.go \
		-exclude example_test.go \
		-exclude bench_test.go \
		./...

.PHONY: test
test:
	go test ./... -v -cover

.PHONY: test-bench
test-bench:
	go test bench_test.go -v -bench=. -benchmem -count=3

.PHONY: check
check: lint test

file ?= ./di.go
.PHONY: mutate
mutate:
	go test ./... && \
	mutate4go $(file) --scan && \
	mutate4go $(file) --max-workers 3

.PHONY: verify
verify:
	gofmt -s -w . && \
	go vet ./... && \
	make test && \
	make lint
	staticcheck ./...
	govulncheck ./...
