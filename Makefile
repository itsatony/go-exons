.PHONY: test lint cover build clean check fmt fmt-check vet ci-check ci-local tidy-check examples-check

# Minimum statement coverage for the module, enforced by ci-local.
#
# Set from the MEASURED baseline at v0.23.0 (90.9%) with headroom, not from an aspiration: a floor
# nobody can meet gets lowered until it means nothing, and a floor pinned to exactly today's number
# turns an honest refactor into a red build.
COVERAGE_THRESHOLD := 88

# ⛔ The linter is PINNED and run through `go run`, never as a bare `golangci-lint`.
# A bare call takes whatever is on PATH, and the shared binary on at least one of our build hosts
# is v1 — which refuses this repo's v2 configuration with "you are using a configuration file for
# golangci-lint v2 with golangci-lint v1" and fails the gate for a reason that has nothing to do
# with the code. ⭐ A gate whose verdict depends on the machine is not a gate.
GOLANGCI_LINT_VERSION := v2.12.2
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

# Run all tests with race detection
test:
	go test -v -race ./...

# Run linter (matches CI exactly)
lint:
	$(GOLANGCI_LINT) run ./...

# Run tests with coverage report
cover:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Build all packages
build:
	go build ./...

# Format code (MUTATES the working tree — never use this as a gate)
fmt:
	gofmt -s -w .

# Assert the tree is already formatted.
#
# This exists because `check` used to run `fmt`, which rewrites files and then reports success.
# A gate that passes by editing your code cannot fail on unformatted code, which is the one thing
# it was there to catch.
# examples/ is exempt: each example is its own module with its own go.mod, and .golangci.yml
# already path-excludes them. Carving them out here keeps the two exclusions in agreement.
fmt-check:
	@unformatted=$$(gofmt -s -l . | grep -v '^examples/' || true); \
	if [ -n "$$unformatted" ]; then \
		echo "ERROR: not gofmt-simplified:"; echo "$$unformatted"; exit 1; \
	fi; \
	echo "OK: gofmt clean"

# Assert go.mod/go.sum are tidy without leaving them tidied.
# The trap is load-bearing: without it an interrupt between the copy and the restore leaves a
# mutated go.mod behind, which is exactly the mutation this target exists to avoid causing.
tidy-check:
	@trap 'if [ -f go.mod.cibak ]; then mv go.mod.cibak go.mod; fi; if [ -f go.sum.cibak ]; then mv go.sum.cibak go.sum; fi' EXIT INT TERM; \
	cp go.mod go.mod.cibak; cp go.sum go.sum.cibak; \
	go mod tidy; \
	status=0; \
	if ! diff -q go.mod go.mod.cibak >/dev/null || ! diff -q go.sum go.sum.cibak >/dev/null; then \
		echo "ERROR: go.mod/go.sum are not tidy — run 'go mod tidy' and commit the result"; status=1; \
	fi; \
	mv go.mod.cibak go.mod; mv go.sum.cibak go.sum; \
	if [ $$status -eq 0 ]; then echo "OK: go.mod tidy"; fi; \
	exit $$status

# Vet code
vet:
	go vet ./...

# Run all checks (used by CI)
check: fmt vet lint test

# The local gate. Kept as close as possible to .github/workflows/ci.yml, and non-mutating
# throughout so that a green run here means the same thing a green run in CI does.
ci-local: build vet fmt-check tidy-check examples-check lint
	@echo "==> tests (race) + coverage floor $(COVERAGE_THRESHOLD)%"
	@go test -race -coverprofile=coverage.out ./...
	@total=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub(/%/,"",$$3); print $$3}'); \
	echo "==> total coverage: $$total% (floor $(COVERAGE_THRESHOLD)%)"; \
	awk -v t="$$total" -v f="$(COVERAGE_THRESHOLD)" \
		'BEGIN { if (t+0 < f+0) { printf "ERROR: coverage %.1f%% is below the %s%% floor\n", t, f; exit 1 } }'
	@echo "==> ci-local PASSED"

# Build and vet every example. Each is its own module, so `./...` never sees it: all nine had stopped
# compiling (a go.sum entry missing since a dependency was added) and no gate said so.
examples-check:
	@for d in examples/*/; do \
		[ -f "$$d/go.mod" ] || continue; \
		(cd "$$d" && go vet -mod=readonly . && go build -mod=readonly -o /dev/null .) || { echo "ERROR: $$d does not build (go mod tidy there?)"; exit 1; }; \
	done; echo "OK: every example builds"

# Validate CI workflows reference only existing paths
ci-check:
	@echo "Checking CI workflow path references..."
	@grep -rn '\./cmd/\|\.\/provider/\|\.\/storage/' .github/workflows/ 2>/dev/null && { echo "ERROR: CI workflows reference deleted paths"; exit 1; } || echo "OK: No stale path references in CI workflows"

# Clean build artifacts
clean:
	rm -rf bin/ dist/ tmp/ coverage.out coverage.html
