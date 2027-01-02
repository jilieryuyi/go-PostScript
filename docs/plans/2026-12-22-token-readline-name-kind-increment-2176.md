# Increment 2176 — Token/ReadLine name-kind assertions

## Findings
Bare PostScript name `x` is an executable `NameKind`, not a `LiteralNameKind`.

## Changes
- Correct the expected token kind in `TestTokenThenReadLineConsumesDeferredEOFAfterCR`.
- Correct the expected token kind in `TestTokenThenReadLineAcrossChunkedCRLF`.
- Assert `Executable == true`; preserve EOF, CR, and chunked-CRLF follow-up checks.
- The shared CR pushback test already accepts executable `NameKind` on current main.

## Progress
- [x] Update focused assertions in vm/vm_test.go.
- [ ] Run focused and full Go tests after syncing main; CI ignored.

Status: committed; local verification pending.
