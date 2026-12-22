# Increment 2178 — Token/ReadLine CR failure report reconciliation

## Findings
- The current `main` head is `7a2b93b0ef609ebddb7637810be176267174609d`.
- `TestTokenThenReadLineConsumesDeferredEOFAfterCR` and `TestTokenThenReadLineAcrossChunkedCRLF` currently assert an executable `NameKind` with value `x`, plus Boolean true. This matches the object values printed in the reported failures; those values alone cannot trigger the current assertions.
- `TestTokenAndReadLineOperatorsShareCRPushback/token_consumes_CR_delimiter_before_readline` currently uses the atomic source `x\rZ\n`. The reported empty line corresponds to the older composite-string fixture `(x)\rZ\n`, where the string token ends at `)` and leaves CR for readline.
- Current `vm/operator.go` consumes the CR terminator of an atomic token and leaves the next byte for the next operator; readline's bare-CR lookahead only pushes back a non-LF byte.

## Changes
- No runtime change is justified by this report: current `main` already contains the matching test corrections and the intended scanner behavior.
- Preserve the grouped regression tests in `vm/vm_test.go`; do not add another test file.

## Progress
- [x] Inspect current main ref and relevant source/test assertions.
- [x] Reconcile the three reported failure dumps with current main.
- [x] Archive this diagnosis and update the development plan/status/log.
- [ ] Re-run the focused Token/ReadLine tests and full Go suite from a worktree synchronized to this exact main head; execution is not available in this GitHub-only workflow.
- [x] Ignore CI results as requested.

Status: diagnosis and remote-source reconciliation complete; runtime validation pending.
