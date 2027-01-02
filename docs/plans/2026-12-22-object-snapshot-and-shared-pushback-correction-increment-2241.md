# Increment 2241 — Empty composite snapshots and shared-file pushback

Date: 2026-12-22

## Scope

Resolve the reported object-package regressions and the VM test build failure without creating another test file. Keep related object semantics grouped in `object/object_test.go` and VM lifecycle tests in `vm/vm_test.go`.

## Changes

- Empty `Array.Values`, `Array.ExecutableValues`, `String.Bytes`, and `String.ExecutableBytes` now return a nil empty snapshot with nil error after permission validation. Nil receivers and denied access continue returning errors.
- A queued `UnreadByte` is returned as the sole result of the next `File.Read`, even when the caller's buffer has spare capacity and a shared writer has appended data. Appended bytes remain available to the next Read.
- Removed obsolete `sharedWriteAfterPushback` continuation state and its unreachable read path.
- Updated existing shared endpoint tests to assert pushback-first, separate subsequent reads.
- Removed the obsolete VM regression that directly called the deleted deferred-EOF auto-close helper and contradicted the caller-owned EOF contract. The current string-reader ownership tests remain.

## Progress

- [x] Empty snapshot semantics fixed across all four snapshot APIs.
- [x] Shared endpoint pushback ordering fixed and state simplified.
- [x] Related object tests updated in the existing test file.
- [x] Stale VM helper test removed; no new test file created.
- [x] Development plan updated.
- [ ] Focused and full Go tests pending; local Go execution is not available in this environment. CI is intentionally ignored.

## Commits

- `f6ffff943838e4570f1098875fb04c6a5cd5f4c5` — Preserve nil snapshots for empty composites
- `df8f4b78362ae92632db02a15f05b1888c4cbcbe` — Return shared-file pushback before appended data
- `fab9028775212b228f785f49b4841ea26cac03b2` — Remove obsolete deferred EOF auto-close test
- `49c2919d94f43807621fa715b49d604176f85df1` — Align shared endpoint tests with one-byte pushback reads
- `658587c75ea680241cf971db9547732908fcf511` — Handle empty executable snapshots consistently
- `6315e138fdf154687bb16e24c255910e37dec5cc` — Remove unreachable shared pushback read path
- `1ff219517c13fd1d5f765e5634eead480680d65a` — Remove obsolete shared pushback continuation state
- `293863fef40ea58ec9e2ab44dc8924220904d242` — Preserve non-shared pushback read recovery


## Repeated failure-report audit

The latest supplied 8-failure report matches assertions and build references that have already been corrected on `main`. Rechecked at HEAD `ebba7977fb2057071ed175e5b5e7750f7bc79e93`:

- All four empty snapshot APIs return `nil, nil` for accessible empty values, after access validation.
- The shared ReadWrite pushback branch returns the pushed-back byte alone; the appended byte remains for the next call.
- The grouped regression test in `object/object_test.go` asserts separate reads for `a` and `b`.
- `vm/vm_test.go` contains zero references to `readStreamByteWithDeferredEOFClose`.
- Therefore this failure output is from a stale checkout or stale test execution, not the current main tree. No additional production change is warranted based on this repeated report.
- [ ] User-side focused/full test rerun against the exact HEAD above remains pending; this environment cannot execute Go tests. CI remains ignored.


## Increment 2243 — Deferred EOF close propagation and regression alignment
- [x] Preserve caller-owned file openness when EOF is discovered by a later read, while propagating terminal close errors when the reader returned data and EOF together and the string reader consumes that deferred EOF.
- [x] Keep readstring/readhexstring updates atomic on deferred-EOF close failure: destination and operand stack are unchanged.
- [x] Align the VM shared-endpoint test with the established one-byte pushback contract already asserted by object tests.
- [x] Align the empty anchorsearch prefix assertion with the nil empty snapshot contract.
- [ ] Focused/full Go tests pending; this environment cannot execute Go tests. CI ignored.


