# Increment 1828 — Partial shared writes invalidate EOF without hiding write errors

## Goal
Verify that a shared write which makes forward progress invalidates stale read EOF even when the write is partial, while preserving the writer's error or synthesizing io.ErrShortWrite.

## Scope
- Add table-driven coverage to the existing `object/object_test.go` using `sharedWriteCountStream`.
- Cover partial writes with an explicit writer error and partial writes with nil error.
- Verify the read-side EOF state clears, only the written prefix becomes readable, and EOF is observed again after consuming it.
- No production change or additional test file unless the regression exposes a defect.

## Progress
- [x] Add `TestReadWriteFilePartialSharedWriteClearsEOFAndPreservesWriteResult`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect hosted CI results and repair evidenced failures.

Status: regression implementation committed; execution and CI validation pending.
