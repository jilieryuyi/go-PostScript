# Increment 5812: isolate the outline corpus failure and identify currentfile image-stream parsing gap

## Evidence from the latest root `debug.log`

The command combined both outline groups under one 600-second Go test process:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=600s
```

The PNG group discovered and attempted all 5,750 EPS/PNG pairs. Exactly 5,749 subtests passed; only `brand-parsinta` failed. Its renderer error is:

```text
document: parse PostScript source: lexer: invalid byte in hexadecimal string at 102:60
```

The failing EPS declares a current-file ASCII85 filter for a Flate-compressed image:

```postscript
/cairo_ascii85_file currentfile /ASCII85Decode filter def
...
/DataSource cairo_ascii85_file /FlateDecode filter
...
cairo_image
<raw ASCII85 payload ending in ~>
```

The ASCII85 payload is an inline current-file data stream, not a lexical `<~...~>` string. Its legal ASCII85 alphabet includes `<`; the eager lexer currently sees that byte as a PostScript hexadecimal-string opener. `parser.Parse` calls `lexer.New(source).All()` before VM execution, so the VM's image/filter data-source handling cannot consume the stream before the lexer tries to tokenize it. This is a real parser/stream-boundary capability gap, not a bad PNG reference and not evidence that the EPS payload is malformed.

The SVG group began in the same test process but did not finish: the overall 600-second deadline expired while the `gauge` subtest was running. Its result is unknown; no SVG corpus pass is claimed.

## Work and next implementation

- [x] Inspect the new debug log and count the exact PNG corpus outcomes.
- [x] Identify the single failing EPS and trace its currentfile/ASCII85 stream syntax to the eager lexer.
- [x] Identify that the combined test command shares one 600-second timeout across PNG and SVG.
- [ ] Implement a correct lexer/parser-to-VM boundary for currentfile ASCII85 image data; do not weaken hexadecimal-string validation or broadly skip malformed EPS files.
- [ ] Add a focused regression using `eps/icons/outline/brand-parsinta.eps` and verify actual PNG rendering against its same-name PNG reference.
- [ ] Run the SVG corpus in a separate Go test process with its own timeout.

## Focused commands

First isolate the failing EPS after the stream-boundary fix:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconPNGReferences$/^brand-parsinta$' -count=1 -v -timeout=120s
```

Then run the SVG group independently so its timeout is not consumed by PNG rendering:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconSVGGeometryReferences$' -count=1 -v -timeout=600s
```

**Status: ONE REAL PNG PARSE FAILURE IDENTIFIED / SVG GROUP TIMED OUT IN COMBINED RUN / STREAM SUPPORT NOT YET IMPLEMENTED.**
