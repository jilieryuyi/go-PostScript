# Increment 2169 — Terminal close race and file token name type

## Findings
- The reported token → read assertion expected a literal name for source `x`. The lexer/parser represents an unquoted PostScript name as executable `NameKind`; only `/x` is a literal name. The mixed stream-position test expectation was stale.
- The stream helper checks `IsClosed` and then calls `Read` in separate synchronized operations. A concurrent Close can win between them, causing Read to return a closed-file error despite the terminal EOF contract.

## Changes
- Normalize a Read error to EOF when the File is found terminally closed immediately afterward. A Close error from the same call that first observes EOF continues to propagate unchanged.
- Correct the mixed token/read test to expect executable `NameKind` for unquoted `x`, and explicitly assert the executable bit.
- Keep changes in existing `vm/operator.go` and `vm/vm_test.go`; no new test source file.

## Progress
- [x] Implement terminal-close race fallback.
- [x] Correct token result expectation.
- [x] Update development plan and log.
- [ ] Run focused and full Go tests locally (not executed in this increment).

**Status:** changes committed; local verification pending. CI results are intentionally ignored.
