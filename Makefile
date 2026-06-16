lint:
	golangci-lint run

test:
	go test ./service

check:
	$(MAKE) test
	$(MAKE) lint