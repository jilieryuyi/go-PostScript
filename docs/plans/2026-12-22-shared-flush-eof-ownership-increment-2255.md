# Increment 2255 — Reset shared EOF ownership after output Flush

## Finding
For a shared ReadWrite endpoint, writer Flush may publish new readable bytes and start a new input epoch. The previous implementation reset EOF ownership metadata only while the deferred EOF remained in pendingErr. If a caller had already delivered that EOF, pendingErr was nil and stale dataEOFOrigin/observedDataEOF metadata survived into the new epoch.

## Changes
- Reset observedDataEOF, dataEOFOrigin, and flushEOF whenever shared writer Flush is attempted, regardless of whether the prior EOF has already been delivered.
- Preserve the existing conditional clearing of pendingErr/pendingDataEOF when a deferred EOF is still pending.
- Add a regression to object/object_test.go: assign readstring ownership to data+EOF, deliver that EOF, Flush staged shared output, then require the new terminal EOF to belong to flushfile.

## Status
- [x] Source fix.
- [x] Regression test colocated in existing object/object_test.go.
- [ ] Focused object tests.
- [ ] Serial full Go test suite.
- Runtime verification pending a local environment with sufficient disk space. CI results are ignored.

## Commits
- Source: 9ae4a1f6613f3583d75bee8ee9644d1b64299080
- Test: aff0e31423351bd3a39695646e455b7f291c73a2
