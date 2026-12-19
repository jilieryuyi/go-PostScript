# Increment 865 — Validate BOS name records before resolver callbacks

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Avoid invoking externally supplied system-name resolvers for malformed Type 3/6 BOS records. Resolver callbacks must run only after the record's structural metadata and payload shape have passed validation.

## Plan
- [x] Archive this plan before implementation.
- [x] Move Parser-side Type 3/6 resolver invocation after record metadata/payload validation.
- [x] Preserve callback ordering for valid expanded occurrences and shared Type 9 references.
- [x] Add a regression to existing `parser/parser_test.go` proving malformed Type 3/6 metadata does not invoke the resolver.
- [x] Cover both Type 3 and Type 6 malformed metadata in the same test.
- [ ] Update cumulative development plan, status, and log.
- [ ] Check CI workflow runs; report that runtime tests remain unexecuted if no execution environment is available.

## Acceptance
- Invalid Type 3/6 records return the existing structural error without invoking the resolver.
- Valid shared Type 3/6 records still resolve once per expanded AST occurrence.
- Existing Lexer resolver behavior is unchanged.
- No new test file is created.
