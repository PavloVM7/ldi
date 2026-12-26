.PHONY: lint
lint:
	revive -config ./revive.toml -formatter friendly -exclude di_test.go -exclude memory_leak_test.go ./...

.PHONY: test
test:
	go test ./... -v -race -cover

.PHONY: check
check: lint test
