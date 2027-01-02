# Parser test compilation and CI formatting repair — Increment 937

## Goal

Restore a compilable, gofmt-clean Parser test module using CI diagnostics, so the parser and full-package test suites can run again.

## Evidence from CI

Go CI #2858 on commit `a721445ea3c7044315b2f86460cd2ca711b89ce4` reported:
- `parser/parser_test.go` and `vm/vm_test.go` are not gofmt-clean.
- Parser test compile errors: a slice was ranged with one value but treated as a struct result; a channel was ranged with two values even though Go 1.22 channel iteration supplies one value.
- Additional lexer behavioral failures remain and are explicitly outside this narrow repair.

## Scope

- Correct the two Parser test iteration forms in the existing `parser/parser_test.go`.
- Keep tests in existing module files; no new test files.
- Inspect current `main` for remaining formatting and vet issues; do not reintroduce fixes already present in later commits.
- No production-code change unless a compile blocker requires it.

## Checklist

- [x] Inspect current main and retrieve CI job diagnostics.
- [x] Archive this plan before implementation.
- [x] Correct slice iteration and channel iteration in Parser tests.
- [ ] Ensure affected Parser test blocks are gofmt-formatted.
- [x] Re-check current VM/object test diagnostics against main; later commits already corrected the reported accessor and non-comparable Entry issues.
- [x] Update plan/status/log records.
- [x] Record CI/local validation truthfully; CI failures do not block subsequent work.

## Acceptance

Parser test source compiles past the reported range/channel errors; changes stay in existing module test files; the development record identifies remaining independent lexer/coverage failures.
