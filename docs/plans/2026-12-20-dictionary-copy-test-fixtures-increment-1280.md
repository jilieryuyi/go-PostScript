# Increment 1280 — dictionary copy test fixtures

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 failed `TestDictionaryCopyOperatorMalformedAndMixedOperandsAreAtomic` because valid destination fixtures use `&object.Dictionary{}` and then call `Put`; the zero-value dictionary has capacity 0.
- CI #3421 failed `TestDictionaryCopyOperatorEncodedNameIdentityIntegration` because its source dictionary is created with capacity 0 and then populated with four entries.
- These are test setup failures before the copy behavior under test. Do not weaken production validation or change dictionary capacity semantics.

## Tasks
- [x] Archive plan before edits.
- [ ] Allocate writable destination fixtures with capacity for their preserved entry.
- [ ] Give the encoded-name source dictionary capacity for all four entries.
- [ ] Keep tests grouped in `vm/vm_test.go`.
- [ ] Validate via CI; pending or cancelled runs are not passing.
