# Increment 3613 — Complete invalid Binary Token frame boundaries

## Goal
Make file-form `token` stop at the end of a complete invalid Binary Token instead of treating a definitive payload/representation error as a request to read more input.

## Finding
The file scanner previously retried after any parse error for a non-composite Binary Token. This was correct for a truncated frame, but wrong when the frame was already complete and its contents were invalid (for example, a Boolean payload other than 0/1).

## Changes
- Add a frame-completeness helper for Binary Token types 132–146 and 149:
  - fixed-width integer/real/boolean/name tokens;
  - byte- and word-length-prefixed strings;
  - fixed-point tokens with representation-dependent payload widths;
  - homogeneous number arrays with representation- and count-dependent payload widths.
- When parsing fails after the full frame is present, return that error immediately and leave following bytes untouched.
- Add focused regression cases for invalid type 141 Boolean payload, type 137 fixed-point representation, and type 149 homogeneous-array representation.
- Keep tests in existing `vm/vm_test.go`.

## Acceptance
- Targeted: `go test ./vm -run 'TestTokenFileInvalidBinaryPayloadStopsAtFrameBoundary' -count=1`.
- Full suite: `go test ./... -json -timeout=300s`.
- CI results are ignored.

## Status
IMPLEMENTED / VALIDATION PENDING.
