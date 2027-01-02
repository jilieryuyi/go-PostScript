# Increment 2162 — Defer token EOF after a consumed whitespace terminator

## Problem
The token operator must distinguish EOF that terminates an unterminated token from EOF that is merely pending after an atomic token's whitespace terminator. In the latter case, token has already completed and must not close the file or surface a host Close error. A subsequent stream operator owns the deferred EOF and its close/error behavior.

## Change
- `scanFileToken` now reads through the non-closing EOF policy.
- If EOF is encountered after an atomic token's whitespace terminator, the terminator is excluded from parsing and the completed token is returned without closing the file.
- If EOF itself is needed to finish a token (or the stream is empty), token explicitly closes the file and propagates a Close error with the existing `vm: token: close at EOF` context.
- Comment scanning retains its prior EOF-close behavior.
- Existing grouped token → readstring/readhexstring/read and token → bytesavailable → read regressions cover the deferred EOF handoff.

## Acceptance
- [x] Distinguish delimiter-terminated token from EOF-terminated token.
- [x] Preserve close-error propagation when EOF terminates a token.
- [x] Preserve deferred EOF for subsequent readers after consumed whitespace.
- [x] Keep tests grouped in vm/vm_test.go.
- [ ] Run focused and full Go tests on synchronized main; CI ignored.

## Status
Implementation committed directly to main. Runtime validation pending.
