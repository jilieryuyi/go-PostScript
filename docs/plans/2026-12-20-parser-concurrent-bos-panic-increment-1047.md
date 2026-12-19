# Increment 1047 — Concurrent BOS mid-resolution panic isolation

Date: 2026-12-20
Branch: `main`
Base: `76b07bc03f85dad0664db337f6aa1019aecd8916`

## Goal

Extend BOS Resolver panic coverage from a single Parse caller to concurrent callers sharing one Parser. A panic after an earlier BOS object has resolved must produce one cached error for every caller, without exposing a partial Program or repeating Resolver side effects.

## Scope

- Add one focused regression beside the existing BOS mid-resolution panic test in `parser/parser_test.go`.
- Use a two-entry BOS sequence: the first encoded name resolves; the second Resolver callback panics.
- Start multiple Parse callers concurrently against the same Parser.
- Assert every caller receives nil Program and the identical `*ResolverPanicError`; preserve the original panic value.
- Assert Resolver callback order/count is exactly once per encoded-name occurrence, nesting depth returns to zero, and later cached calls do not invoke Resolver again.
- Keep all Parser tests in the existing module test file; no new test file.
- No production-code change unless the regression demonstrates a defect.

## Checklist

- [x] Inspect current main, existing BOS panic coverage, Parse single-flight behavior, and latest CI state.
- [x] Archive this incremental plan before implementation.
- [ ] Add the concurrent BOS panic regression to `parser/parser_test.go`.
- [ ] Review goroutine synchronization and assertions for race-safe test behavior.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and the development log with exact commit and observed validation state.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and independent Lexer/Parser coverage gate when a functioning runner is available.
- [ ] Inspect the new commit's Go CI and Runner Diagnostic jobs/logs; distinguish queued runner infrastructure from code failures.

## Guardrails

- Do not add a separate Parser test file.
- Do not claim tests, race, vet, or coverage passed without execution evidence.
- Pending or queued CI jobs are not test results.
- CI infrastructure failures do not block the next development increment.
