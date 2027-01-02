# go-PostScript

**A Go-based PS/EPS rendering and conversion engine.**

go-PostScript is being developed as a practical PostScript (PS) and Encapsulated PostScript (EPS) rendering and conversion engine, targeting **JPEG, PNG, SVG, and PDF**. The target formats are not all implemented yet; see the current implementation status below.

> **Project status:** Active implementation; not yet production-ready. The immediate product priority is a usable PS/EPS-to-PNG/JPEG/PDF/SVG conversion pipeline. Implement only the PostScript language and graphics features required by practical document workloads; complete LanguageLevel 1/2/3 conformance is not a release prerequisite. Tests are written alongside features; 100% Go statement coverage is a long-term quality objective, never a gate that may block conversion work. Validation is tracked through reproducible local commands and user-reported results; hosted CI status is not used as an acceptance signal.

### Current conversion support (2026-12-27)

| Output | Status | Verified implementation boundary |
| --- | --- | --- |
| PNG | PARTIAL | Single-page and multi-page PS/EPS raster surfaces with `RenderPNG`/`RenderPNGPages` encoding; vector paths, fills, strokes, rectangle fills and clipping (including scalar and rectangle-array `rectfill`/`rectclip`, with the required current-path reset), RGB, CMYK, HSB (`sethsbcolor`, `currenthsbcolor`), plus `currentrgbcolor`, `currentgray`, and `currentcmykcolor` queries, and grayscale colors, and approximate 5x7 printable-ASCII text plus selected Latin diacritics (acute, grave, circumflex, dieresis, tilde, ring, cedilla, caron, macron, breve, and double acute), including common Central European glyphs, stroked variants (Eth, Thorn, Oslash, and Lslash), and dedicated extended Roman ligature bitmaps (AE, OE, ae, oe, and germandbls), typographic dash masks (en dash, em dash, and minus), and directional single/double quotation marks, plus dedicated masks for superscript digits, common fractions, mathematical operators, and common lowercase Greek letters (gamma, delta, epsilon, zeta, eta, theta, iota, kappa, lambda, nu, xi, rho, tau, upsilon, phi, chi, psi, and omega) and mapped uppercase Greek letters (Alpha, Beta, Gamma, Theta, Lambda, Xi, Pi, Sigma, Upsilon, Phi, and Psi), plus readable ASCII approximations for en/em dashes, minus, and typographic single/double quotes, with dedicated bitmap glyphs for bullet, ellipsis, degree, plus/minus, multiplication, division, less/greater-or-equal, centered-dot, single/double guillemet, dagger, cent, sterling, yen, generic currency, florin, fraction-slash, per-thousand, inverted-exclamation, inverted-question, section, paragraph, feminine-ordinal, masculine-ordinal, and standalone grave, acute, circumflex, tilde, macron, breve, dot, diaeresis, ring, cedilla, ogonek, caron, and double-acute diacritics, copyright, registered, and trademark symbols, using AFM advances and synthetic bold/oblique styling. Grayscale `image` paints from string sources or execution-stack-scheduled procedure sources (1/2/4/8-bit samples), with optional ImageType 1 `/Interpolate true` bilinear sampling (nearest-neighbor remains the default); RGB `colorimage` supports interleaved 1/2/4/8-bit string and procedure sources with `false 3`, including packed sample scaling and byte-aligned scanlines; one-bit `imagemask` supports both polarity values and transparent samples from string or execution-stack-scheduled procedure sources; the invocation fill color is snapshotted before source execution. `colorimage` also supports planar three-source `true 3` mode with independently byte-aligned component scanlines and string/procedure sources. |
| JPEG | PARTIAL | Shares the PNG raster pipeline, exposes `RenderJPEG`/`RenderJPEGPages`, composites transparency over a configurable background; JPEG remains lossy and uses the Go standard encoder's 4:2:0 chroma subsampling; includes the same approximate 5x7 printable-ASCII text plus selected Latin diacritics (acute, grave, circumflex, dieresis, tilde, ring, cedilla, caron, macron, breve, and double acute), including common Central European glyphs, stroked variants (Eth, Thorn, Oslash, and Lslash), and dedicated extended Roman ligature bitmaps (AE, OE, ae, oe, and germandbls), typographic dash masks (en dash, em dash, and minus), and directional single/double quotation marks, plus dedicated masks for superscript digits, common fractions, mathematical operators, and common lowercase Greek letters (gamma, delta, epsilon, zeta, eta, theta, iota, kappa, lambda, nu, xi, rho, tau, upsilon, phi, chi, psi, and omega), plus readable ASCII approximations for en/em dashes, minus, and typographic single/double quotes, with dedicated bitmap glyphs for bullet, ellipsis, degree, plus/minus, multiplication, division, less/greater-or-equal, centered-dot, single/double guillemet, dagger, cent, sterling, yen, generic currency, florin, fraction-slash, per-thousand, inverted-exclamation, inverted-question, section, paragraph, feminine-ordinal, masculine-ordinal, and standalone grave, acute, circumflex, tilde, macron, breve, dot, diaeresis, ring, cedilla, ogonek, caron, and double-acute diacritics, copyright, registered, and trademark symbols, and synthetic bold/oblique styling. Grayscale `image` paints from string sources or execution-stack-scheduled procedure sources (1/2/4/8-bit samples), with optional ImageType 1 `/Interpolate true` bilinear sampling (nearest-neighbor remains the default); one-bit `imagemask` preserves transparency and composites over the configured JPEG background, and accepts string or execution-stack-scheduled procedure sources while snapshotting the invocation fill color. RGB `colorimage` supports interleaved `false 3` and planar `true 3` modes with string and procedure sources, including independently byte-aligned component scanlines. |
| SVG | PARTIAL | Native line/cubic path serialization, fill/stroke, clipping rules (including scalar and rectangle-array `rectclip`), colors and dash-run geometry. Printable-ASCII text and glyph names with supported Unicode mappings (including the Adobe ZapfDingbats list only when the source font is ZapfDingbats) are serialized as native SVG text with font family, transform, fill color, clipping, XML escaping, and paint order; each source glyph is positioned independently using its PostScript advance so browser kerning or shaping cannot move subsequent glyphs, while multi-scalar glyph names retain one shared source origin. Grayscale/RGB image resources and one-bit `imagemask` resources are embedded as PNG data URIs, preserving mask alpha, affine transforms, clipping, and paint order; ImageType 1 `/Interpolate true` is expressed with SVG `image-rendering="optimizeQuality"`. |
| PDF | PARTIAL | Multi-page PDF 1.4 output with scalar and rectangle-array `rectclip` path clipping: RenderPDF collects each showpage-delivered page into an independent page/content stream and includes a final undelivered page when it contains paint operations or visible raster pixels. Pages retain the PostScript physical page bounds even when raster output dimensions are overridden. Native path operators, clipping, fill/stroke and page bounds. Printable-ASCII text runs use native PDF Type 1 base-font resources (Courier, Helvetica, Times, Symbol, and ZapfDingbats families), text matrices, fill colors, clipping, and ordered content-stream operators. Liberation Sans, Serif, and Mono regular/bold/italic/bold-italic names use explicit metric-compatible Helvetica, Times, and Courier substitutions; source font outlines are not embedded. Grayscale/RGB image resources are emitted as PDF image XObjects, preserving ImageType 1 `/Interpolate true` as the PDF image XObject `/Interpolate` flag; images with transparency use an associated 8-bit DeviceGray soft-mask (SMask) XObject to preserve per-pixel alpha. |

