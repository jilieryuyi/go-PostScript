# Increment 1070 — Parser nested BOS system-name tag fixtures

## Objective
Correct nested BOS parser fixtures that set byte 1 of subsidiary Type 3 name records to 1 to represent executability. In BOS, byte 1 is the sequence tag only on the first record; subsidiary records require zero in that field. Type 3 executability is encoded in the high bit of the record type byte.

## Scope
- Replace the erroneous `type3[1] = 1` fixture mutations in the nested/shared BOS parser tests with the executable bit on `type3[0]`.
- Keep tests grouped in the existing `parser/parser_test.go`.
- No production code change and no new test file.

## Acceptance criteria
- [ ] All affected nested/shared BOS fixtures preserve zero subsidiary tag bytes.
- [ ] Type 3 records remain executable via the type-byte high bit.
- [ ] Existing resolver ordering and nested AST expectations remain unchanged.
- [ ] Focused/full Parser and CI verification complete when runners are available.
- [ ] Update development plan, status, and log incrementally.
