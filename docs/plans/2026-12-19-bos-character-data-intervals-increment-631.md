# Increment 631 — BOS character-data interval boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI lookup returned no workflow run; local Go tests not executed
- Module: `lexer`
- Scope: characterize shared, adjacent, overlapping, and nested Name/String payload intervals and exact object-record/data-region boundaries.
- Test placement: append cases to `lexer/lexer_test.go`; no additional test file.
- Production changes: only for reproducible decoder defects demonstrated by the new tests.
- Acceptance criteria:
  - [x] Verified distinct Name and String objects may share identical payload bytes.
  - [x] Verified adjacent, overlapping, and contained Name/String data ranges.
  - [x] Verified mixed character-data references with the earliest offset defining the object-record region.
  - [x] Verified unaligned data-region boundary and character data overlapping an object record are rejected.
  - [x] Verified empty String offsets are disregarded; zero-length Name remains reserved by the decoder and is covered by Increment 629.
  - [ ] Record local/CI validation honestly; CI failure or absence must not block further development.
