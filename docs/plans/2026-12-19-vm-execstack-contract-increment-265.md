# Increment 265 — correct execstack contract and interpreter integration

## Goal
Bring `execstack` into conformance with the PostScript Language Reference and verify that it observes the live interpreter execution stack.

## Specification audit
Adobe PostScript Language Reference, operator details for `execstack`: the operator takes an array, writes the execution-stack objects into it with the bottommost object at index 0 and the topmost at index n-1, and returns a subarray describing the populated prefix. The execution stack remains unchanged; an undersized array raises rangecheck. Reference: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf (operator details, execstack).

## Scope
- Correct the prior implementation's incorrect operand-stack signature.
- Require a writable array operand and preserve it on failure.
- Fill the caller's array in bottom-to-top order and return a shared prefix subarray.
- Keep private VM control markers out of the language-visible snapshot.
- Cover undersized/read-only arrays and failure atomicity.
- Add interpreter integration coverage proving that pending source objects are captured while execution continues normally.
- Keep all tests in the existing `vm/vm_test.go`.

## Checklist
- [x] Verify the standard operand/result contract and array ordering against the PostScript Language Reference.
- [x] Correct `execstack` to consume an array and return its populated prefix subarray.
- [x] Add tests for order, returned subarray, marker filtering, source-stack preservation, undersized/read-only arrays, and missing execution stack.
- [x] Add interpreter integration coverage for pending program objects and continued execution.
- [x] Archive this correction and update cumulative plan/status/log.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.

## Validation
A local checkout attempt failed because the environment could not resolve github.com. Go formatting and tests therefore did not run locally. CI status is checked after the test commit; runner failures remain non-blocking and are not represented as passing tests.


## CI validation record
- Test commit: `83c50a72922e72bad80d24a7bfbc760264dfe195`.
- Go CI run `50340834943` (job `155292646045`) failed with an empty steps list.
- Runner Diagnostic run `50340834915` (job `155292643919`) failed with an empty steps list.
- Neither job executed tests. Local checkout also failed due to DNS resolution failure for github.com; gofmt, focused VM tests, and `go test ./...` remain unverified.
