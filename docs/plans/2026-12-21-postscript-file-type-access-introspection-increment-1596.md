# Increment 1596 — file object type and access introspection

## Goal
Make the newly introduced runtime File object participate correctly in PostScript type, identity, and access-check operators.

## Work items
- [x] Map FileKind to the PostScript `filetype` name in `type`.
- [x] Extend `rcheck` to reflect readable file access and closed state.
- [x] Extend `wcheck` to reflect writable file access and closed state.
- [x] Make `eq` compare File objects by runtime identity, not deep contents.
- [x] Preserve operands on malformed File payload errors.
- [x] Expose atomic File.CanRead/CanWrite capability queries so access checks cannot race a concurrent close.
- [x] Ensure read can replace the file operand with false at EOF even when the operand stack is otherwise full; if a byte is read without room for the true result, push that byte back and preserve operands.
- [x] Group tests in existing `vm/vm_test.go`; no new test file.
- [ ] Hosted CI: gofmt, full tests, Race, all three Fuzz targets, Vet, and Lexer/Parser 100% statement coverage.

## Semantics
- Read-only files pass rcheck, write-only files pass wcheck, and read-write files pass both.
- Closed files pass neither check.
- Two File objects compare equal only when they reference the same runtime File instance.
- File type name is `filetype`.
