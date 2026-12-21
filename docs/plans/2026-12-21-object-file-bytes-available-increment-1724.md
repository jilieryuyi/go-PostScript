# Increment 1724 — BytesAvailable state consistency

## Scope
Verify availability reporting across buffered readers, pushback, shared-endpoint writes, and EOF transitions.

## Changes
- Added coverage that bufio.Reader.Buffered bytes are reflected by BytesAvailable before and after consumption.
- Extended shared-endpoint pushback/write coverage to assert that pending pushback and newly appended bytes are both counted.
- Reformatted the adjacent shared endpoint test block for standard Go formatting.
- Kept all tests in object/object_test.go; no new test file.
- No production behavior change was indicated by the audit.

## Acceptance
- [x] Buffered reader availability regression.
- [x] Pushback plus shared append availability regression.
- [x] Zero-byte write preserves observed EOF regression.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes if needed.

## Status
Regression coverage committed to main; execution and CI pending.
