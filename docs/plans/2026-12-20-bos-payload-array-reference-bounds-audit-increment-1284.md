# Increment 1284 — BOS payload and array-reference bounds audit

Date: 2026-12-20
Branch: `main`

## Scope
Perform a read-only safety audit of the current BOS decoder while Go CI #3430 is waiting for a hosted runner. Do not introduce speculative production changes without a reproducible defect.

## Findings
- `binaryPayloadRangeFits` widens the 32-bit offset and 16-bit length to uint64, checks `start <= payloadLength`, then checks length against the remaining range. This avoids offset-plus-length overflow and unsafe narrowing.
- Name/string slices are formed only after that range predicate succeeds; offsets are bounded by the actual payload length before conversion to host `int`.
- BOS array references are aligned before conversion. The encoded offset is uint32 and is divided by eight before conversion to `int`; the resulting index fits a 32-bit signed int. Array end is calculated in uint64 and checked against the decoded record count.
- The decoder distinguishes array references that cross character data from ordinary out-of-range references and rejects both.
- Existing regression/fuzz coverage is grouped in `lexer/lexer_test.go`, including `FuzzDecodeBinaryObjectSequenceBounds` and `FuzzBOSArrayReferenceGraphBoundaries`; no additional test file is warranted by this audit.

## Tasks
- [x] Inspect range helper and every BOS name/string offset conversion.
- [x] Inspect array-reference alignment, index conversion, and range validation.
- [x] Confirm existing module tests/fuzz targets exercise BOS reference boundaries in the existing test file.
- [x] Decide whether evidence supports a production-code change; no reproducible defect found, so no speculative edit.
- [ ] Preserve CI #3430 until runner allocation; inspect actual steps/logs once available.
- [ ] Continue independent source review while respecting the Increment 1267 baseline gate.

## Validation
- This increment is a source review only. No Go tests, coverage, Race, fuzz, or Vet were executed locally.
- CI #3430 (run `50572763541`) still targets source commit `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`; last observed state is pending with job `156048273397` queued and no steps.
- No CI pass is claimed.

## Acceptance
- No source changes unless a concrete defect is found.
- Tests remain consolidated in `lexer/lexer_test.go`.
- CI status is reported accurately.
