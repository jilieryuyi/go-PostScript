# PostScript Language Specification Coverage

> **Normative baseline:** Adobe Systems Incorporated, *PostScript Language Reference*, Third Edition (1999), commonly called PLRM3. Official Adobe-hosted PDF: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf
>
> **Important:** This is the maintained feature inventory and audit ledger, not a claim that the interpreter currently conforms. Every row starts as **UNASSESSED** until source inspection, implementation review, and behavioral tests establish its status. Do not calculate a percentage from unassessed rows.

## LanguageLevel rules

PLRM3 §1.2 defines three cumulative LanguageLevels: Level 2 includes Level 1; Level 3 includes Levels 1 and 2. A feature explicitly marked Level 2 or Level 3 is not a Level 1 requirement. Features not otherwise marked in PLRM3 are Level 1. Appendix A is the definitive summary of Level 2 and Level 3 additions; Appendix D explains compatibility across levels.

| Level | Required feature set | Normative rule |
| --- | --- | --- |
| Level 1 | All PLRM3 features not explicitly designated Level 2 or Level 3 | Baseline language |
| Level 2 | Level 1 plus every feature designated Level 2 | Cumulative |
| Level 3 | Level 1 + Level 2 + every feature designated Level 3 | Cumulative |

## Status vocabulary

| Status | Meaning | Counts as complete? |
| --- | --- | --- |
| COMPLETED | Normative behavior implemented and relevant positive, boundary, invalid-input, stack-effect, and error tests pass | Yes |
| PARTIAL | Some semantics implemented; known normative gaps remain | No |
| TODO | Not implemented or not yet audited | No |
| BLOCKED | Cannot proceed because of a recorded external or architectural dependency | No |
| NOT_APPLICABLE | Explicitly outside the standardized language feature set, with rationale | Excluded only with documented justification |

The operator ledger in [OPERATOR_SUPPORT.md](OPERATOR_SUPPORT.md) tracks individual operator behavior. This document tracks language features, including non-operator semantics. A feature is not complete merely because an operator name is registered.

## Level 1 feature inventory

Unless PLRM3 explicitly labels a feature Level 2 or Level 3, it belongs to Level 1.

