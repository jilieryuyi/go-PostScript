# Increment 5826: repair currentfile stream adapter import failure

## Failure evidence

The latest root `debug.log` at commit `051507661fa2370f042f9b90602c40ae72e80f88` pulled main through `870683e`, then the focused Document command failed at compile time:

```
document/stream.go:9:2: object redeclared in this block
document/stream.go:6:2: other declaration of object
document/stream.go:9:2: "github.com/jilieryuyi/go-PostScript/object" imported and not used
FAIL github.com/jilieryuyi/go-PostScript/document [build failed]
```

## Fix

Removed the duplicate `object` import from `document/stream.go`. No runtime behavior changed.

## Validation state

The failing Document compile prevented the run from reaching VM tests. Increment 5825's VM currentfile and shared-cursor tests are still unverified.

Run:

```sh
go test ./document -run '^(TestProgramStream|TestNilProgramStream)' -count=1 -timeout=60s
go test ./vm -run '^TestCurrentFileOperator' -count=1 -timeout=60s
go test ./document -run '^TestProgramStreamCurrentFileSharesParserCursor$' -count=1 -timeout=60s
```

## Next

After these focused tests pass, add the execution driver that interleaves ProgramStream and one persistent VM interpreter. Then implement streaming ASCII85Decode/FlateDecode and file-backed image DataSource handling, using `eps/icons/outline/brand-parsinta.eps` as the end-to-end acceptance case. Keep strict hexadecimal-string parsing.
