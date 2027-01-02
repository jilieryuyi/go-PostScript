# Increment 2188 — BOS followed by ASCII string and name

## Diagnosis
The test fixture used big-endian BOS headers and integer records for every encoding. For little-endian types 129 and 131, this made the declared extended length decode incorrectly and exceed the input. The test also assumed the BOS array always used inline children, although top-level normalization can produce a runtime `*object.Array`. Finally, bare `x` is an executable PostScript name, not a literal name.

## Changes
- Build normal and extended BOS headers in the selected byte order.
- Encode the integer record in the selected byte order.
- Validate BOS value 42 through either runtime Array or inline Children.
- Expect bare `x` as executable `NameKind`.
- Add a trailing whitespace delimiter after the name.
- Reuse `vm/vm_test.go`; no production changes or new test files.

## Validation
- [x] Test fixture and assertions corrected from the supplied failure evidence.
- [ ] Focused and full Go tests pending; CI ignored.

Commit: `c400c7c941741caf12def041022915f6734fb2b1`.