| ID | Feature domain | Required feature inventory | Normative reference | Initial status |
| --- | --- | --- | --- | --- |
| L1-SYN-01 | Character set and source syntax | ASCII source conventions, whitespace, comments, delimiters, token boundaries, end-of-file behavior | Ch. 3, Syntax | UNASSESSED |
| L1-SYN-02 | Literal and executable tokens | Integers, reals, radix numbers, names, literal names, booleans, null, strings, procedures, arrays, dictionaries | Ch. 3; Ch. 4 | UNASSESSED |
| L1-SYN-03 | String syntax | Parenthesized strings, nesting, escapes, octal escapes, line continuation, hexadecimal strings | Ch. 3 | UNASSESSED |
| L1-SYN-04 | Composite syntax | Array/procedure delimiters, dictionary delimiters, nesting, malformed delimiter errors | Ch. 3 | UNASSESSED |
| L1-OBJ-01 | Object model | Simple/composite objects, object attributes, executable/literal attributes, access attributes | Ch. 3–4 | UNASSESSED |
| L1-OBJ-02 | Numeric objects | Integer and real representation, numeric conversion, overflow and range semantics | Ch. 3–4 | UNASSESSED |
| L1-OBJ-03 | Names | Literal/executable names, name objects, name lookup, name-table semantics | Ch. 3–4 | UNASSESSED |
| L1-OBJ-04 | Strings | String storage, length, indexing, intervals, access attributes, shared views | Ch. 3–4 | UNASSESSED |
| L1-OBJ-05 | Arrays and procedures | Packed/unpacked arrays, executable arrays, array access, procedure execution | Ch. 3–4 | UNASSESSED |
| L1-OBJ-06 | Dictionaries | Key/value semantics, capacity, access attributes, dictionary identity | Ch. 3–4 | UNASSESSED |
| L1-OBJ-07 | Files and save objects | File objects and save objects as language objects | Ch. 3–4 | UNASSESSED |
| L1-VM-01 | Operand stack | Stack effects, underflow/overflow, operand ordering and preservation on errors | Ch. 3; operator descriptions | UNASSESSED |
| L1-VM-02 | Execution model | Executable object dispatch, procedure execution, execution stack, execution order | Ch. 3–4 | UNASSESSED |
| L1-VM-03 | Dictionary stack and lookup | Dictionary stack, begin/end, lookup order, currentdict, system/user dictionaries | Ch. 3–4 | UNASSESSED |
| L1-VM-04 | Definitions and scope | def, store/load, where, dictionary lifetime and name binding | Ch. 3–4 | UNASSESSED |
| L1-VM-05 | Access control | readonly, executeonly, noaccess and corresponding read/write/execute checks | Ch. 3–4 | UNASSESSED |
| L1-CTL-01 | Conditional execution | if, ifelse and boolean condition semantics | Ch. 3; operator descriptions | UNASSESSED |
| L1-CTL-02 | Iteration | for, repeat, loop, forall, exit | Ch. 3; operator descriptions | UNASSESSED |
| L1-CTL-03 | Execution control and stopping | exec, stop, stopped, error propagation and execution-stack unwinding | Ch. 3–4 | UNASSESSED |
| L1-OP-01 | Arithmetic | Numeric arithmetic, rounding, transcendental functions, integer division and modulo | Ch. 8, Operator Details | UNASSESSED |
| L1-OP-02 | Relational and boolean | Equality/ordering, boolean logic, integer logical operations | Ch. 8 | UNASSESSED |
| L1-OP-03 | Stack operators | Operand/execution/dictionary stack inspection and manipulation | Ch. 8 | UNASSESSED |
| L1-OP-04 | Array operators | Construction, access, mutation, intervals, copy, enumeration | Ch. 8 | UNASSESSED |
| L1-OP-05 | String operators | Construction, access, mutation, search, conversion, tokenization | Ch. 8 | UNASSESSED |
| L1-OP-06 | Dictionary operators | Construction, lookup, insertion, deletion, enumeration and stack operations | Ch. 8 | UNASSESSED |
| L1-OP-07 | Type and conversion | type, cvx/cvlit, cvi/cvr/cvn, access queries and conversions | Ch. 8 | UNASSESSED |
| L1-FILE-01 | File model | Standard files, file opening/closing, access modes, file status | Ch. 3–4; Ch. 8 | UNASSESSED |
| L1-FILE-02 | File I/O | read/write, byte and string I/O, token, line and hexadecimal I/O, EOF | Ch. 8 | UNASSESSED |
| L1-ERR-01 | Errors | Standard error names, error dictionaries, errordict, $error, stop and handleerror conventions | Ch. 3; Ch. 8 | UNASSESSED |
| L1-ERR-02 | Standard error classification | All 28 standard error names from the PLRM3 operator summary are represented by stable Go sentinels and PostScriptErrorName mappings; errordict installation remains incomplete | Ch. 3 §3.11; Ch. 8 §8.1 | PARTIAL |
| L1-GS-01 | Graphics state | Current transformation matrix, line parameters, color, clipping, text state, save/restore | Ch. 4–5; Ch. 8 | PARTIAL |
| L1-GS-02 | Coordinate transforms | translate, scale, rotate, concat, matrix operations, currentmatrix/setmatrix, inverse transforms | Ch. 8 | UNASSESSED |
| L1-PATH-01 | Paths | moveto, lineto, curveto, arc, arcn, closepath, path construction and currentpoint | Ch. 4–5; Ch. 8 | UNASSESSED |
| L1-PATH-02 | Painting and clipping | stroke, fill, eofill, clip, eoclip, newpath, path consumption and clipping behavior | Ch. 4–5; Ch. 8 | PARTIAL |
| L1-COLOR-01 | Basic color | DeviceGray, DeviceRGB, DeviceCMYK, setgray/setrgbcolor/setcmykcolor, current color | Ch. 4–5; Ch. 8 | UNASSESSED |
| L1-TEXT-01 | Text state and showing | Fonts, character spacing, word spacing, leading, text matrices, show/ashow/widthshow and positioning | Ch. 5; Ch. 8 | UNASSESSED |
| L1-FONT-01 | Font model | Font dictionaries, definefont, findfont, scalefont, makefont, setfont, encoding vectors | Ch. 5; Ch. 8 | UNASSESSED |
| L1-IMAGE-01 | Sampled images | image operator, image matrix, source data procedures, component/sample decoding | Ch. 4–5; Ch. 8 | UNASSESSED |
| L1-PAGE-01 | Page/device operations | showpage, copypage, erasepage, device setup and page lifecycle | Ch. 4–5; Ch. 8 | UNASSESSED |
| L1-RESOURCE-01 | Resource and environment interaction | Standard environment queries and resource-related behavior defined at Level 1 | Ch. 3–5; Ch. 8 | UNASSESSED |

