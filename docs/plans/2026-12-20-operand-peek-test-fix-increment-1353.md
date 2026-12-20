# Increment 1353 — Correct OperandStack Peek test coverage

Date: 2026-12-20  
Branch: `main`

## Reason

A focused review of the consolidated VM test file found that the assertion labelled “Peek top” reads `stack.values[len(stack.values)-1]` directly and reports the stale constructor `err` variable. This never calls `OperandStack.Peek`, so the test name/message overstates the behavior it validates.

## Implementation plan

- [x] Confirm `OperandStack.Peek(depth)` exists and returns `(object.Object, error)` in `vm/vm.go`.
- [x] Confirm the first stack boundary test currently bypasses Peek while claiming to test it.
- [x] Replace only that assertion with an actual `stack.Peek(0)` call and report its returned error.
- [x] Keep all VM tests consolidated in `vm/vm_test.go`; do not add a new test file.
- [ ] Recheck the canonical CI run after the source commit.
- [ ] If the runner starts, inspect logs and fix only failures reproduced on that revision; complete tests, coverage, race, fuzz and vet.

## CI context

Canonical CI #3513 (run 50587078538) remains queued for source SHA `79cb02931297d5a954613daac3827827d317a59d`, with no job steps or logs. The targeted test correction is justified independently by the test/API mismatch; it will create a new source revision and may supersede the stale queued run.

## Acceptance

The test must invoke the public `Peek(0)` API and assert both the returned top value and the returned error. Static review is not considered execution validation.