The VM also supports PostScript `Separation` color spaces, including the special `/None` colorant whose painting operations produce no visible output and whose alternate tint transform is not invoked. For ordinary colorants it supports DeviceGray, DeviceRGB, or DeviceCMYK alternate spaces and a deliberately restricted, bounded numeric TintTransform subset (`dup`, `exch`, `pop`, arithmetic, `neg`, `abs`, and `sqrt`). The complete four-element Separation descriptor is returned by `currentcolorspace` and survives `gsave/grestore`; arbitrary procedures and other color-space families remain unsupported. This capability maps transformed alternate colors into the shared paint pipeline; it does not imply spot-ink preservation in SVG/PDF.
The VM also supports a bounded PostScript `DeviceN` subset using ordered name-only colorant arrays, DeviceGray/DeviceRGB/DeviceCMYK alternate spaces, and the same restricted numeric TintTransform operators. Selecting DeviceN initializes every tint to 1.0; descriptors and procedures round-trip through `currentcolorspace` and are restored by `gsave/grestore`. Repeated `/None` entries are retained in their declared tint positions when other colorants are present; an all-`/None` colorant list suppresses painting without invoking the TintTransform. Arbitrary procedures, string colorant names, CIE alternate spaces, and device-specific direct spot-color output remain unsupported.

The VM also supports Level 2 `ImageType 1` image dictionaries for `DeviceGray` and `DeviceRGB`, including 12-bit packed samples and `DeviceRGB` `/MultipleDataSources true` planar string/procedure arrays, plus `DeviceCMYK` images with per-component Decode and RGB conversion, and a bounded active `DeviceN` color-space path that also accepts 12-bit samples. DeviceN samples are decoded with one `/Decode` pair per colorant, passed through the selected restricted TintTransform per pixel, and stored as converted RGB image snapshots for raster and document backends. Mixed `/None` colorants retain their tint-component positions through this conversion; an all-`/None` colorant list suppresses image painting. This suppression is covered at output level: PNG stays transparent, JPEG retains its configured background, and SVG/PDF omit image resources. Cross-backend EPS regressions check converted DeviceN samples in PNG, JPEG, SVG, and PDF outputs, including a two-row packed 12-bit fixture with a non-default per-colorant Decode interval. VM regressions also cover byte-aligned multi-row 12-bit DeviceN strings and procedure-backed row delivery. String-, file-, and procedure-backed ImageType 1 `/DataSource` values are supported; file-backed DeviceRGB `/MultipleDataSources` planes are read independently through the bounded file reader, while procedure sources resume through the bounded interpreter execution stack and collect only the packed byte count required by image dimensions and bit depth. An empty procedure result terminates the source; complete rows are painted, an incomplete final row is discarded, and the remaining image area is left transparent. DeviceN image samples support interleaved 1/2/4/8/12-bit data; `MultipleDataSources` and arbitrary TintTransform procedures remain unsupported. DeviceCMYK ImageType 1 samples are converted to RGB for raster and document backends.

Raster APIs now expose both single-page and page-snapshot entry points; `RenderPNGPages` and `RenderJPEGPages` return one independently encoded image per delivered page. Multi-page raster snapshots use each page's effective DSC bounds and are independently cropped/sized; the shared raster canvas covers the union of document and page-local boxes so page content outside the document-level box is not clipped before `showpage`. The shared interpreter uses one document-wide CTM for PostScript state compatibility, sampled at the maximum per-page resolution required by the requested DPI/size. Page-selection rendering preserves that same execution grid and `showpage` behavior but allocates/crops/resizes raster snapshots only for selected pages, avoiding transient snapshots for pages that will be discarded. Each page is then cropped and bilinearly resampled to its own `RasterDimensionsAt` dimensions, so DPI, width-only, height-only, and explicit width+height options apply independently to each page. This preserves output sizing semantics but does not re-execute page programs under independent CTMs. `RenderSVGPages` returns independent SVG documents; `RenderPDF` writes one multi-page PDF document containing the delivered pages. Repository-authored multi-page PS integration fixtures exercise page ordering, page isolation, page-local dimensions, raster colors, SVG vector colors, and PDF page-tree counts across the backends. Native-font-fidelity improvements, broader color/image operators, and wider real-world corpus validation remain open. These boundaries are intentionally explicit: a valid container or encoded file does not imply complete document fidelity.

