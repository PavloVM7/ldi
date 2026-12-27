.PHONY: lint
lint:
	revive -config ./revive.toml -formatter friendly \
	    -exclude di_test.go \
		-exclude memory_leak_test.go \
		-exclude example_test.go \
		-exclude bench_test.go \
		./...

.PHONY: test
test:
	go test ./... -v -cover

.PHONY: check
check: lint test

.PHONY: verify
verify:
	gofmt -s -w .
	go vet ./...
	make test
	make lint
	staticcheck ./...
	govulncheck ./...
