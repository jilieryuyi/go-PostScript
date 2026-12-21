# Increment 1947 — cvs/cvrs conversion semantics audit

## Scope
Review the standard VM implementations of `cvs` and `cvrs`, especially scalar/name rendering, radix conversion, bounded destination buffers, returned prefix views, and failure atomicity.

## Findings
- `cvs` currently formats null, int64, float64 (including NaN and both infinities), booleans, executable/immediate names, literal names, and readable strings.
- Real formatting delegates to Go's shortest round-trippable `strconv.FormatFloat(..., 'g', -1, 64)`; special values are spelled `NaN`, `Infinity`, and `-Infinity`.
- Literal names receive a leading slash; executable and immediate names emit their stored name text.
- String input is read through the normal string-access validation path.
- `cvrs` validates integer input and radix [2,36], then uses signed base conversion. Existing tests cover binary, hexadecimal, base-36, negative, and MinInt64.
- `writeStringBuffer` checks writable access and capacity before mutation, writes only the result prefix, and returns a view over the same backing string. Existing tests cover buffer-tail preservation and failure atomicity.
- Added `TestCVSFormatsSupportedScalarAndNameObjects` to consolidate success-path cases for null, integer, finite/special real values, booleans, executable/immediate/literal names, and string bytes. It verifies result type, exact text, prefix-view length, and unchanged buffer suffix.
- Added `TestCVSRejectsMalformedAndUnsupportedValuesAtomically` for malformed numeric/boolean/name payloads, unsupported arrays, and unreadable strings; it verifies errors leave both operands and buffer bytes unchanged.
- Existing `TestCVSAndCVRSFailuresPreserveOperandsAndBuffer` covers too-small/read-only buffers, invalid radix/type, malformed `cvrs` radix and integer payloads, and stack/buffer preservation. Tests remain in `vm/vm_test.go`; no new test file.

## CI and validation
- Test commits: `08f4498507bb4dfedd4177638a33b06b209ed66d` , `b9dd2ce3e2cee03ba923a8c634445c8845e882d6`, and `a0709dd06caf37168baaa575e50ec7a7af8ea550`.
- Workflow lookup for the new commit has not yet returned a run.
- Earlier runs #5348 and #5349 remain queued; their jobs have not started.
- No local Go execution is claimed. Focused/full tests, gofmt, Race, configured Fuzz, Vet, and hosted CI remain pending.

## Status
Audit and regression-test addition complete; validation pending.