## Level 2 additions

Each row below is an addition to Level 1, not a replacement for it. Confirm the precise feature/operator membership against PLRM3 Appendix A and the corresponding chapter/operator entry before marking it complete.

| ID | Feature domain | Required addition inventory | Normative reference | Initial status |
| --- | --- | --- | --- | --- |
| L2-OBJ-01 | Global VM and VM access | Global/local VM distinctions, global objects, global allocation and access constraints | Ch. 3–4; Appendix A | UNASSESSED |
| L2-OBJ-02 | Packed arrays | Packed array representation and behavior | Ch. 3–4; Appendix A | UNASSESSED |
| L2-FILTER-01 | Filters | Filter objects, filter construction and stream transformations introduced at Level 2 | Ch. 3–4; Ch. 8; Appendix A | UNASSESSED |
| L2-FILE-01 | Enhanced file/stream behavior | Level 2 file operators, filters, binary data and stream semantics | Ch. 3–4; Ch. 8; Appendix A | UNASSESSED |
| L2-COLOR-01 | Expanded color model | Indexed and Separation color spaces, color space dictionaries and related color operators | Ch. 4–5; Appendix A | UNASSESSED |
| L2-COLOR-02 | Patterns | Pattern color spaces, pattern dictionaries, tiling patterns and painting | Ch. 4–5; Appendix A | UNASSESSED |
| L2-GFX-01 | Forms and reusable graphics | Form resources and reusable form execution | Ch. 4–5; Appendix A | UNASSESSED |
| L2-GFX-02 | Device and rendering extensions | Level 2 device, page, transfer, halftone and rendering controls | Ch. 4–5; Appendix A | UNASSESSED |
| L2-FONT-01 | Composite fonts | Composite font dictionaries, FMapType and multi-byte character mapping | Ch. 5; Appendix A | UNASSESSED |
| L2-RESOURCE-01 | Resource machinery | Resource categories, findresource, defineresource, resourceforall and resource lifecycle | Ch. 3–4; Appendix A | UNASSESSED |
| L2-OP-01 | Level 2 operator additions | Every operator and operator semantic explicitly designated Level 2 in PLRM3 | Ch. 8; Appendix A | UNASSESSED |

## Level 3 additions

Each row below is an addition to Levels 1 and 2. PLRM3 §1.3 and Appendix A summarize the major Level 3 feature groups.

