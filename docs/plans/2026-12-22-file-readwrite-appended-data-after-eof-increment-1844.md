# Increment 1844 — read shared-endpoint data appended after EOF

## Goal
Verify that a successful write to a shared ReadWrite endpoint reopens the readable stream after EOF has been observed.

## Changes
- Reuse bytes.Buffer as both reader and writer and object/object_test.go.
- Consume the original byte and explicitly observe EOF.
- Append a byte through File.Write.
- Verify the shared-endpoint EOF latch is cleared, the appended byte is readable, and EOF is observed again after exhaustion.
- No production change and no additional test file.

## Progress
- [x] Add regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
