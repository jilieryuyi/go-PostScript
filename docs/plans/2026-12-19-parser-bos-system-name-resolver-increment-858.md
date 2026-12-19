# Increment 858 — BOS system-name resolver integration

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress; runtime validation pending**

## Goal
Add a deterministic public-API regression for BOS system-name resolution. Cover both a resolver hit and a resolver miss in the same BOS root, including the distinct AST representation and executable semantics of ordinary system names and immediately evaluated names.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add one focused test to existing `parser/parser_test.go`.
- [ ] Build a two-record BOS source: executable Type 3 system name and Type 6 immediately evaluated system name.
- [ ] Resolve the Type 3 index and leave the Type 6 index unresolved.
- [ ] Assert resolved name kind/value/executable flag and unresolved encoded-name kind/value/executable flag.
- [ ] Update cumulative development plan, development status, and development log.
- [ ] Run formatting and tests if an execution environment becomes available; report validation honestly.

## Acceptance
- Public `ParseSourceWithSystemNameResolver` accepts the valid BOS source.
- Type 3 resolver hit becomes an executable `lexer.Name` with canonical string value.
- Type 6 resolver miss remains `lexer.EncodedName`/immediately evaluated representation with its encoded index and non-executable AST flag.
- Test is grouped in existing `parser/parser_test.go`; no new test file.
- Runtime validation status is not overstated.
