# Run linters and formatters.
lint:
    golangci-lint fmt ./...
    golangci-lint run ./...
    rumdl fmt 
    mdsf format --debug *.md
    doctoc README.md

# Run go mod tidy.
tidy:
    go mod tidy

# Check for vulnerabilities.
vuln:
    go tool govulncheck ./ ./backend/... ./internal/...

# Run tests.
test:
    go test ./...

# Check code quality.
qa: lint tidy vuln

# Check examples run correctly.
examples:
    find ./examples -mindepth 1 -type d -print0 \
      | xargs -0 -I{} sh -c 'go run {} >/dev/null 2>&1 || (echo "{} failed to execute" && exit 1)' 

# Run all test suite.
check: qa test examples
