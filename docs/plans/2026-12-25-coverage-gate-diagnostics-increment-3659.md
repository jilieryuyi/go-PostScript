# Increment 3659 — coverage gate diagnostics

## Goal
Make the existing independent Lexer and Parser statement-coverage gate actionable when it fails, rather than reporting only a package total.

## Changes
- `coverage.sh` captures the complete `go tool cover -func` output for each package.
- The 100.0% threshold and package-level checks are unchanged.
- If a package misses the threshold, print every function whose reported coverage is not 100.0% to stderr before returning failure.
- Successful runs remain concise and print only the package total.

## Validation
- User reported `go test ./... -json -timeout=300s` passed before this increment. That does not validate shell syntax or execute the coverage gate.
- No Go tests or coverprofiles were run in this environment.
- Pending: `sh -n coverage.sh`, then `./coverage.sh` on a Go-enabled runner.
- CI results ignored.

## Status
IMPLEMENTED / VALIDATION PENDING / 90%.
