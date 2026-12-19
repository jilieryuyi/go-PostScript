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
- [x] Add `TestParserConcurrentBOSMidResolutionPanicIsCached` to the existing `parser/parser_test.go` in commits `56cb968596f2ecfdd8131f2b84b2dab72de90a81` and `77ca018623dabff7fb21c393483693b683fbe0f6`.
- [x] Review goroutine synchronization: the Resolver call ledger is mutex-protected, Parse callers synchronize through a start barrier and WaitGroup, and all results are checked against the same cached error.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with exact commits and observed validation state.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and independent Lexer/Parser coverage gate when a functioning runner is available.
- [x] Inspect prior Go CI #3132 (`50518636073`): formatting check failed, test step skipped, coverage gate failed because tests were skipped, and race detector failed. Job steps were available but log download returned BlobNotFound; exact failing file/diagnostic is unavailable. The latest test commit `77ca018623dabff7fb21c393483693b683fbe0f6` has no associated workflow run at inspection time.

## Guardrails

- Do not add a separate Parser test file.
- Do not claim tests, race, vet, or coverage passed without execution evidence.
- Pending or queued CI jobs are not test results.
- CI infrastructure failures do not block the next development increment.


## Validation observations

- No local Go toolchain execution was performed through the GitHub editing connection; gofmt, focused tests, full suite, race, vet, and coverage remain unverified for Increment 1047.
- The earlier Go CI run is not a validation of the new Increment 1047 commit. Its formatter failure and race failure remain unresolved because the job log blob is unavailable; tests were skipped and coverage failure is not an independent coverage result.
