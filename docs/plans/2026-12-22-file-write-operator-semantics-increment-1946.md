# Increment 1946 — File write operator semantics audit

## Scope
Audit the write-side PostScript file operators `write`, `writestring`, and `writehexstring`, focusing on byte encoding, file/string access, partial external I/O, returned errors, and operand-stack behavior.

## Findings
- `write` validates the file operand and integer byte range [0,255]. It consumes the byte and file operands only after exactly one byte is written successfully.
- `writestring` requires an open writable file and a readable PostScript string, and writes the original bytes unchanged.
- `writehexstring` uses the same file/string validation, emits two uppercase hexadecimal digits per source byte, and checks the encoded-size multiplication before allocation.
- The shared write helper treats an empty buffer as a no-op, propagates writer errors, and converts a short write without an error into `io.ErrShortWrite`. Operands are consumed only after the entire requested output succeeds.
- `object.File.Write` serializes access, rejects closed/non-writable files and invalid writer counts, and preserves the writer's error even when it reports that all bytes were published.
- External output cannot be rolled back. On partial output or data-plus-error, the operators retain their operands and return the error; callers must account for already-published bytes before retrying.
- Existing `vm/vm_test.go` already covers raw-byte writes, uppercase hex encoding, read-only/inaccessible operands, and short writes. Added `TestWriteStringOperatorsPreserveOperandsWhenWriterReturnsDataAndError` for both string-writing operators and `TestWriteOperatorPreservesOperandsWhenWriterReturnsDataAndError` for single-byte `write`, asserting published bytes, wrapped error identity, and operand-stack preservation.
- Tests remain grouped in `vm/vm_test.go`; no new test file was introduced.

## CI and validation
- Test-only change committed directly to `main`: `a69f3d561b977922135a79d6757677a63f185353` and `09f0ab50af3117196cb7a22de68958429b756d5a`.
- Workflow-run lookup for this commit has not yet returned a run; hosted CI acceptance remains pending.
- Earlier CI #4317 failed only at gofmt on an older source SHA. The current `vm/vm_test.go` already contains the formatting-normalized form reported by that run.
- No local Go execution is claimed. Focused/full tests, Race, configured Fuzz, Vet, and hosted CI remain pending.

## Status
Audit and regression-test addition complete; validation pending.