## Increment 2244 — Re-audit repeated EOF/search/pushback report
- [x] Verified current `vm/operator.go` includes deferred-data-EOF detection and propagates `File.Close()` errors in both `readstring` and `readhexstring`.
- [x] Verified the anchorsearch binary-prefix case expects a nil empty prefix.
- [x] Verified the shared ReadWrite endpoint VM test expects pushback `a` on the first Read and appended `bc` on the next Read.
- [x] Confirmed the supplied output still reports the superseded expectations (nil close error, prior anchorsearch assertion, and a single `abc` read); it does not describe the current `main` test source.
- [ ] Await a fresh test run after synchronizing the working tree to the exact current `main` HEAD `a26b00741172dd88c503e133dfc371c29bf4a5a4`. Do not add speculative changes to already-correct code.
- Go tests were not executable in this environment; CI ignored.


## Increment 2245 — Preserve ownership of inherited deferred EOF
- [x] Capture whether deferred data+EOF already exists when readstring/readhexstring begins.
- [x] Do not close a caller-owned file when the deferred EOF was inherited from an earlier token/readline operation.
- [x] Continue propagating close errors when the current string-reader invocation consumes input that itself deferred EOF.
- [x] Confirm existing VM regression tests cover token-to-string-reader, readline-to-string-reader, and current-operation partial EOF close-error behavior.
- [ ] Focused/full Go tests pending; local Go execution unavailable. CI ignored.


## Increment 2246 — Persist data-bearing EOF provenance
- [x] Add a file-level sticky marker for a reader returning data and io.EOF together.
- [x] Preserve the marker after the deferred EOF is delivered so later operators can recognize inherited EOF ownership.
- [x] Reset the marker when a shared endpoint successfully appends new input and when the file closes.
- [x] Make readstring/readhexstring snapshot the persistent provenance marker at entry.
- [ ] Focused/full Go tests pending; local Go execution unavailable. CI ignored.

- [x] Follow-up audit: also mark data-bearing EOF in the direct `File.Read` path (not only the pushback-read path), covering one-byte/chunked readers that return `n > 0, io.EOF` directly.

 
## Increment 2247 — Attribute deferred EOF to its producing operator
- [x] Replace the ambiguous sticky EOF boolean as the ownership decision with a persistent operator-origin marker.
- [x] Record the operator that receives the final data byte together with deferred EOF.
- [x] Let the same string-reader operator complete/close EOF on a later invocation after an exact destination fill.
- [x] Keep token/readline-origin deferred EOF caller-owned when a string reader observes it.
- [x] Restore close-on-immediate-EOF for string readers when no upstream operator owns the EOF.
- [ ] Focused/full Go tests pending; local Go execution unavailable. CI ignored.

 
## Increment 2247 — Deferred EOF producer ownership (follow-up)
- [x] Record data-bearing EOF against the operator that consumed the final byte.
- [x] Record EOF intentionally observed by non-closing lookahead (notably readline CR lookahead).
- [x] String readers close immediate EOF and EOF owned by their own earlier exact-fill invocation, but leave token/readline-owned EOF open.
- [x] Reset EOF ownership when shared endpoints receive new input, including after the previous EOF has already been delivered.
- [ ] Focused/full Go tests pending; local Go execution unavailable. CI ignored.

 
## Increment 2248 — Correct producer comparisons and explicit upstream stamps
- [x] Correct readstring's inherited-EOF comparison to exclude readstring itself (not readhexstring).
- [x] Explicitly stamp token ownership when a completed atomic token leaves deferred EOF pending.
- [x] Explicitly stamp readline ownership when its terminating line byte carries deferred EOF.
- [x] Reuse existing token/readline-to-string-reader lifecycle regression tests.
- [ ] Focused/full Go tests pending; local Go execution unavailable. CI ignored.
