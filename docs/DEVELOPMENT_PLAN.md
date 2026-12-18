

### Increment 98 — repeated empty BOS end-boundary references

- [x] Review prior nested empty-boundary coverage.
- [x] Add two distinct records referencing the same empty end boundary.
- [x] Assert independent empty materialization and preservation of sibling integer 73.
- [x] Assert AST child-slice ownership isolation by mutating one materialized node.
- [x] Archive incremental plan, log, status and coverage note.
- [ ] Execute gofmt, focused Parser test and full Go suite.
- [ ] Generate independent Lexer and Parser coverprofiles; 100.0% statement coverage remains unmeasured and unaccepted.
