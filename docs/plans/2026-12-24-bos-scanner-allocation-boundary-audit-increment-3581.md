# Increment 3581 — PLRM §3.14.2 scanner ordering and VM allocation-mode boundary

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Normative requirement

Adobe, *PostScript Language Reference*, Third Edition, §3.14.2 (p. 163): a BOS is fully scanned before execution; the VM allocation mode active when scanning begins governs the root array and every composite object in the BOS graph.

## Scanner ordering audit

- `Lexer.scanBinaryObjectSequence` consumes the complete header, records and character-data payload before returning one BOS token.
- Parser materializes the reachable object graph before returning the BOS node.
- Interpreter dispatch occurs only after parse/object conversion.
- Existing BOS one-token cursor, truncation/atomicity and `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure` assertions support this separation.
- No production defect demonstrated; no source change required.

## Allocation-mode audit

Reviewed current `vm/vm.go`, `vm/execution.go`, and `object/object.go` for runtime state and composite object representation. Repository code searches for `AllocationMode`, `LocalVM`, `GlobalVM`, `local VM`, `global VM`, and `allocation mode` returned no matches.

The reviewed `ExecutionContext` tracks stacks, execution budget and runtime state, but no local/global VM allocation mode or scan-time allocation-mode snapshot. The PLRM allocation rule is therefore not implemented/demonstrated by current VM/object interfaces.

## Scope classification

- This is a VM memory-management/full-interpreter conformance gap, not a lexical grammar or parser syntax gap.
- Do not add a parser requirement ID or alter the 66-row syntax denominator for this VM feature.
- Future VM work must snapshot the allocation mode before BOS materialization and apply it consistently to the root array, subsidiary arrays and strings.
- Keep parser syntax coverage and full LanguageLevel 3 interpreter/VM conformance as separate acceptance tracks.

## Changes and validation

- Added the scanner-ordering and allocation-mode boundary to `docs/SYNTAX_SUPPORT.md`.
- Added the explicit VM allocation-mode gap to `docs/POSTSCRIPT_PARSING_100_PERCENT_ROADMAP.md`.
- No production code or test source changes.
- User-reported post-Increment-3579 `go test ./... -count=1 -v -timeout 300s` pass remains accepted; no rerun. CI ignored.

## Result

Scanner-before-execution ordering is supported by current code/tests. Local/global VM allocation-mode snapshot semantics are not represented and remain a VM roadmap gap; no parser syntax coverage percentage is changed.

## Next

Increment 3582: audit PLRM §3.14.2 object-reference and object-graph semantics at the parser/object boundary, focusing on shared composite identity, cycles, literal/executable attributes, and whether conversion preserves aliasing through all reachable references without flattening or duplicating values.