# Increment 1763 — Preserve Reader errors accompanying invalid counts

## Goal
Preserve both the Reader contract violation and the host Reader's own error when a single Read call returns an invalid count and a non-nil error.

## Scope
- Apply to ordinary File.Read and the branch that combines wrapper pushback with endpoint input.
- Keep the invalid-count diagnostic visible.
- Preserve the original cause for errors.Is / errors.As inspection.
- Restore wrapper pushback after a failed combined read.
- Keep regressions with existing File endpoint contract tests in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