| ID | Feature domain | Required addition inventory | Normative reference | Initial status |
| --- | --- | --- | --- | --- |
| L3-FUNC-01 | Function objects | Function objects, sampled/ exponential/ stitching/ calculator functions, domain/range and evaluation semantics | Ch. 3–4; Appendix A | UNASSESSED |
| L3-FILTER-01 | Flate filters | FlateDecode and FlateEncode filters and parameters | Ch. 3–4; Appendix A | UNASSESSED |
| L3-FILTER-02 | Reusable streams | ReusableStreamDecode and reusable stream semantics | Ch. 3–4; Appendix A | UNASSESSED |
| L3-BIND-01 | Idiom recognition | Level 3 bind-time idiom recognition and equivalent substitutions | Ch. 3; Appendix A | UNASSESSED |
| L3-GS-01 | Clipping path stack | clipsave and cliprestore, independent clipping-path save/restore | Ch. 4–5; Appendix A | UNASSESSED |
| L3-COLOR-01 | CIE-based color | CIEBasedDEF and CIEBasedDEFG color spaces and color rendering semantics | Ch. 4–5; Appendix A | UNASSESSED |
| L3-COLOR-02 | DeviceN color | DeviceN color space, colorants, tint transforms and high-fidelity/multitone color | Ch. 4–5; Appendix A | UNASSESSED |
| L3-COLOR-03 | Color space substitution | Remapping DeviceGray, DeviceRGB and DeviceCMYK through CIE-based spaces | Ch. 4–5; Appendix A | UNASSESSED |
| L3-SHADE-01 | Smooth shading | Shading dictionaries and shading types, mesh and smooth-shading painting | Ch. 4–5; Appendix A | UNASSESSED |
| L3-IMAGE-01 | Masked images | Explicit masks and color-key masks for sampled images | Ch. 4–5; Appendix A | UNASSESSED |
| L3-FONT-01 | CID-keyed fonts | CIDFont and CMap model, character mapping and related font operators | Ch. 5; Appendix A | UNASSESSED |
| L3-OP-01 | Level 3 operator additions | Every operator and operator semantic explicitly designated Level 3 in PLRM3 | Ch. 8; Appendix A | UNASSESSED |

## Cross-cutting conformance requirements

These requirements apply to every applicable feature above and must be verified in the relevant module tests.

- Correct operand count, operand order, result types and exact stack effects.
- Correct object type and access checks (read, write, execute).
- Correct boundary behavior, numeric ranges, precision and overflow behavior.
- Correct errors, error names, operand-stack state and execution-stack unwinding.
- Correct interaction with dictionaries, VM/global VM, save/restore and object sharing.
- Correct behavior when nested in procedures and combined with other language features.
- Correct Level 1/2/3 availability and language-level reporting.
- No silent acceptance of unsupported syntax or operators.

## Measurement rules

Maintain these independent metrics; do not publish a numeric value until its denominator and evidence are available.

| Metric | Numerator | Denominator | Evidence |
| --- | --- | --- | --- |
| Specification feature coverage | Features marked COMPLETED | All applicable PLRM3 feature rows (excluding justified NOT_APPLICABLE) | This matrix and source/test review |
| Operator coverage | Operators marked conformant | All standard operators for the selected LanguageLevel | OPERATOR_SUPPORT.md and operator tests |
| Test-validation coverage | Features with the required test dimensions | All applicable specification feature rows | Named tests and execution results |
| Go statement coverage | Executed statements | Statements in the measured package/source set | Fresh go test coverprofiles and go tool cover |

## Immediate audit and implementation queue

1. Expand the Level 2 and Level 3 rows into every normative sub-feature and operator by systematically transcribing Appendix A and the operator index; preserve the LanguageLevel labels exactly.
2. Map each feature row to existing source files, operators, and test names. Do not infer completion from an operator's registration.
3. Identify the first confirmed missing or behaviorally incorrect Level 1 feature and implement it with tests in its existing module test file.
4. Continue Level 2 and Level 3 in dependency order after Level 1 semantics are established.
5. Update this ledger only when code inspection and behavioral evidence justify a status change.

## Reference map

- PLRM3 §1.2: LanguageLevel evolution and cumulative compatibility.
- PLRM3 §1.3: LanguageLevel 3 overview.
- PLRM3 Chapters 3–4: language syntax, objects, execution and virtual memory.
- PLRM3 Chapter 5: graphics state and imaging model.
- PLRM3 Chapter 6: fonts.
- PLRM3 Chapter 7: device and environment considerations.
- PLRM3 Chapter 8: operator definitions, operands, results, side effects and errors.
- PLRM3 Appendix A: definitive LanguageLevel feature summary.
- PLRM3 Appendix D: LanguageLevel compatibility strategies.

