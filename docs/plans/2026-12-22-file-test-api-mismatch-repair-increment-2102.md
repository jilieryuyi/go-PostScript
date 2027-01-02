# Increment 2102 — repair File test API mismatches

## Scope
Resolve the newly reported object-package test compilation failures, and compare the lexer/VM diagnostics against current `main`.

## Changes
- [x] Update two write-only File.Write assertions to accept both return values.
- [x] Add `Write([]byte) (int, error)` methods to the typed-nil function/map/slice/channel fixtures so they satisfy `io.Writer`; their methods panic if called, preserving the test's intent that construction rejects typed-nil endpoints before I/O.
- [x] Re-scan object tests for one-result `file.Write` assignments; none remain.
- [x] Verify current lexer target has no duplicate short declarations; supplied line numbers point at the test closure/function boundary in current main.
- [x] Verify VM test file has no three-result `OperandStack.Pop()` assignments.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; blocked because the environment cannot resolve github.com for checkout.

## Status
Object test-source fixes committed. Lexer/VM diagnostics are from a stale local snapshot relative to current `main`. Runtime validation remains pending. Hosted CI is intentionally ignored.
