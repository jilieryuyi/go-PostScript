# Increment 2506 — VM Token/Readline recovery marker scope

## Goal
Verify that the readline CR-lookahead recovery marker applies to exactly the next successfully scanned file token, not merely to the next name token or to later tokens.

## Constraints
- Work directly on `main`.
- Keep related VM file-operator regressions together in `vm/vm_test.go`; do not create a new test file or fixture.
- Preserve current production behavior unless a reproducible defect is demonstrated.
- Ignore CI results; do not claim Go tests passed unless run locally.

## Checklist
- [x] Trace marker creation in `readline` and consumption in the `token` operator.
- [x] Confirm the existing regression verifies that the first recovered name is returned as a literal name.
- [x] Identify missing scope assertion: a non-name token must consume the marker, so a later name remains executable.
- [x] Add a grouped VM regression using a recovered stream containing an integer followed by a name.
- [x] Verify token values, kinds, completion flags, and file lifecycle.
- [x] Update the development plan, log, and status.
- [ ] Run the focused VM test and full Go suite locally; the connected GitHub repository interface does not provide a local Go shell, so runtime verification remains pending.

## Expected behavior
After readline fails during CR lookahead and leaves the recovery marker pending, the next `token` call scans integer `42`. The marker is consumed by that successful token even though it is not a name. A subsequent `token` call scans `dangerous` as an ordinary executable `NameKind`, not a `LiteralNameKind`.

## Status
Complete (static call-site audit and regression authoring) — the recovery marker is asserted to be consumed by the first successful token regardless of kind; runtime verification remains pending.


## Follow-up fix — CR lookahead fixture correction
- [x] Corrected the test input from the two literal bytes `\\` and `r` to an actual carriage-return escape `\r`, so the injected transient error occurs after `a` and CR as intended.
- [x] Kept `bytesToError: 2`; the reader now fails specifically during CR lookahead, then resumes at `42 dangerous `.
- [x] No production-code change; no new test or fixture.
- [ ] Runtime verification remains pending; run `go test ./vm -run '^TestReadLineRecoveryMarkerAppliesToExactlyNextToken$' -count=1` and the requested full suite locally. CI ignored.
- Commit: `e73e20a3cdecd27eb588b970f7f39701ca1acb08`.

- [x] Further hardened the fixture by constructing the byte stream explicitly (`'a', '\r', '4', '2', ...`) instead of relying on a string literal escape; this makes the CR byte unambiguous in source review.
- [ ] Focused and full Go tests remain pending; no local Go execution is available through the connected GitHub interface.
- Follow-up commit: `e339c57e1abd6f716d7cd2d25ec6ac2b8fede3f3`.
