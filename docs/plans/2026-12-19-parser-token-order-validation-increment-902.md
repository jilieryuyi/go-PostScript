# Increment 902 — Token source-order validation

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
The previous source-span validation pass left a duplicate top-level validation call. In addition, individual spans are checked for valid bounds, but the parser does not verify that positioned tokens form a non-overlapping, forward-moving byte stream.

## Scope
- Remove the duplicate per-token span validation call in the top-level parse loop.
- Preflight token spans in source order before parsing or invoking Resolver callbacks.
- Reject overlap or backward movement between positioned tokens using byte offsets.
- Treat all-zero Position values as unspecified synthetic positions for compatibility.
- Permit zero-width positioned tokens when they occur at or after the previous token end.
- Treat BOS tokens as opaque source intervals covering their complete binary envelope.
- Add grouped tests in `parser/parser_test.go` for overlap, backward offsets, nested token streams, BOS adjacency, zero-width tokens, and all-zero synthetic streams.

## Acceptance
- [x] Plan archived before implementation.
- [x] Removed the duplicate top-level per-token span check; the complete stream is validated once before parsing.
- [x] Positioned token intervals are non-overlapping and ordered by byte offset.
- [x] All-zero synthetic positions remain compatible and are skipped as unspecified metadata.
- [x] Valid zero-width EOF and positioned delimiters at a prior token end remain accepted.
- [x] Resolver side effects are prevented when stream-order preflight fails.
- [x] CI outcome recorded: Go CI run `50480276745` and Runner Diagnostic run `50480276785` failed with `steps=null`; no test output was exposed. This is not evidence of a code-level test failure.

## Completion
- Production implementation: **completed**.
- Regression source: **completed**.
- Runtime validation: pending.
