# Increment 677 — Shared malformed BOS leaf error-path isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: fuzz multiple parent roots that converge on one malformed BOS leaf, then traverse a valid independent root and retry failed roots.
- Existing coverage review: deterministic tests verify malformed shared leaves and restoration of caller path marks. This increment varies malformed payload text, source positions, root ordering, and pre-existing path-map entries while asserting exact error stability.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [x] Add bounded fuzz coverage for multiple roots sharing a malformed leaf.
  - [x] Verify both root paths return identical SyntaxError message and source position.
  - [x] Verify pre-existing true/false path marks are preserved and introduced marks are removed after every failure.
  - [x] Verify a valid independent root succeeds after failures and failed roots remain reproducibly failing on retry.
  - [x] Verify the successful result retains the expected token kind/value and source positions.
  - [x] Keep tests in `parser/parser_test.go`; no production changes unless a defect is exposed.
  - [x] Update this plan and all development tracking documents.
  - [x] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.

- Implementation: `parser/parser_test.go`, `FuzzBinaryObjectNodeSharedMalformedLeafIsolation`.
- Varies malformed payload text, valid sibling scalar value, source positions, and shared-root traversal order.
- Verifies stable SyntaxError message/position across both shared roots and retry, preservation of caller-owned true/false path marks, cleanup of introduced marks, and successful parsing of an independent valid root.
- Test commit: `7ef893904a3e9570100ec47fa1b441a31d689c62`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.

- GitHub Actions for test commit `7ef893904a3e9570100ec47fa1b441a31d689c62`: Go CI run 50445913726 and Runner Diagnostic run 50445913745 failed; both job records expose empty step lists, cause unconfirmed. CI failure does not block independent development.