## Revision history

- 2026-12-25: Initial normative feature-domain inventory established. Rows remain UNASSESSED unless explicitly marked otherwise; the standard error-name classification row is PARTIAL after Increment 3829. No coverage percentage is claimed.


### Increment 3868 — painting-rule implementation note

The `eofill` slice is implemented through the VM and shared graphics paint representation: raster uses even-odd crossing parity, SVG emits `fill-rule="evenodd"`, and PDF emits `f*`. Ordinary `fill` retains nonzero winding. The broader Painting and clipping feature remains **PARTIAL**: `stroke`, path construction, clipping interactions, operand/error conformance, and broader real-document behavior are not thereby certified. Runtime tests for this increment are pending.


### Increment 3869 — line-cap implementation note

The `setlinecap` slice is implemented for integer values 0 (butt), 1 (round), and 2 (square): state save/restore retains the value, raster stroke endpoints apply the selected cap, SVG emits `stroke-linecap`, and PDF emits `J`. Current-revision runtime tests remain pending. The broader graphics-state feature stays **PARTIAL** because line joins, dash patterns, miter limits, text state, and other graphics parameters are not complete.


### Increment 3870 — line-join implementation note

The `setlinejoin` slice is implemented for integer values 0 (miter), 1 (round), and 2 (bevel), with the PostScript default miter limit of 10 and bevel fallback. Graphics-state save/restore, raster joins, SVG, and PDF serialization are included. Current-revision runtime tests remain pending. The broader graphics-state feature remains **PARTIAL**.


### Increment 3871 — setdash partial implementation note

The VM now accepts an array of finite nonnegative dash lengths and a finite numeric phase, preserves operands on failure, and updates graphics-state dash parameters. Empty arrays select solid strokes; nonempty all-zero arrays are rejected; zero-length entries are supported; odd-length patterns are repeated for rasterization. The raster backend splits paths into dash runs, and SVG/PDF preserve the array and phase. Graphics-state save/restore includes dash parameters.

**Known semantic gap:** PLRM dash lengths and phase are user-space distances. The current raster path stores device-space flattened points, so scaling and nonuniform CTM effects are not yet faithfully applied. Runtime validation is pending; this is not a conformant LanguageLevel 1 implementation.


### Increment 3872 — user-space dash metric

The raster backend now computes dash progression using the inverse linear component of the active stroke-time CTM, so nonuniform scaling and shear affect the device-space length of dash runs while the PostScript dash values remain user-space distances. Regression tests cover x2 scaling and shear. Singular/near-singular CTMs currently fall back to device-space distance. SVG/PDF still serialize the original dash array over device-space path geometry, so their nonuniform-transform behavior is not yet equivalent. Increment 3872 runtime validation is pending; the user-reported full-suite pass on HEAD bfca522e applies to Increment 3871 only.


### Increment 3873 — CTM-aware vector dash runs

Paint operations now retain the stroke-time CTM. A shared `graphics.DashPath` helper computes explicit user-space dash runs from device-space path geometry. SVG and PDF consume these runs rather than attaching the original dash array to transformed path coordinates. Integration tests cover identity and nonuniform x scaling in both vector backends. Dashed Bezier geometry currently follows the existing flattened points, so exact cubic dash boundaries remain open. Increment 3873 runtime validation is pending; the user-reported full-suite pass on HEAD dc2fd54b applies to Increment 3872 only.


### Increment 3874 — native cubic Bezier dash splitting

The shared dash path splitter now uses preserved cubic path commands, computes user-space curve length by adaptive numerical integration, locates dash boundaries through bounded parameter inversion, and emits exact cubic subsegments using de Casteljau subdivision. Flattened points are retained for raster painting, while SVG/PDF preserve native cubic commands for each dash run. Numerical arc-length accuracy and singular-CTM fallback remain limitations. Increment 3874 runtime validation is pending.
