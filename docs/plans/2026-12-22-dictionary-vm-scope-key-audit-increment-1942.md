# Increment 1942 — Dictionary/VM name resolution, scope, and key semantics audit

## Scope
Review canonical key identity and the interaction between DictionaryStack lookup, PostScript dictionary operators, access permissions, and failure atomicity.

## Findings
- Dictionary key identity canonicalizes string and name forms (Name, LiteralName, ImmediateName, and resolved EncodedName) to the same byte-string value. Name attributes do not affect key identity; matching remains case-sensitive.
- Integer/real mixed equality avoids rounding int64 through float64. Non-integral, NaN, infinite, and out-of-int64-range real values do not alias integer keys. Real signed zero compares equal and is normalized on insertion. Null, unsupported composite keys, unresolved encoded names, and malformed payloads are rejected.
- DictionaryStack Lookup and Find search from the top scope downward and propagate access/corruption errors instead of silently bypassing a dictionary. This is consistent with begin accepting readable dictionaries only.
- def requires a literal name and writes only to the current dictionary. store accepts the shared scalar-key contract, updates the nearest existing definition, and falls back to currentdict only when absent. load and where use the same canonical key path and nearest-scope ordering.
- begin validates the full stack and dictionary readability before pushing/consuming its operand. end and cleardictstack preserve permanent dictionary entries. currentdict pushes the current dictionary without altering scope.
- get/put/known/undef normalize string keys consistently; dictionary methods enforce key validity and read/write access. Operands are consumed only after successful lookup or mutation.
- Dictionary.CopyFrom builds a normalized candidate before replacing destination storage; invalid keys, permission errors, and capacity failures leave destination state unchanged. VM copy preserves source/destination operand semantics and returns the destination on success.
- Existing tests already cover nested shadowing, read-only inner scopes, encoded system-name aliases, numeric boundaries, key lifecycle, access matrices, capacity failures, stack atomicity, and copy identity.

## Existing regression files
- object/dictionary_test.go: dictionary key equality, access, CRUD, copy, ordering, and cycle semantics.
- object/object_test.go: broad key normalization/equivalence and copy atomicity/alias graph tests.
- vm/vm_test.go: dictionary operators, nested scopes, shadowing, aliases, access, capacity, and failure atomicity.

## Decision
No evidence-backed defect or material regression gap was identified. No speculative source or test changes were made, and no extra test files were created.

## CI and validation
- Latest visible Actions runs #5338–#5347 remain queued on earlier source SHAs.
- Go CI push filters include Go source, module files, workflows, and parser corpus; this documentation-only increment does not trigger it.
- No local Go tests were executed or claimed.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and hosted CI acceptance.

## Status
Audit complete; validation pending.
