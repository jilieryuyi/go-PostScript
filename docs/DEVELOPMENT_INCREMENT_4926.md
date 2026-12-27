# Increment 4926 — tighten inline-image EI token boundaries

## Baseline
The user reported `go test ./... -json -timeout=300s` passing on parent `main` revision `a194ea07f7f0e2953917eefaacf9fa58ea18a000`. This predates the current changes.

## Problem
The inline-image terminator scanner required whitespace before `EI`, but accepted any PDF delimiter or whitespace after it. This treated sequences such as `EI/Name` as complete operator tokens even though the slash is not a whitespace separator. In arbitrary binary image payload, such byte sequences can cause premature termination and expose payload bytes to content-stream tokenization.

## Changes
- Require whitespace before `EI` and whitespace or end-of-stream after it.
- Add a regression with a false `EI/Hidden` payload sequence followed by the actual `EI` marker. The test verifies that payload content stays opaque and the following `Q` operator is retained.

## Validation
- Changes are committed on remote `main`.
- The reported full-suite pass is only a parent-revision baseline.
- Required on this exact revision: gofmt, focused inline-image terminator tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**

## Next
Continue testing the inherent binary-payload ambiguity of `EI` detection and malformed/truncated inline-image streams, while avoiding claims of perfect disambiguation where the PDF syntax itself relies on a whitespace heuristic.
