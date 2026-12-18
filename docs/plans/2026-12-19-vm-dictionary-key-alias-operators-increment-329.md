# Increment 329 — VM dictionary operators consume canonical key semantics

## Goal
Verify the object-layer dictionary key rules introduced in Increment 327/328 are consistently observable through VM dictionary operators, including string/name aliases, integer/real aliases, and null rejection.

## Audit
- put/get/known/undef delegate dictionary key handling to Dictionary.Put/Get/Delete.
- load and where delegate to DictionaryStack.Lookup/Find.
- store delegates to Find and then Put; def intentionally requires a literal name as specified by PostScript syntax.
- Existing VM tests cover scalar key kinds individually but do not verify cross-representation aliases end-to-end across the operator surface.

## Scope
- No production code change unless tests expose a real inconsistency.
- Add tests only to existing vm/vm_test.go.
- Exercise put(string) followed by get/known/load/where using name aliases.
- Exercise store with executable-name alias and integer/real cross-type alias update.
- Exercise undef with another name representation and confirm all aliases disappear.
- Verify null rejection and operand/dictionary atomicity for put/get/known/undef/load/store/where.
- Keep def's literal-name requirement unchanged.

## Checklist
- [x] Audit VM operator implementations and existing key-contract tests.
- [x] Add cross-operator string/name and integer/real alias integration coverage in existing vm/vm_test.go.
- [x] Add null-key failure and operand/dictionary preservation coverage for put/get/known/undef/load/store/where.
- [ ] Run gofmt, focused VM tests, and go test ./...; not executed. CI jobs exposed no steps/logs; runtime validation remains unverified.
- [x] Update plan, status, and development log with test-only implementation outcome and CI diagnosis.

## Validation
- A string inserted with put is retrievable and discoverable through equivalent name forms.
- store updates the existing aliased key rather than creating a second entry.
- integer/real aliases resolve to one key through VM operators.
- undef through any equivalent name removes the shared key.
- null is rejected consistently and does not consume operands or mutate dictionaries.