[English](#english) | [中文](#中文)

---

## English


### Vision

Build a practical, reusable PS/EPS document rendering and conversion engine in Go. Its primary job is to accept real-world PostScript and Encapsulated PostScript documents, interpret the language features needed by those documents, render their graphics faithfully, and export the result to common raster and vector/document formats.

The CLI `-pages` option is applied during PNG, JPEG, SVG, and PDF rendering; unselected raster/vector pages are not encoded and retained before filtering. Multi-file outputs retain their original one-based page numbers, even when selectors are supplied out of order.

The engine should be usable as both a CLI and an embeddable Go library. Prefer a Go-first implementation and keep rendering semantics independent of output encoders. External interpreters such as Ghostscript may be used as optional development/test oracles, but are not required at runtime unless a deliberate, documented backend decision is made.

### Product goals

1. Accept PS and EPS inputs, with correct EPS bounding-box/page handling.
2. Parse and execute the PostScript subset required by supported document workloads.
3. Render common paths, fills, strokes, clipping, transforms, colors, text, fonts, and images.
4. Export to **JPEG, PNG, SVG, and PDF** through independent output backends.
5. Provide a stable Go API and practical CLI for file, byte, and reader inputs.
6. Preserve visual fidelity and document geometry, and report unsupported features rather than silently producing misleading output.
7. Provide resource limits, cancellation, and safe handling of untrusted documents.
8. Maintain a representative PS/EPS corpus and publish a clear support/limitation matrix.

### Compatibility target

The target is practical PS/EPS document rendering and conversion, not a general-purpose interpreter with complete LanguageLevel 1/2/3 conformance. Implement the language subset required by representative files and the rendering features in scope. Track important features against the Adobe reference where applicable, but do not treat every standardized operator as a required conversion milestone. Conversion correctness and real-document compatibility take precedence over language-feature checklist completion.

Track compatibility in distinct dimensions:

- **Input handling:** PS/EPS detection, DSC comments, EPS BoundingBox and page metadata.
- **Language subset:** lexical, parsing, object, VM, and operator behavior needed by supported samples.
- **Graphics semantics:** graphics state, transforms, paths, clipping, painting, color, images, and text.
- **Output fidelity:** JPEG/PNG raster output and SVG/PDF vector/document output, including documented fallback behavior where exact vector preservation is not feasible.
- **Document compatibility:** success rate and visual differences over a curated, provenance-tracked corpus.

An operator is supported only when its behavior is tested for the scenarios in scope. Unsupported or intentionally unimplemented language features must produce explicit, diagnosable outcomes. Do not implement unrelated LanguageLevel features solely to increase an operator checklist percentage.

### Architecture

| Layer | Responsibility |
| --- | --- |
| Lexer / Parser | Tokenization, parsing, source positions, syntax diagnostics |
| Object system | Numbers, names, strings, arrays, dictionaries, procedures, files, save objects, and access attributes |
| Virtual machine | Operand stack, execution stack, dictionary stack, name lookup, execution control, memory model |
| Operator packages | Arithmetic, stack, dictionary, array, string, control, file, graphics, font, color, and filter operators |
| Graphics model | Graphics state, CTM, paths, clipping, painting, text, and image semantics |
| Rendering backends | Rasterization and device-specific output |
| Runtime / API | Configuration, execution lifecycle, resource limits, error reporting, and embedding API |
| CLI | File execution, rendering, diagnostics, and inspection commands |

Key design principles:

- Keep language semantics independent from rasterization and file encoders.
- Make operators small, grouped by domain, and independently testable.
- Model PostScript execution semantics explicitly; do not treat the language as a simple list of drawing commands.
- Keep device-specific behavior behind interfaces.
- Make resource consumption and host capabilities explicit runtime policy.

### Planned package layout

The exact layout may evolve as implementation work reveals better boundaries.

~~~text
go-PostScript/
├── cmd/gops/             # CLI
├── lexer/                # Lexical analysis
├── parser/               # Parsing and source diagnostics
├── ast/                  # Syntax representation (if needed by parser design)
├── object/               # PostScript object model
├── vm/                   # Interpreter and VM stacks
├── operators/
│   ├── arithmetic/
│   ├── stack/
│   ├── dictionary/
│   ├── array/
│   ├── string/
│   ├── control/
│   ├── file/
│   ├── graphics/
│   ├── font/
│   ├── color/
│   └── filter/
├── graphics/             # Graphics state, paths, imaging model
├── fonts/                # Font loading and glyph mapping
├── devices/              # Output device interfaces and backends
├── runtime/              # Public embedding API and configuration
├── errors/               # Structured errors
├── tests/                # Conformance and integration tests
├── examples/
└── docs/
~~~

### Development roadmap

The roadmap is ordered by product value and dependency. Prioritize a callable end-to-end conversion path, then expand raster and vector/document backends and real-file compatibility. Each phase should have implementation evidence, focused tests, integration tests, and an updated support matrix before it is considered complete.

| Phase | Scope | Exit criteria |
| --- | --- | --- |
| 0. Conversion foundation | PS/EPS input contract, DSC/EPS metadata, API/CLI shape, sample corpus, backend architecture | A minimal end-to-end PS/EPS conversion path and documented support matrix |
| 1. Parse and execute the required subset | Lexer, parser, objects, VM, execution and file/resource semantics required by practical documents | Representative PS/EPS samples execute deterministically; unsupported constructs are diagnosable |
| 2. Core graphics renderer | Graphics state, CTM, paths, clipping, fill/stroke, line styles, colors, text/image primitives | Deterministic rendering golden tests for core graphics |
| 3. Raster conversion | Render surface and JPEG/PNG encoders, resolution/background/page options | PS/EPS → JPEG and PNG integration tests and visual comparisons |
| 4. Vector/document conversion | SVG and PDF backends; preserve vector operations where practical, document raster fallback where necessary | PS/EPS → SVG and PDF integration tests with explicit fidelity/feature limits |
| 5. Fonts, images, and advanced graphics | Font mapping/embedding or substitution, image decoding, color spaces, patterns, shadings, forms as required by corpus | Real-world corpus coverage improves with documented unsupported cases |
| 6. Compatibility and production hardening | Larger corpus, differential testing, fuzzing, performance, resource isolation, API stability | Reproducible compatibility report, security limits, and release criteria |
| 7. Coverage optimization | Close measured code-coverage gaps across core packages and conversion backends | Progressively reach 100% where practical, without blocking feature work |

The roadmap is a target plan, not a promise that every feature is equally feasible or required by every device. Each phase must record specification references and any deliberate deviations.

### Testing and quality strategy


**Mandatory post-commit handoff:** After every commit that adds or changes code, the development update must end with the exact, copy-ready Bash commands for the user to run in the next validation stage. Commands must match the changed packages/files and newly added tests; include formatting, focused tests, then the full suite and vet when appropriate. Always target Go 1.26 (check with `go version` and stop/report if the installed toolchain is older). Never claim a command passed unless its result was actually observed. If the next step depends on validation, state that dependency explicitly. This handoff is required after each code commit, not merely at the end of a multi-commit batch.

- Unit tests for lexer, parser, objects, VM primitives, and individual operators.
- Table-driven operator tests grouped by operator domain; related cases should live together rather than being scattered across redundant files.
- Semantic tests for operand types, stack effects, error names, access attributes, and edge cases.
- Graphics tests using deterministic geometry and image golden files with documented tolerances.
- Integration tests using small hand-written PS/EPS programs.
- A curated real-world PS/EPS corpus, with licensing and provenance recorded.
- Differential tests against a mature implementation such as Ghostscript as a **test oracle only**, where behavior is comparable; Ghostscript is not a runtime dependency.
- Fuzzing for lexer/parser robustness and safe failure.
- Benchmarks for parsing, execution, path operations, and rendering.

Coverage reports should distinguish Go code coverage from PostScript language-subset coverage and document compatibility. Write meaningful tests alongside every feature (normal cases, boundary cases, failures, and regressions) and keep tests for the same module grouped together. Aim toward 100% code coverage, but coverage thresholds must never block the next useful PS/EPS conversion feature. Once the primary conversion formats and core workflows are in place, prioritize systematic coverage optimization toward 100%. A 100% operator-name registration rate is not equivalent to document compatibility.

### Runtime safety

PostScript programs can perform file operations, consume substantial CPU or memory, and construct dynamically executed procedures. The runtime must therefore provide configurable controls, including:

- Context cancellation and execution-step/instruction budgets.
- Memory and operand/container size limits.
- Time limits where enforceable.
- Restricted file access through an explicit file-system abstraction or sandbox.
- Configurable operator/device capabilities.
- Bounded image dimensions and decoded resource sizes.
- Clear distinction between trusted and untrusted execution modes.

No untrusted PostScript input should receive unrestricted host filesystem or process access by default.

### Intended Go API

The following is an illustrative target API; it is not a statement that these methods are implemented yet.

~~~go
rt := runtime.New(
    runtime.WithLanguageLevel(3),
    runtime.WithMemoryLimit(128 << 20),
)

result, err := rt.Execute(ctx, input)
if err != nil {
    return err
}

return result.SavePNG("output.png")
~~~

The public API should eventually support reader/byte/string/file inputs, runtime configuration, structured execution errors, and output-device selection. Exact signatures will be finalized alongside the implementation.

### References

The primary normative reference is **Adobe, _PostScript Language Reference, Third Edition_**. Implementation and compatibility research may also consult Ghostscript documentation/source and other independently maintained PostScript implementations. References inform behavior; they do not replace conformance tests.

---

## 中文

### 项目愿景

go-PostScript 的产品定位是使用 Go 构建实用的 **PS/EPS 渲染与格式转换引擎**。核心任务是读取真实 PS/EPS 文档，解释完成文档渲染所需的 PostScript 子集，并转换输出为 **JPG、PNG、SVG、PDF**。不以实现通用 PostScript 语言解释器或完整 LanguageLevel 3 兼容为目标。

引擎应同时提供 CLI 和可嵌入的 Go API。图形语义与输出编码器解耦；Ghostscript 等成熟实现可以作为开发和差分测试参照，但不默认成为运行时依赖。

### 核心产品目标

1. 支持 PS、EPS 输入及 EPS BoundingBox、DSC 页面元数据处理。
2. 按真实文件需求实现必要的词法、语法、对象、VM 和操作符子集。
3. 支持图形状态、坐标变换、路径、裁剪、填充、描边、颜色、文字、字体和图像渲染。
4. 实现 PS/EPS 到 **JPG、PNG、SVG、PDF** 的转换。
5. 提供稳定的 Go API 和实用 CLI。
6. 通过真实文件和图像对比验证输出保真度；不支持的特性必须明确报告，不能静默忽略并伪装成功。
7. 提供取消、资源预算和不可信输入安全限制。
8. 维护有来源记录的 PS/EPS 样本库及明确的功能支持矩阵。

### 语言兼容性边界

目标是**满足实际 PS/EPS 转换所需的文档兼容性**，而不是完整实现 PostScript LanguageLevel 1/2/3。根据真实样本、目标工作负载和转换正确性决定语言特性及操作符优先级。不为提高操作符清单完成率而实现与目标转换场景无关的语言功能。

分别跟踪输入处理、所需语言子集、图形语义、输出保真度和真实文档兼容性。对于明确不支持的语言特性，提供可诊断的错误或有记录的降级策略。

### 架构原则

- Lexer / Parser：语言前端。
- Object System：PostScript 对象及访问属性。
- VM：执行语义、栈和名称查找。
- Operators：按功能域独立组织。
- Graphics Model：图形语义，不直接依赖某一种图片格式。
- Rendering Backends：具体光栅化和输出。
- Runtime：生命周期、配置、安全策略和对外 API。

解释器和图形引擎必须解耦。fill、stroke、moveto、lineto 等操作符应调用统一的图形接口，而不是直接调用 PNG/JPEG 编码器。

### 开发路线

1. **转换基础**：明确 PS/EPS 输入契约、DSC/EPS 元数据、API/CLI、样本库和后端架构，先打通端到端最小转换链路。
2. **必要语言子集**：按真实文件需求完善 Lexer、Parser、Object、VM、执行和文件资源语义；不追求无关语言特性。
3. **核心图形渲染**：Graphics State、CTM、Path、Clipping、Fill/Stroke、颜色、文字和图像。
4. **光栅输出**：实现 PS/EPS → JPG、PNG，覆盖分辨率、背景、页面等选项。
5. **矢量/文档输出**：实现 PS/EPS → SVG、PDF；可保留的矢量语义尽量保留，必要时采用明确记录的栅格化回退。
6. **字体、图像和高级图形**：按真实样本逐步补充字体映射/嵌入或替代、图像解码、颜色空间、Pattern、Shading、Form 等能力。
7. **兼容性与生产化**：扩充真实样本库、差分测试、Fuzzing、性能、安全隔离和 API 稳定性。
8. **覆盖率优化**：主要转换链路和核心功能推进后，根据实测覆盖缺口系统性补齐，逐步向 100% 靠齐。

每个功能增量都应同步设计并编写测试，按模块集中组织用例；但测试覆盖率目标不得成为阻塞转换功能开发的硬门槛。

### 测试与质量要求

- Lexer、Parser、对象模型和 VM 基础能力使用单元测试。
- 操作符测试按功能模块组织，同一模块的相关用例集中放置。
- 验证操作数类型、栈变化、错误名称、访问属性和边界行为。
- 图形功能使用确定性几何用例和图像 Golden Test。
- 建立小型手写 PS/EPS 集成测试和真实文件测试语料。
- 可使用 Ghostscript 作为差分测试参照，但不作为 Runtime 运行依赖。
- 对 Lexer、Parser 和运行时输入实施 Fuzzing。
- 分别统计代码覆盖率、语言子集支持程度和真实文档兼容性。
- 开发时同步补充有价值的单元、集成、Golden、边界和回归测试，持续朝 100% 代码覆盖率靠齐。
- 100% 覆盖率属于工程质量规范和后续优化目标，不是功能开发前置条件；不得因尚未达到 100% 而暂停或延后有价值的 PS/EPS 转换功能。
- 主要转换能力形成后，再集中按实测覆盖缺口推进覆盖率优化。

### 安全要求

Runtime 必须支持 context 取消、指令执行预算、内存限制、文件访问隔离、图像尺寸限制和可配置操作符权限。默认不得允许不可信 PostScript 程序无限制访问宿主机文件系统或进程能力。

### 参考标准

以 Adobe **《PostScript Language Reference, Third Edition》** 作为主要规范依据。Ghostscript 文档、源码及其他实现可作为辅助研究和差分测试参考，但不能替代标准语义测试。

---

## Initial implementation priorities

Prioritize a working end-to-end PS/EPS conversion pipeline for JPEG, PNG, SVG, and PDF. Expand the PostScript language subset only when required by representative documents or a concrete feature. Maintain a traceable support matrix mapping each implemented feature to its implementation package, representative samples, and tests. Test coverage is developed continuously alongside features; 100% is a later optimization target and must not block conversion progress.

## Implemented Go front-end API

The current front-end exposes a source-to-structure convenience function:

```go
program, err := parser.ParseSource([]byte("10 /value [1 2] { add }"))
if err != nil {
    return err
}
_ = program
```

`ParseSource` runs the Lexer and structural Parser in sequence. It returns lexical errors unchanged and reports malformed composite syntax as `*parser.SyntaxError`. For binary PostScript sources that use encoded system-name references, call `parser.ParseSourceWithSystemNameResolver(source, resolver)` to supply a `lexer.SystemNameResolver`. It does not execute the program; VM/runtime execution is a later roadmap phase.

## 已实现的 Go 语言前端 API

当前可直接将 PostScript 源码解析为结构化 Program：

```go
program, err := parser.ParseSource([]byte("10 /value [1 2] { add }"))
if err != nil {
    return err
}
_ = program
```

`ParseSource` 内部依次执行 Lexer 和结构化 Parser。词法错误原样返回，复合结构语法错误返回 `*parser.SyntaxError`。对于包含编码系统名称引用的二进制 PostScript 源码，可使用 `parser.ParseSourceWithSystemNameResolver(source, resolver)` 传入 `lexer.SystemNameResolver`。该 API 只负责解析，不执行 PostScript 程序；VM / Runtime 执行能力仍属于后续开发阶段。

## PS/EPS document metadata API

The `document` package provides input classification, DSC metadata parsing, validated source extraction, and a loading path to the VM-ready object model:

```go
info, program, err := document.LoadProgram(sourceBytes)
if err != nil {
    return err
}
bounds, hasBounds := info.PageBounds() // HiResBoundingBox preferred
_ = bounds
_ = hasBounds
_ = program // *object.Program; ready for VM execution
```

`document.Detect` distinguishes ASCII PostScript, ASCII EPS, and DOS EPS containers. `document.ExtractPostScript` returns the ASCII source or validated embedded PostScript section. `document.Parse` reads BoundingBox, HiResBoundingBox, Pages, PageOrder, Title, Creator, and LanguageLevel comments, including trailer values following `(atend)`. `document.LoadProgram` combines metadata parsing, PostScript parsing, and conversion to `object.Program`. The `render` package now connects this loading path to the VM, the current graphics operator subset, and the bounded RGBA surface; it exposes `Render`, `RenderPNG`, and `RenderJPEG`. This is an initial end-to-end path renderer, not yet broad PS/EPS compatibility. PDF and SVG conversion remain unimplemented.

## PostScript object model

The `object` package provides a structural object model for interpreter and VM layers. Convert a parsed program with:

```go
parsed, err := parser.ParseSource(source)
if err != nil {
    return err
}
objects, err := object.Convert(parsed)
if err != nil {
    return err
}
_ = objects
```

Conversion preserves scalar types, literal/executable name distinctions, composite object nesting, source spans, and unresolved encoded system names. Dictionary contents remain an ordered sequence until execution semantics validate and construct key/value pairs. Conversion does not execute PostScript code.

## PostScript 对象模型

`object` 包为后续解释器和虚拟机提供独立的结构化对象模型：

```go
parsed, err := parser.ParseSource(source)
if err != nil {
    return err
}
objects, err := object.Convert(parsed)
if err != nil {
    return err
}
_ = objects
```

转换过程保留标量类型、名称的字面量/可执行属性、复合对象嵌套关系、源码位置和未解析的编码系统名称。字典内容在执行语义校验并构造键值对之前，仍按原始顺序保存。转换过程不会执行 PostScript 代码。

## Runtime dictionary container

The `object.Dictionary` container provides insertion-ordered scalar-key storage with a fixed maximum entry count. Its API includes `NewDictionary`, `Get`, `Put`, `Delete`, `Len`, `Capacity`, and `Entries`. Updating an existing key preserves its insertion position; `Entries` returns a detached slice snapshot.

Composite array, procedure, and dictionary keys are currently rejected because the object model does not yet define reference-identity semantics for them. This container is a data structure, not a PostScript operator implementation.

## 运行时字典容器

`object.Dictionary` 提供按插入顺序保存条目的标量键字典，容量为创建时指定的最大条目数。支持 `NewDictionary`、`Get`、`Put`、`Delete`、`Len`、`Capacity` 和 `Entries`。覆盖已有键不会改变其插入位置；`Entries` 返回独立的切片快照。

由于对象模型尚未定义复合对象的引用身份语义，当前拒绝数组、过程和字典作为键。该容器是基础数据结构，并不等同于 PostScript 运算符实现。

## Runtime arrays and strings

The `object` package also provides reference-backed mutable `Array` and byte-oriented `String` containers. Arrays support indexed reads/writes, bounded slicing, and detached snapshots. Strings support byte-indexed reads/writes and byte snapshots; their length is measured in bytes, matching PostScript string storage rather than Unicode rune count.

Both containers expose monotonic access restrictions: `ReadWrite`, `ReadOnly`, `ExecuteOnly`, and `NoAccess`. Permissions can be restricted but never re-enabled. `CanExecute` reports execute permission; read and write operations enforce the corresponding access mode. These are runtime data containers, not implementations of the PostScript `get`, `put`, `getinterval`, `putinterval`, `readonly`, or `executeonly` operators.

## 运行时数组与字符串

`object` 包还提供引用型可变 `Array` 和按字节寻址的 `String` 容器。数组支持索引读写、边界检查切片和独立快照；字符串支持按字节读写和字节快照，长度按字节计算，而不是按 Unicode 字符数计算。

两种容器均支持单向收紧的访问属性：`ReadWrite`、`ReadOnly`、`ExecuteOnly` 和 `NoAccess`。权限只能收紧，不能重新开放。`CanExecute` 用于查询执行权限，读写方法会检查相应权限。这些是运行时基础容器，并非 PostScript `get`、`put`、`getinterval`、`putinterval`、`readonly` 或 `executeonly` 运算符的实现。


Array and string interval views share their source backing storage, so writes through a writable interval are visible through the original composite object. Interval views inherit the source object's access permissions; they cannot be used to regain write access. Snapshot methods (`Values` and `Bytes`) remain detached copies.

数组和字符串的区间视图与源对象共享底层存储，因此通过可写区间进行的修改会反映到原对象。区间视图继承源对象的访问权限，不能借此重新获得写权限。`Values` 和 `Bytes` 快照方法仍返回独立副本。

## VM foundation: stacks and execution context

The `vm` package now provides bounded `OperandStack` and `DictionaryStack` types plus an `ExecutionContext` that owns independent stack state and an instruction-work budget. Operand stack indexing is explicit: `Peek(0)` reads the top item, while `At(0)` reads the bottom item. Dictionary lookup searches from the topmost dictionary downward, so inner dictionaries shadow outer entries.

`ExecutionContext.Tick` accounts for one unit of interpreter work and returns `ErrExecutionLimit` after the configured budget is exhausted. The VM now also includes an initial execution loop for sequential objects, procedures, executable-name lookup, and registered operators. Control-flow operators and standard system/user dictionary initialization remain future work.

## VM 基础设施：栈与执行上下文

`vm` 包现提供有界的 `OperandStack`、`DictionaryStack`，以及负责持有独立栈状态和执行预算的 `ExecutionContext`。操作数栈索引语义明确：`Peek(0)` 读取栈顶，`At(0)` 从栈底开始索引。字典查找从栈顶向下进行，内层字典会遮蔽外层同名条目。

`ExecutionContext.Tick` 用于记账一次解释器工作量，预算耗尽后返回 `ErrExecutionLimit`。这些基础设施建立了 VM 状态管理能力，但尚未实现运算符分派、过程执行、名称求值，以及标准系统/用户字典初始化。

## Core operator registry

The `vm` package now includes an extensible `OperatorRegistry`. The standard registry provides stack and numeric operators (`dup`, `exch`, `pop`, `clear`, `add`, `sub`, `mul`, `div`) plus dictionary operators (`dict`, `def`, `begin`, `end`, `currentdict`, `load`, `store`, and `where`). Executable names are resolved through the dictionary stack before falling back to built-ins, allowing user definitions to shadow built-in operators. Each registered operator consumes one unit from the execution context budget before it runs. Integer addition, subtraction, and multiplication preserve exact int64 results and promote out-of-range results to real values; division returns a real value. Invalid operand types and division by zero leave the operand stack unchanged.

This is the first operator-dispatch layer, not yet a complete PostScript evaluator. Control-flow operators, full operand type conformance, and complete PostScript numeric semantics remain future work.

## 核心运算符注册表

`vm` 包现包含可扩展的 `OperatorRegistry`。标准注册表目前提供 `dup`、`exch`、`pop`、`clear`、`add`、`sub`、`mul` 和 `div`。每次执行已注册运算符前，都会从执行上下文预算中扣除一个单位。整数加、减、乘在结果仍处于 int64 范围时保持整数精度，超出范围则提升为实数；除法返回实数。操作数类型错误或除零不会改变操作数栈。

这是第一层运算符分派机制，还不是完整的 PostScript 求值器。当前已支持初步的可执行名称查找与过程执行；控制流、完整操作数类型约束及 PostScript 数值语义仍待实现。

## License

License: to be determined.

## VM execution loop

The initial `Interpreter` executes converted object programs in source order. Procedure objects are expanded onto a bounded execution stack; executable names first dispatch registered operators and otherwise resolve through the dictionary stack. Literal names remain literal operands, and unresolved executable names return `ErrUndefinedName`. The execution context budget accounts for object execution, name resolution, and operator calls. This is an initial sequential evaluator, not yet a complete PostScript interpreter: control operators, dictionary mutation operators, system dictionary bootstrap, files, and graphics are not included.

## VM 执行循环

初步的 `Interpreter` 已能够按源码顺序执行转换后的对象程序。过程对象会展开到有界执行栈；可执行名称优先分派已注册运算符，否则通过字典栈查找。字面名称保持为字面操作数，未定义的可执行名称返回 `ErrUndefinedName`。执行上下文预算覆盖对象执行、名称查找和运算符调用。这只是初步的顺序求值器，尚不包含控制流、字典修改运算符、系统字典初始化、文件及图形能力。

## Dictionary operators

The standard registry now includes initial implementations of `dict`, `def`, `begin`, `end`, `currentdict`, and `load`. `dict` creates a bounded dictionary; `def` writes a literal-name key into the current dictionary; `begin` and `end` manage dictionary-stack scope; `currentdict` returns the active dictionary; and `load` resolves a literal name through the dictionary stack. `systemdict` and `userdict` are now bootstrapped for interpreter contexts with an empty dictionary stack and capacity for both dictionaries. `bind`, access checks, and complete PLRM semantics are not implemented yet.

## 字典运算符

标准注册表现已初步支持 `dict`、`def`、`begin`、`end`、`currentdict` 和 `load`。`dict` 创建有容量上限的字典；`def` 将字面名称键写入当前字典；`begin` / `end` 管理字典栈作用域；`currentdict` 返回当前字典；`load` 沿字典栈查找字面名称。新增支持 `store`（更新最近的已有定义，否则写入当前字典）和 `where`（返回最近匹配字典及布尔值）。可执行名称先沿字典栈查找，再回退到内置运算符，因此用户定义可以遮蔽内置运算符。解释器在字典栈为空且容量至少为 2 时自动初始化 `systemdict` / `userdict`，系统字典保存可执行内置运算符对象；`bind`、访问权限检查及完整 PLRM 语义尚未实现。

## Standard dictionaries

The VM now bootstraps `systemdict` and `userdict` when an interpreter is created with an empty dictionary stack that can hold both. `systemdict` stores executable operator objects; `userdict` is placed above it so user definitions shadow built-ins. The `systemdict` and `userdict` operators push the corresponding dictionary objects. Caller-provided non-empty dictionary stacks are preserved.

## 标准字典初始化

创建解释器时，如果字典栈为空且容量足以容纳两个标准字典，VM 会自动初始化 `systemdict` 和 `userdict`。`systemdict` 保存可执行运算符对象，`userdict` 位于其上方，因此用户定义优先于内置运算符。`systemdict` / `userdict` 运算符可将对应字典压入操作数栈。调用方预先建立的非空字典栈不会被替换。

## Procedure execution and binding

Procedure syntax creates an executable procedure object but does not invoke it when encountered in source. The VM now keeps procedure literals on the operand stack, supports `exec` for procedures and executable arrays, and invokes procedures resolved through executable names. The `bind` operator recursively replaces executable names in nested procedures when dictionary lookup resolves them to built-in operator objects. Literal names and unresolved/non-operator names remain unchanged. Execution scheduling is bounded by the configured execution-stack limit.

## 过程执行与名称绑定

过程语法会构造可执行过程对象，但源代码读取到过程字面量时不会立即执行，而是将过程压入操作数栈。VM 新增 `exec`，支持执行过程和可执行数组；可执行名称解析到过程对象时也会调度其内容。`bind` 递归处理嵌套过程，将当前字典查找可解析为内置运算符对象的可执行名称替换为运算符对象，字面名称及未解析/非运算符名称保持不变。过程调度受执行栈容量限制。

## Control flow operators

The VM supports `if`, `ifelse`, `repeat`, `loop`, `exit`, `stop`, and `stopped`. Conditional branches and loop bodies are scheduled on the bounded execution stack. Private execution markers delimit repeat/loop/stopped scopes; each marker consumes execution budget, including empty loop bodies, so unproductive loops cannot bypass the execution budget. `exit` targets the nearest repeat/loop scope; `stop` unwinds to the nearest `stopped` scope, which reports a boolean result.

## 控制流运算符

VM 新增 `if`、`ifelse`、`repeat`、`loop`、`exit`、`stop` 和 `stopped`。分支与循环过程通过有界执行栈调度；内部控制标记用于界定 repeat / loop / stopped 作用域。每次处理控制标记都会消耗执行预算，因此空循环也无法绕过预算限制。`exit` 退出最近的 repeat / loop；`stop` 展开到最近的 `stopped` 作用域，由 `stopped` 返回布尔结果。

## Array and operand-stack operators

The VM now registers the initial array and operand-stack operator set: `array`, `length`, `get`, `put`, `aload`, `astore`, `copy`, `index`, `roll`, `mark`, `cleartomark`, and `counttomark`. Arrays use the reference-backed `object.Array` representation when created at runtime; parser-converted child arrays remain supported. New arrays are initialized with PostScript null objects. Array/string access and bounds are delegated to the object APIs where applicable.

## 数组与操作数栈运算符

VM 新增 `array`、`length`、`get`、`put`、`aload`、`astore`、`copy`、`index`、`roll`、`mark`、`cleartomark` 和 `counttomark`。运行时创建的数组使用引用式 `object.Array`；解析转换得到的 Children 数组也保留兼容。新数组元素初始化为 PostScript null。数组/字符串访问权限和边界由对象 API 执行检查。

## String intervals, search, and equality

The VM registers `string`, `getinterval`, `putinterval`, `search`, `anchorsearch`, `eq`, and `ne`. Strings are byte-oriented; interval objects share their source backing storage. `search` returns `post match pre true`, while a failed search returns the original source string and `false`. `anchorsearch` restricts matching to the beginning. Runtime execution normalizes parsed string literals into mutable reference-backed string objects. Numeric equality supports integer/real comparison; arrays and dictionaries use reference identity, while strings compare byte content.

## 字符串区间、搜索与比较

VM 新增 `string`、`getinterval`、`putinterval`、`search`、`anchorsearch`、`eq` 和 `ne`。字符串按字节处理，区间对象与源对象共享底层存储。`search` 成功时按 `post match pre true` 返回，失败时返回原字符串和 `false`；`anchorsearch` 仅匹配字符串开头。解释执行时会将解析得到的字符串字面量规范化为可变的引用式字符串对象。数值比较支持整数/实数混合比较，数组和字典按引用身份比较，字符串按字节内容比较。

## Object types, access, and conversions

The VM registers `type`, `readonly`, `executeonly`, `noaccess`, `cvx`, `cvlit`, `cvi`, `cvr`, and `cvn`. Type returns PostScript type names. Composite arrays, strings, and dictionaries support monotonic access restriction. Runtime literal arrays are materialized as shared array references so aliases observe the same access changes. Execute-only arrays remain executable while their contents cannot be read through ordinary array access. Conversion operators support numeric truncation/parsing and string/name conversion.

## 对象类型、访问权限与转换

VM 新增 `type`、`readonly`、`executeonly`、`noaccess`、`cvx`、`cvlit`、`cvi`、`cvr` 和 `cvn`。`type` 返回 PostScript 类型名；数组、字符串和字典支持单向收紧访问权限。运行时字面量数组会物化为共享引用，别名可观察到相同权限变化。execute-only 数组仍可执行，但不能通过普通数组读取接口读取内容。转换操作支持数值截断/解析以及字符串与名称转换。

## String formatting and executable source strings

The VM registers `cvs` and `cvrs` for bounded writes into writable string buffers. Both return a shared view of the written prefix; `cvrs` supports integer radices 2 through 36. `exec` now accepts executable strings, parses them through the project's lexer/parser and object conversion pipeline, and schedules the resulting objects. Execute-only strings can be executed without exposing their contents through ordinary read APIs.

## 字符串格式化与可执行源字符串

VM 新增 `cvs` 和 `cvrs`，将格式化结果写入可写字符串缓冲区，并返回与缓冲区共享存储的有效前缀视图；`cvrs` 支持 2 到 36 进制整数。`exec` 现在支持可执行字符串，复用项目 Lexer、Parser 和对象转换流程解析并调度执行。execute-only 字符串可以执行，但普通读取接口仍不能读取其内容。


DeviceN ImageType 1 VM regressions also cover multi-row 12-bit procedure sources and early empty-string termination: complete rows are retained while an incomplete image tail remains transparent. These are focused fixtures, not a claim of general PostScript data-source compatibility; see `DEVELOPMENT_PLAN.md` for validation status.

DeviceN ImageType 1 VM coverage additionally checks early procedure-source termination after a complete row and after a one-byte fragment of the next 12-bit row; incomplete trailing data must remain transparent. See `DEVELOPMENT_PLAN.md` for the narrow fixture boundary and pending Go 1.26 validation.

## PS/EPS rendering and conversion API

The current renderer exposes a shared PS/EPS execution pipeline with output-specific encoders. The supported entry points are:

```go
render.RenderPNG(source, pngWriter, render.Options{DPI: 144})
render.RenderJPEG(source, jpegWriter, 85, color.White, render.Options{DPI: 144})
render.RenderSVG(source, svgWriter, render.Options{})
render.RenderPDF(source, pdfWriter, render.Options{})

// Reader-based entry points buffer input in bounded chunks before execution.
render.RenderPNGReader(inputReader, pngWriter, render.Options{MaxInputBytes: 64 << 20})
```


Reader-based variants are available as `RenderReader`, `RenderPagesReader`, `RenderPNGReader`, `RenderPNGPagesReader`, `RenderJPEGReader`, `RenderJPEGPagesReader`, `RenderSVGReader`, `RenderSVGPagesReader`, and `RenderPDFReader`. They accept an `io.Reader`, check `Options.Context` between read operations, and buffer the source before passing it through the same byte-slice execution pipeline. Selected-page variants are also available as `RenderPNGPageSelectionReader`, `RenderJPEGPageSelectionReader`, `RenderSVGPageSelectionReader`, and `RenderPDFPageSelectionReader`; callback-based page delivery is exposed through `RenderPNGPageSelectionEachReader`, `RenderPNGPagesEachReader`, `RenderJPEGPageSelectionEachReader`, and `RenderJPEGPagesEachReader`. Set `Options.MaxInputBytes` to impose an input-size limit; zero means no explicit limit. A blocked underlying `Read` cannot be interrupted by the context unless that reader itself supports cancellation.

All four output backends are **PARTIAL**, not production-complete. Raster output supports the implemented graphics subset; SVG and PDF preserve supported vector paths, clipping, text runs, and image resources where implemented. Text rendering remains limited to built-in Core 14 metrics and approximate 5x7 raster glyphs; common `fi` and `fl` StandardEncoding ligatures now have dedicated compact bitmaps, alongside selected ASCII and Latin accented/stroked glyphs. The graphics package exposes Adobe StandardEncoding byte-to-glyph-name and reverse lookup. Font dictionaries now carry a 256-entry Encoding array through findfont/currentfont/scalefont/setfont; `show` and `stringwidth` resolve encoded bytes through glyph names for the available printable-ASCII Core 14 metrics and raster glyphs. Custom glyphs without built-in metrics fail explicitly. SVG converts recorded glyph names to Unicode for StandardEncoding and custom glyph-name vectors; unsupported glyph names fail explicitly. PDF uses StandardEncoding as the base encoding, emits custom Type 1 Encoding Differences (including explicit `/.notdef` entries), and writes ToUnicode CMaps only for supported glyph-name mappings; original encoded bytes are preserved without inventing Unicode for `.notdef`. At the graphics API boundary, `show` and `stringwidth` reject `.notdef` because the available Core 14 metric subset has no font-specific `.notdef` advance; rejection is atomic and does not paint or advance text position. SVG rejects undefined glyph names it cannot map to Unicode. Common Arial/ArialMT, TimesNewRomanPS, CourierNewPS, URW Nimbus Sans/Roman/Mono PS, and Liberation Sans/Serif/Mono names are explicitly substituted to the corresponding Helvetica, Times, or Courier Core 14 metrics; this is a metric/base-font fallback, not embedding or reproducing the original font program. Other unsupported fonts and non-ASCII encodings can fail explicitly. Render, RenderPNG, RenderJPEG, and RenderSVG are single-page entry points. RenderPages and RenderSVGPages return per-page outputs, while RenderPDF serializes multiple showpage-delimited pages into one PDF. `Options.MaxPages` caps selected pages and `Options.MaxOutputBytes` caps cumulative encoded output bytes per operation; zero leaves each limit unlimited. DSC-driven page selection uses the full-render device grid when it fits the pixel budget, and falls back to a compact absolute-device-bounds allocation for distant unselected pages. PNG/JPEG multi-page APIs encode each page at its delivery boundary and release the temporary RGBA snapshot immediately, retaining only encoded payloads until the requested output order is restored; broad real-world corpus validation remains open.



### EPS metadata and page geometry

DSC parsing recognizes `%%BoundingBox` and `%%HiResBoundingBox`; the higher-resolution box takes precedence when available. Raster dimensions can be selected with DPI and/or explicit width and height. PNG preserves the raster surface alpha; JPEG composites onto the requested background (white when nil). PDF serializes multiple showpage-delimited pages into one document. Each selected page's ordered paint events are converted to PDF content and page-local resources at its `showpage` boundary, allowing original path/text/image event snapshots to be released before later pages execute; reusable image sample planes are canonicalized incrementally across pages. RenderSVG writes one page; RenderSVGPages returns independent SVG documents per page.

Do not interpret a successfully encoded file as proof of full visual fidelity. Consult the conversion support matrix near the beginning of this README and `DEVELOPMENT_PLAN.md` for verified feature boundaries and remaining compatibility work.


## Command-line conversion

Build the CLI with `go build -o gops ./cmd/gops`. Convert a PS/EPS file by selecting the output extension (or passing `-format`):

```sh
gops -o output.png -dpi 144 input.eps
gops -o output.jpg -quality 92 -background '#ffffff' input.ps
gops -o output.svg input.eps
gops -o output.pdf input.ps
cat input.eps | gops -o output.png -
# Reject inputs larger than 64 MiB (works for files and stdin)
gops -o output.png -max-input-bytes 67108864 -max-pixels 100000000 -max-pages 100 -max-output-bytes 268435456 input.eps
```

The CLI uses the same `render` package APIs as embedded applications. Raster dimensions can be set with `-width` and/or `-height`; JPEG quality and its opaque compositing background are configurable. `-max-input-bytes` optionally caps buffered input size for both file and stdin sources; zero (the default) leaves the input size unlimited. `-max-pixels` caps the raster canvas area before allocation; zero delegates to the renderer default. `-max-pages` caps the number of selected pages converted or retained; zero (the default) is unlimited. `-max-output-bytes` caps cumulative encoded output bytes across the complete conversion; zero (the default) is unlimited. The same limit is available as `render.Options.MaxOutputBytes` and returns `render.ErrOutputTooLarge` when exceeded. For writer-based APIs, a limit error can leave a partial prefix in the caller's writer; the CLI stages files and does not install the rejected output. The PDF object serializer enforces this limit incrementally while writing its final object buffer, so an oversized PDF is stopped before that buffer can grow beyond the configured budget. Page vector content and resource snapshots are still prepared before final serialization, so this is not a strict whole-render peak-memory ceiling. Use `-pages` to select one-based pages with comma-separated numbers and inclusive ranges (for example, `-pages 1,3-5`). With no selection, all pages are rendered. Multi-page PNG, JPEG, and SVG selections are written as numbered files (for example, `output-001.png`, `output-003.png`); selecting one page writes exactly the requested page to the given path. PDF output remains one document containing the selected pages.


## Go build-cache troubleshooting

A failure such as `vet.exe: ... could not import bytes` or `link.exe: cannot open file ...\\go-build\\...-d` where the reported cache artifact does not exist is a Go build-cache/environment failure, not a failed package test. In particular, a missing `*.a` or `*-d` file under the configured `GOCACHE` means the compiler or linker cannot read an intermediate artifact; the test suite may not have reached test execution.

On Windows PowerShell, inspect the configured cache and rebuild it once:

```powershell
go env GOCACHE
go clean -cache
go test ./... -json -timeout=300s
go vet ./...
```

If the cache is on a drive that is intermittently unavailable or cleaned by another process, point Go at a stable writable local directory for the current session, then retry:

```powershell
New-Item -ItemType Directory -Force C:\\go-cache | Out-Null
$env:GOCACHE = 'C:\\go-cache'
go test ./... -json -timeout=300s
go vet ./...
```

Do not interpret this specific missing-cache-artifact failure as a source regression or change test expectations to work around it. If the same failure persists after rebuilding the cache, check free disk space, antivirus/cleanup tools, concurrent Go processes, and permissions on the cache directory. Report the actual package test failures separately once compilation and vet can complete.


## Increment 4711 — cubic-aware SVG path buffer sizing (2026-12-27)

- [x] Replace the fixed per-command SVG path capacity estimate with command-aware sizing: move/line segments and cubic Bézier segments receive separate estimates.
- [x] Preserve the 64 KiB initial-allocation ceiling and guard the line-count estimate before multiplication to avoid integer overflow.
- [x] Add an allocation-reporting benchmark for cubic-heavy paths, comparing the append-based serializer with the existing fmt reference implementation.
- [x] Add a cubic-heavy correctness regression that compares append-based output byte-for-byte with the fmt reference serializer.
- [ ] Run `gofmt -w render/svg.go render/render_test.go`.
- [ ] Run `go test ./render -run '^(TestSVGPathData|TestSVGPathDataPreserves|TestSVGPathDataRejects|TestSVGPathDataSkips)' -count=1`.
- [ ] Run `go test ./render -run '^$' -bench 'BenchmarkSVGPathData(CubicHeavy)?$' -benchmem`.
- [ ] Run `go test ./... -json -timeout=300s` and `go vet ./...`.
- **Status: IMPLEMENTED / VALIDATION PENDING.** GitHub source editing does not provide a Go execution environment; the previous user-reported full-suite pass predates this increment.
- **Scope:** SVG path serialization preallocation only. Output path commands, numeric precision, and geometry semantics are unchanged. Benchmark results are required before claiming a measured performance improvement.


## Increment 4717 — DOS EPS cross-backend paint assertions (2026-12-27)

- Strengthened the existing all-backend DOS EPS integration test to assert actual red raster pixels in PNG/JPEG, native red vector paint and 8×8 viewBox in SVG, and red PDF fill plus 8×8 MediaBox.
- Validation is pending on this increment; run the focused regression and full Go suite before treating it as verified.


## Increment 4718 — real EPS cross-backend paint validation (2026-12-27)

- Strengthened the existing render.TestRenderRepositoryEPSFixtureAcrossBackends test for the pinned public-domain TeX Live test-simple.eps fixture.
- PNG/JPEG checks now inspect decoded pixels and require visible diagonal-stroke paint, not only successful decoding and dimensions.
- SVG checks its 100×100 page geometry and native black vector stroke; PDF checks the matching MediaBox and stroke operator.
- The corpus manifest and provenance README now record this rendering coverage. Fixture bytes and upstream attribution are unchanged.
- The user's full-suite pass reported immediately before this increment does not include these newly added assertions; rerun the focused regression and full suite.


## Increment 4719 — Dore tree JPEG paint verification (2026-12-27)

- The existing render.TestRenderPublicDomainDoreTreeAcrossBackends regression now samples decoded JPEG pixels, requiring color diversity and substantial coverage outside the dominant background.
- The check tolerates JPEG lossiness and complements the existing PNG pixel-diversity assertion, SVG path-count check, and PDF vector path/fill checks.
- The external corpus manifest now registers this render test and its backend assertions. The original public-domain source and provenance remain unchanged.
- Validation of the new JPEG assertions is pending a fresh focused and full Go test run.


## Increment 4720 — Dore tree PNG/JPEG sample agreement (2026-12-27)

- The Dore tree regression now compares decoded PNG and quality-85 JPEG RGB samples at a fixed 4-pixel grid across the 612×612 page.
- The mean absolute per-channel error must remain at or below 20, a lossy-tolerant consistency check that complements each format's independent paint-diversity checks.
- The corpus manifest records this cross-raster criterion. It compares the project's own backends, not an independent Ghostscript golden image; validation is pending a fresh Go test run.


## Increment 4721 — localized raster-difference guard (2026-12-27)

- The Dore tree PNG/JPEG sample comparison now complements its global mean RGB channel error limit (20) with a localized guard: no more than 5% of sampled coordinates may have mean channel error above 64.
- This prevents a small but substantial region of raster divergence from being masked by a low page-wide average. The check remains an internal cross-encoder consistency test, not an independent reference golden; validation is pending a fresh Go test run.

## Increment 4726 — record PDF page-delivery validation (2026-12-27)

- Record the user's report that `go test ./... -json -timeout=300s` completed with all tests passing on the current working revision after the PDF page paint-event delivery-boundary change.
- This is explicitly user-reported validation; this GitHub editing session cannot execute Go tests, `gofmt`, or `go vet ./...`.
- The PDF page-delivery optimization remains subject to continued real-document and memory-profile validation; a passing unit/integration suite is not a claim of complete PDF fidelity.


Vector text regression coverage includes end-to-end uppercase Greek glyph-name encoding checks across SVG text and PDF ToUnicode CMaps, in addition to supplementary-plane and multi-scalar glyph tests.

Unicode text extraction now includes the Adobe `Omicron` and `omicron` glyph names, with SVG and PDF regression coverage for U+039F and U+03BF.

Greek glyph-name Unicode extraction now covers the remaining common uppercase Greek letters and Adobe Greek variant names, with end-to-end SVG/PDF text regressions.

Glyph-name Unicode extraction additionally covers common mathematical operators and set-relation symbols, with SVG/PDF end-to-end regressions.

Glyph-name decoding also covers logical operators, quantifiers, and directional arrow symbols, with cross-format SVG/PDF regression coverage.

Mathematical glyph-name decoding includes gradient (nabla) and suchthat (contains-as-member), with EPS-to-SVG/PDF regressions.

Mathematical glyph-name decoding also supports nabla and the subset/superset family, including negated and equality variants, with SVG/PDF regression coverage.

Mathematical glyph-name decoding includes additional binary operators, angle/parallel/divisibility symbols, and negated subset/superset relations with SVG/PDF regression coverage.


## Increment 4727 — ZapfDingbats Unicode extraction for SVG/PDF

- Added the Adobe ITC Zapf Dingbats Glyph List v2.0 mappings to the shared glyph-name Unicode resolver.
- SVG text now has Unicode extraction for every glyph in the built-in ZapfDingbats encoding; PDF ToUnicode CMaps can use the same glyph-name mappings while retaining the ZapfDingbats base font.
- Added graphics coverage for representative glyphs and every encoded slot, plus an EPS-to-SVG/PDF regression for `a1` (U+2701).
- This is a text-extraction/vector-serialization improvement, not font embedding or faithful ZapfDingbats rasterization.
- **Status: IMPLEMENTED / VALIDATION PENDING.** The connected GitHub editing environment cannot run `gofmt`, `go test`, or `go vet`; no passing result is claimed for this increment.


### Font-scoped glyph-name Unicode resolution

Glyph-name extraction follows the Adobe Glyph List Specification's font-specific rule: the ITC Zapf Dingbats list is consulted only for the PostScript font `ZapfDingbats`. The generic glyph-name resolver does not assign ZapfDingbats meanings to names such as `a1` in unrelated fonts. SVG text serialization and PDF ToUnicode generation/validation use the original font identity (or its resolved PDF base-font identity) when decoding glyph names.
