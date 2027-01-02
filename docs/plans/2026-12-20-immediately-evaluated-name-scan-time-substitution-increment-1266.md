# Increment 1266 — immediately evaluated name scan-time substitution

Date: 2026-12-20
Branch: `main`
Status: architecture decision completed; streaming implementation is the next increment.

## Objective
Complete PostScript immediately evaluated name (`//name`) semantics across scanner, parser, object model, and VM. Match PLRM Third Edition §§3.11.2, 3.12.2, and 3.14.3: lookup happens in the dictionary-stack environment at scan time, including inside deferred executable procedures; the looked-up object is substituted, not executed; an unresolved name raises undefined at scan time.

## Confirmed current gap
- `lexer.Lexer.scanName` emits `ImmediatelyEvaluatedName` with a string payload but has no runtime dictionary environment.
- `parser.parseObject` preserves the token as an AST atom; it does not replace it with the looked-up object.
- `object.convertTokenKind` maps it to `ImmediateNameKind`.
- VM execution resolves only executable `NameKind` objects; `ImmediateNameKind` currently falls through to ordinary operand-stack push. This is not equivalent to scan-time substitution.
- Binary BOS type 6 is also represented as `ImmediatelyEvaluatedName`; its system-name index resolution only obtains the canonical name string and is not a dictionary-stack lookup.

## Plan and status
- [x] Inspect PLRM scan-time substitution semantics and distinguish substitution from execution.
- [x] Trace ASCII `//name` through Lexer, Parser, Object conversion, and VM execution.
- [x] Trace BOS type-6 name materialization and separate system-name-table decoding from dictionary lookup.
- [x] Confirm existing VM does not currently resolve `ImmediateNameKind` via ordinary executable-name lookup.
- [x] Establish that the resolver result must carry an arbitrary PostScript object, not only a string/name; keep lexer/parser independent of the object package by transporting the resolved payload through a neutral token value.
- [x] Choose a new incremental interpreter source-execution path rather than adding side-effecting callbacks to the existing whole-stream Parser preflight. Scan/parse/execute one complete top-level object at a time so earlier definitions are visible to later scans.
- [ ] Ensure lookup occurs when the scanner encounters the token, including inside procedure bodies, and that the resolved value is substituted without execution.
- [ ] Ensure missing names produce an undefined-name error at scan time; resolver errors/panics are contained consistently.
- [ ] Apply the same semantics to ASCII `//name` and BOS type 6, while preserving BOS system-name index decoding.
- [ ] Add regression tests in existing `lexer/lexer_test.go`, `parser/parser_test.go`, `object/object_test.go`, and/or `vm/vm_test.go` only where each layer owns the behavior; do not create a new test file.
- [ ] Add end-to-end cases: top-level substitution, procedure-body early binding, dictionary redefinition after scan, substitution of a procedure without executing it, undefined lookup, and BOS type-6 equivalence.
- [ ] Run focused tests, full `go test ./...`, gofmt, 100% Lexer/Parser statement coverage, race, fuzz, and vet.
- [ ] Recheck queued Go CI #3396 (run `50565121521`) before any Go-source push; do not treat pending/queued as validation.

## Design constraints
- A plain `func(string) (string, bool)` resolver is insufficient: the result may be an integer, array, dictionary, procedure, operator, or other PostScript object.
- Avoid importing `object` into `lexer` or `parser` where it would create a package cycle.
- Preserve lexical scanning as a reusable component for callers that do not provide a live execution environment; document explicit unresolved-token behavior if necessary.
- Do not implement immediate names as ordinary executable names: that would perform late lookup and execute procedures rather than substitute their current value.
- Scanner/parser callbacks must not run before malformed later input has been validated if doing so would expose caller-visible side effects; reconcile this existing preflight guarantee with source-order execution semantics.
- The current batch parser parses the whole source before VM execution. This architecture may need an incremental interpreter entry point; do not fake scan-time semantics by resolving all names against the final dictionary state.

## CI and validation
- CI #3396 (run `50565121521`) currently has status `pending`; job `156024275217` is `queued` with no steps/logs.
- Workflow concurrency uses `cancel-in-progress: true` for the main ref. Avoid another Go-source push until this run starts/completes, unless a critical fix requires it.
- No test, coverage, race, fuzz, or vet success is claimed.


## Architecture decision — 2026-12-20 follow-up
- Existing `Parser.Parse()` deliberately validates the complete immutable token stream before parsing/materialization. Caller-controlled resolver callbacks are deferred until after side-effect-free grammar preflight. Do not weaken this contract to implement immediate names.
- Implement a separate streaming interpreter API. It should lex and parse one top-level object at a time, execute that object, then resume scanning against the now-current dictionary stack.
- For ASCII `//name`, perform dictionary lookup immediately after the scanner emits that token. The resolved payload must represent an arbitrary `object.Object`; it must not be scheduled/executed during substitution.
- For BOS Type 6, preserve the independent system-name-index-to-canonical-name stage, then perform the same object-valued dictionary lookup at the point the BOS record is materialized in the stream.
- Keep existing batch `ParseSource` and `Interpreter.Execute(*object.Program)` behavior stable. Do not add an object-package dependency to lexer/parser.
- The next increment owns implementation and grouped tests; this increment records the confirmed defect and selected architecture.
