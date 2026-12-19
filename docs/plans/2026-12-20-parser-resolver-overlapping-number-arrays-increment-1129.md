# Increment 1129 — Resolver-time isolation of overlapping homogeneous-number payloads

- **Branch:** `main`
- **Status:** planned; implementation and verification pending.
- **Gap:** Existing snapshot coverage checks overlapping `[]any` aliases at construction, while Increment 1128 covers Resolver-time mutation of overlapping `[]byte` String payloads. The parser's homogeneous-number-array path consumes `[]any` during materialization and needs the same integration guarantee.
- [ ] Add a focused regression beside the Resolver snapshot mutation tests in `parser/parser_test.go`.
- [ ] Construct two partially overlapping `[]any` views containing valid homogeneous numeric values, each used by a later `HomogeneousNumberArray` Token after an ASCII EncodedName.
- [ ] Mutate the caller's shared overlapping numeric slot inside the Resolver callback.
- [ ] Verify caller storage changes but both AST array children and retained token payloads preserve the original snapshot values.
- [ ] Verify the AST token payload views retain overlap identity, len/cap, and detached storage.
- [ ] Verify resolver call count and cached Parse result.
- [ ] Keep tests in the existing parser test file; no production changes unless a defect is exposed.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not claim unexecuted tests passed.
- [ ] Recheck Increment 1128 CI and Runner Diagnostic jobs/logs.
- [ ] Update development plan, status, and log incrementally.
