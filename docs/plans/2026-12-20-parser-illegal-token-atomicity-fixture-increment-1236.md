# Increment 1236 — Align parser atomicity regression fixture with its Illegal token

Date: 2026-12-20
Branch: `main`

## Evidence
The current `TestParseDiscardsPartialProgramAfterCompositePrefixFailure` fixture uses a valid, already-closed composite followed by byte `0x01`:
- `[1 2] 0x01`
- `{ 1 2 } 0x01`
- `<< /key [1] >> 0x01`
The Lexer emits `lexer.Illegal` for the trailing control byte. The Parser correctly reports `illegal token`, but the test still expects `unexpected closing delimiter ]`, a stale expectation from a different malformed-delimiter scenario. The test also checks that the completed composite prefix does not leak a partial Program and that the cursor/depth remain stable.

## Tasks
- [ ] Update the stale expected diagnostic to `illegal token` for the trailing Illegal token.
- [ ] Preserve the fixture and assertions for nil partial Program, exact failing-token cursor, depth rollback, and cached error identity.
- [ ] Keep the regression in existing `parser/parser_test.go`; no new test file.
- [ ] Verify parser tests, exact Parser 100.0% coverage, full tests, race, fuzz, and vet.

## Status
Plan archived before test modification. Runtime validation pending.
