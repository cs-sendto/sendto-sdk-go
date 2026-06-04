.PHONY: fmt test ci

fmt:
	gofmt -w .

test:
	go test ./...

ci: fmt test
