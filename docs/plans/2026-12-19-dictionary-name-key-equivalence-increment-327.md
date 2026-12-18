# Increment 327 — Dictionary string/name key equivalence and null rejection

## Goal
Align dictionary key handling with PostScript Language Reference third-edition semantics for names, strings, and null.

## Evidence and audit
- PLRM §3.3.9: any object except null may be a key; a string used as a key is first converted to a name, so strings and names are interchangeable.
- PLRM §3.3.8 and §8.2 eq: literal/executable attributes do not affect name equality; names compare by exact character sequence.
- Current validateDictionaryKey accepts a null object with nil payload; equalDictionaryKey distinguishes StringKind, NameKind, LiteralNameKind, and ImmediateNameKind.
- Encoded system names carry an index plus literal flag; Appendix F resolution supplies their canonical name text.

## Scope
- Extend existing object/object_test.go; no new test file.
- Reject NullKind regardless of payload in Put/Get/Delete and during CopyFrom source validation.
- Treat StringKind, NameKind, LiteralNameKind, ImmediateNameKind, and resolvable EncodedNameKind as one canonical name-key identity.
- Ignore literal/executable attributes when comparing name keys; retain case sensitivity.
- Canonicalize name-like keys to LiteralNameKind on insertion so a string key is represented as a name key.
- Reject unresolved encoded system-name indices rather than allowing keys whose identity cannot be established.
- Update old tests whose assumptions conflict with PostScript semantics.
- No broader changes to string object storage or eq operator implementation in this increment.

## Checklist
- [x] Audit current dictionary key validation/equality and inspect EncodedSystemName representation.
- [x] Add regression tests for string/name/encoded-name aliases, case sensitivity, null rejection, unresolved encoded names, and CopyFrom atomicity in existing object/object_test.go.
- [x] Implement canonical name-key conversion, ignore name literal/executable attributes, resolve encoded names, and reject null keys in object/dictionary.go.
- [x] Update existing tests that incorrectly treated name attributes as distinct or null as a valid key; retain all tests in the existing object test file.
- [ ] Run gofmt, focused object tests, and go test ./...; not executed. CI jobs exposed no steps/logs and a local git clone failed because github.com DNS resolution is unavailable; runtime validation remains unverified.
- [x] Archive implementation outcome and CI diagnosis in development status and log.
- [x] Record CI runner startup failure and local network limitation; development continues.

## Validation
- A string key and a name with identical characters must address the same entry.
- Literal, executable, and immediately evaluated name attributes do not create separate keys.
- Name matching remains case-sensitive.
- Encoded system names resolve to the same canonical character sequence as ordinary names.
- Null keys are rejected before mutation; CopyFrom with a malformed source null key leaves destination unchanged.
