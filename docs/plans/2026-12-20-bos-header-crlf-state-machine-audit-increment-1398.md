# Increment 1398 — BOS header CRLF state-machine audit

Date: 2026-12-20
Branch: `main`

## Goal
Cross-check staged BOS header reads against opaque payload advancement and ensure CRLF accounting is consistent at internal read splits, header/payload boundaries, and subsequent token positions.

## Findings
- The staged `read(n)` helper preserves raw header bytes for endian decoding while advancing the source cursor by exactly the requested byte count.
- A CR at the end of one staged read sets `pendingCR`; an LF at the beginning of the next read is consumed without counting a second line break.
- `advanceOpaque` independently handles CRLF split at chunk boundaries and clears `pendingCR` when the LF half is consumed.
- Header metadata intentionally treats isolated CR/LF-valued bytes as binary data; opaque source payload accounting treats standalone CR and LF as line breaks. This distinction is explicit in the implementation comments and is appropriate to the two regions.
- Existing tests cover four BOS encodings, staged extended-header CRLF split, CRLF wholly within staged reads, header-to-payload splits, normal/extended payload boundaries, exact token positions, and opaque advancement split fuzzing.
- No concrete defect or missing regression case was found. Adding another test would duplicate existing cross-product coverage.

## Checklist
- [x] 1398.1 Inspect staged header reader and verify raw byte slices remain independent from cursor accounting.
- [x] 1398.2 Compare pending-CR transitions with `advanceOpaque` behavior.
- [x] 1398.3 Cross-reference four-encoding normal/extended boundary tests and CRLF split fuzz coverage.
- [x] 1398.4 Confirm isolated header CR/LF metadata bytes and opaque payload line endings follow their documented distinct rules.
- [x] 1398.5 No source/test change warranted; avoid redundant tests.
- [x] 1398.6 Reconcile CI run 50601857331: still queued, test job 156138410468 has no steps; not a pass.
- [x] 1398.7 Archive this audit in development plan, status and log.

## Validation limits
CI run 50601857331 remains queued and no local Go execution is available in this session. No test, race, fuzz, vet, formatting or coverage pass is claimed.
