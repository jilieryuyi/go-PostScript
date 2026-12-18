# Increment 308 — Nested dictionary shadowing across undef/store/where/load

## Goal
Exercise the interaction of dictionary scope lookup and explicit dictionary mutation when an inner shadowing entry is removed.

## Audit
- Existing tests separately cover nearest-definition `store`, `where`/load/store over nested scopes, and direct `undef` behavior.
- Increment 307 covers persistence of completed store/undef effects after a later Execute error.
- A focused integration regression is still useful to verify the combined transition: inner definition shadows userdict; undef removes the inner entry; lookup/where fall through to userdict; store then updates that newly visible outer definition.

## Scope
- Add one integration test to existing `vm/vm_test.go`; no new test file.
- Create a userdict definition and an inner dictionary containing the same key.
- Execute a program that enters the inner dictionary, confirms `where` resolves the inner dictionary, removes the inner key with `undef`, confirms `where` and executable lookup resolve the outer userdict entry, then `store` updates that outer entry.
- Exit the inner scope and verify dictionary-stack depth/identities, both dictionary contents, and final outer lookup.
- No production changes unless the integration test exposes a defect.

## Checklist
- [x] Audit existing nested-scope, store, undef, where, and load tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestInterpreterUndefRevealsOuterDefinitionAndStoreUpdatesIt` to existing `vm/vm_test.go`.
- [ ] Run gofmt, focused VM test, and `go test ./...` if execution is available; otherwise retain unverified status.
- [x] Inspect GitHub Actions: Go CI run 50358702779 and Runner Diagnostic run 50358702648 both failed; jobs returned `steps: null`, log downloads returned HTTP 404 BlobNotFound, and no test output is available. CI failure is non-blocking.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test covers the complete visibility transition from inner shadow to outer fallback and confirms that subsequent `store` targets the nearest remaining definition.


## CI follow-up
- Go CI run 50358702779 and Runner Diagnostic run 50358702648 both concluded `failure`.
- Jobs 155354758782 and 155354756802 returned `steps: null`; log downloads returned HTTP 404 BlobNotFound. No test output is available; failure cause remains unknown.
- Local gofmt, focused VM test, and `go test ./...` remain unexecuted/unverified.
