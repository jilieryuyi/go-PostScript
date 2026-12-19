# Increment 785 — Binary Object Sequence graph boundaries and mixed streams

- [x] Inspect parser materialization rules and lexer binary graph data structures.
- [x] Archive this plan on main before implementation.
- [ ] Add fuzz/property coverage to existing `parser/parser_test.go`; do not create another test file.
- [ ] Cover valid binary array graphs adjacent to text atoms and text composites, preserving top-level ordering and node kinds.
- [ ] Cover malformed binary object payloads and array references (out-of-range, negative, inconsistent metadata, unsupported type); assert error location and parser rollback.
- [ ] Cover shared references and recursive/cyclic references, including depth-limit enforcement on cycle-closing nodes.
- [ ] Cover binary graph depth at the configured boundary and one level beyond.
- [ ] Keep production code unchanged unless tests establish a reproducible defect.
- [ ] Record CI outcome; failures do not block the next increment.
- [ ] Runtime checks (gofmt, focused fuzz, package/full tests, race, vet) are pending unless explicitly run.
