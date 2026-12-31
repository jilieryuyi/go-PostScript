# Increment 5838 — connect incremental execution to the render pipeline

## Problem

`eps/icons/outline/brand-parsinta.eps` declares a top-level `currentfile` ASCII85Decode source and then supplies a large opaque ASCII85/Flate image payload. The existing renderer called eager `document.LoadProgram`, causing the lexer to inspect payload bytes as PostScript before the VM could execute `currentfile` and consume them.

## Implementation

- Added `ProgramStream.ExecuteAllWithOptions`, retaining one interpreter and the shared lexer/currentfile cursor while forwarding `vm.ExecuteOptions` to each top-level object.
- Routed the common render execution path through `document.Parse`, `document.ExtractPostScript`, and `ProgramStream`; PNG/JPEG/SVG/PDF backends all share this path.
- Added a real EPS-to-PNG regression that checks EPS detection, successful PNG decoding, and substantial painted output.

## Scope boundary

This enables streamed opaque data after top-level objects. It does not defer parsing of procedure bodies, so `currentfile` nested inside an eagerly parsed procedure remains unsupported. It also does not claim full PostScript file/filter conformance.

## Validation

Pending local commands:

```sh
go test ./document -run '^(TestProgramStreamExecuteAll|TestNilProgramStreamExecuteAll)' -count=1 -timeout=60s
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85Image$' -count=1 -v -timeout=120s
```

No local Go execution is available through the GitHub editing interface; implementation and regression are committed without claiming test success.
