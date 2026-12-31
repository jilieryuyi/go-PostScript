# Increment 5827: execute ProgramStream with one persistent VM

## Input validation evidence

The latest root `debug.log` at commit `21a1e02` confirms the focused Document parser-stream tests passed in 3.007s. It does not include the VM currentfile or shared-cursor tests; those remain unverified.

## Implementation

Added `ProgramStream.ExecuteAll(*vm.Interpreter)`:

- obtains the stable source-backed CurrentFile capability;
- temporarily binds it to the interpreter's ExecutionContext;
- alternates parsing one top-level Program and executing it before requesting the next;
- reuses the same Interpreter and context, preserving operand and dictionary state;
- restores the previous CurrentFile binding on return;
- wraps parse/runtime failures with the top-level object index.

Added tests for persistent dictionary/operand state, currentfile availability, and nil stream handling.

## Validation pending

```sh
go test ./document -run '^(TestProgramStreamExecuteAll|TestNilProgramStreamExecuteAll)$' -count=1 -timeout=60s
```

## Known limitations

Procedure bodies remain eagerly parsed, so currentfile inside a procedure body is not solved. Incremental ASCII85Decode/FlateDecode, image DataSource integration, and real `eps/icons/outline/brand-parsinta.eps` conversion remain open. Strict hex-string validation is unchanged.
