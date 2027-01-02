# Increment 2788 — normalize nested control-scope test fixtures

## Goal
Make the completed operand prefix unambiguously occur after temporary dictionary setup in forall, repeat, and loop regression tests.

## Diagnosis
The loop fixture placed its expected result integer immediately before `dict`; PostScript `dict` consumes that integer as its capacity. This made the expected result disappear before the nested runtime error. The three fixtures are now normalized so dictionary setup is completed before the result under test is pushed.

## Change
- Each procedure body pushes an independent capacity integer `0`.
- Each body executes `dict begin` to establish the temporary dictionary scope.
- Only after scope setup, each body pushes its expected completed result (27852 for forall, 27842 for repeat, 27858 for loop).
- The nested executable array then raises the expected undefined-name error.
- Existing assertions for dictionary rollback, marker/pending-work cleanup, execution backing-slot clearing, caller stack/sentinel restoration, guard release, and interpreter reuse remain intact.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test files.
- No production code changes. Ignore CI.

## Checklist
- [x] Normalize forall/repeat/loop fixture ordering.
- [x] Keep the completed result independent of `dict` capacity consumption.
- [x] Preserve recovery assertions.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Status
Fixture adjustment and static semantic review complete; runtime validation pending (about 90%).

- Test commit: `81b050bcf8c3ea19784dce2472484b7fb5b75347`.