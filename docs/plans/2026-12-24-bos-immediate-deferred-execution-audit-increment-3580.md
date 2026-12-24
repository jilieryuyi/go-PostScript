# Increment 3580 — PLRM §3.14.2 immediate versus deferred BOS execution audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Normative source

Adobe, *PostScript Language Reference*, Third Edition:
- §3.14.2, p. 163: BOS is one executable-array token; direct file execution gets implicit exec; immediate treatment is suppressed in already deferred contexts such as ASCII procedures and `token`; scanner completes the whole sequence before execution.
- §3.5.3–§3.5.5, pp. 48–51: direct versus indirect executable-array handling.

## Context audit

1. Top-level BOS: Parser produces an executable array node, object conversion preserves the executable array, and the interpreter expands it when encountered directly. Existing `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure` top-level subtest verifies immediate execution.
2. BOS inside ASCII procedure: the BOS remains a child of the procedure. The procedure object itself is pushed as data; its BOS child is not scheduled until the procedure is explicitly invoked. The same end-to-end test verifies that execution waits for procedure invocation.
3. BOS consumed by file `token`: `operatorFileToken` returns the scanned BOS object and true; it does not dispatch the returned object for execution. `TestTokenFileOperatorBOSByteOrdersAndExtendedHeader` verifies the returned array and following-byte continuity.
4. Mixed streams: Lexer/Parser preserve BOS as one token and continue parsing following ASCII input; existing mixed-source and exact-one-token tests remain in force.

## Investigation outcome

A static concern that BOS nested in a procedure might be executed too early was disproved by the existing end-to-end test and execution-stack flow. An exploratory attempt to add extra deferred-context metadata was fully reverted; no parser/object/VM source change remains from that investigation. No production defect was demonstrated.

## Changes

- Updated BOS-10 in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` to include execution-context evidence and existing test references. Status remains open-evidence because no qualifying native external BOS document is available.
- Added the normative context mapping, test evidence and false-positive investigation to `docs/SYNTAX_SUPPORT.md`.
- No retained production code or test source changes.
- User reports post-Increment-3579 `go test ./... -count=1 -v -timeout 300s` passed. Accepted without rerun.
- CI ignored.

## Result

BOS direct/immediate and deferred-context behavior is supported by existing implementation paths and end-to-end assertions. This does not close native external BOS corpus evidence, sustained fuzz execution, complete token-operator semantics, or overall LanguageLevel 3 conformance.

## Next

Increment 3581: continue PLRM §3.14.2 audit at the VM allocation boundary—verify scanner-before-execution ordering and local/global VM allocation-mode snapshot semantics, and determine whether current VM/object layers model the relevant allocation mode at all. Keep unsupported VM subsystems explicitly outside syntax conformance claims.