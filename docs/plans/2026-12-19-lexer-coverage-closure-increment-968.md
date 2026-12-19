# Lexer statement-coverage closure — Increment 968

## Evidence

Coverage artifact from CI run 2922 (source commit `9c61d68`) reports four uncovered Lexer blocks:
- `lexer/binary.go:221-223`: a second payload-read error check after a preceding exact bounds check; the same count and size are used, so this error path is unreachable for valid internal state.
- `lexer/lexer.go:350-352`: the hex decoder error branch in `scanHexString`; scanner input validation and exact destination sizing make the branch unreachable through normal source input.
- `lexer/lexer.go:391-393`: the ASCII85 consumed-length branch; with `flush=true`, successful decode consumes the full compact input unless the destination is too small, while the current destination sizing is deliberately sufficient.
- `lexer/lexer.go:607-609`: advancing an already exhausted lexer.

## Scope

- Continue on `main`; keep Lexer tests grouped in `lexer/lexer_test.go`.
- Remove redundant, unreachable defensive checks only where the preceding invariants prove they cannot fail.
- Extract a small hex decoding helper so malformed helper input can be tested directly without weakening scanner validation.
- Add a direct EOF-advance test.
- Re-run CI and inspect its coverage artifact; do not claim 100% until the coverage gate passes.
- CI failures outside Lexer do not block this work.

## Checklist

- [x] Archive plan before implementation.
- [ ] Remove redundant homogeneous-array payload read error branch after exact bounds check.
- [ ] Make hex decode failure handling directly testable and cover it.
- [ ] Remove unreachable ASCII85 partial-consumption check or replace it with a testable invariant helper.
- [ ] Cover `advance` on EOF in the existing Lexer test group.
- [ ] Update plan/status/log and inspect fresh CI coverage.
- [ ] Confirm Lexer statement coverage reaches 100%.

## Acceptance

- No input accepted by the existing scanner is newly rejected or accepted due to this refactor.
- Hex decoding still returns a lexical error for malformed helper input.
- ASCII85 still reports decoder errors and decodes complete valid input.
- Lexer tests remain in the existing test file.
- 100% Lexer statement coverage is confirmed by the CI coverage gate, not inferred.
