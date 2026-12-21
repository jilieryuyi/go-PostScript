# Increment 1741 — shared endpoint output Flush visibility to input Flush

## Goal
Lock down ordering when a ReadWrite File uses the same endpoint for input and output and that endpoint's Flush makes additional bytes readable.

## Tasks
- [x] Reuse the existing shared endpoint/File Flush test group in object/object_test.go.
- [ ] Add a small test endpoint whose Flush appends staged output to its readable stream.
- [ ] Assert File.Flush invokes output Flush before draining input, drains the newly committed bytes through EOF, and leaves the file open.
- [ ] Assert BytesAvailable and subsequent Read report stable EOF after the operation.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor hosted CI and fix evidenced failures.

## Constraints
- Continue directly on main.
- Keep tests in object/object_test.go; no new test file.
- Production changes only if the regression exposes a defect.

## Acceptance
For a shared ReadWrite endpoint, File.Flush commits staged output first and then discards all input including bytes made readable by that output flush, without closing the file.
