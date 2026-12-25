package vm

import (
	"errors"
	"fmt"
	"testing"
)

// TestPostScriptErrorNameCoversPLRM3StandardErrorSet keeps the public error
// classifier aligned with the complete standard error-name table in PLRM3
// Section 8.1. Wrapping must not lose the language-level classification.
func TestPostScriptErrorNameCoversPLRM3StandardErrorSet(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "configurationerror", err: ErrConfigurationError, want: "configurationerror"},
		{name: "dictfull", err: ErrDictFull, want: "dictfull"},
		{name: "dictstackoverflow", err: ErrDictStackOverflow, want: "dictstackoverflow"},
		{name: "dictstackunderflow", err: ErrDictStackUnderflow, want: "dictstackunderflow"},
		{name: "execstackoverflow", err: ErrExecStackOverflow, want: "execstackoverflow"},
		{name: "handleerror", err: ErrHandleError, want: "handleerror"},
		{name: "interrupt", err: ErrInterrupt, want: "interrupt"},
		{name: "invalidaccess", err: ErrInvalidAccess, want: "invalidaccess"},
		{name: "invalidexit", err: ErrInvalidExit, want: "invalidexit"},
		{name: "invalidfileaccess", err: ErrInvalidFileAccess, want: "invalidfileaccess"},
		{name: "invalidfont", err: ErrInvalidFont, want: "invalidfont"},
		{name: "invalidrestore", err: ErrInvalidRestore, want: "invalidrestore"},
		{name: "ioerror", err: ErrIOError, want: "ioerror"},
		{name: "limitcheck", err: ErrLimitCheck, want: "limitcheck"},
		{name: "nocurrentpoint", err: ErrNoCurrentPoint, want: "nocurrentpoint"},
		{name: "rangecheck", err: ErrRangeCheck, want: "rangecheck"},
		{name: "stackoverflow", err: ErrStackOverflow, want: "stackoverflow"},
		{name: "stackunderflow", err: ErrStackUnderflow, want: "stackunderflow"},
		{name: "syntaxerror", err: ErrSyntaxError, want: "syntaxerror"},
		{name: "timeout", err: ErrTimeout, want: "timeout"},
		{name: "typecheck", err: ErrTypeCheck, want: "typecheck"},
		{name: "undefined", err: ErrUndefinedName, want: "undefined"},
		{name: "undefinedfilename", err: ErrUndefinedFilename, want: "undefinedfilename"},
		{name: "undefinedresource", err: ErrUndefinedResource, want: "undefinedresource"},
		{name: "undefinedresult", err: ErrUndefinedResult, want: "undefinedresult"},
		{name: "unmatchedmark", err: ErrUnmatchedMark, want: "unmatchedmark"},
		{name: "unregistered", err: ErrUnregistered, want: "unregistered"},
		{name: "VMerror", err: ErrVMError, want: "VMerror"},
	}
	if got := len(tests); got != 28 {
		t.Fatalf("standard error cases = %d, want 28", got)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wrapped := fmt.Errorf("operator context: %w", test.err)
			got, ok := PostScriptErrorName(wrapped)
			if !ok || got != test.want {
				t.Fatalf("PostScriptErrorName(%v) = %q, %v; want %q, true", wrapped, got, ok, test.want)
			}
		})
	}
}

func TestPostScriptErrorNameStillRejectsUnclassifiedHostErrors(t *testing.T) {
	for _, err := range []error{
		nil,
		ErrExecutionLimit,
		errors.New("vm: ioerror: host message only"),
		errors.New("custom operator failure"),
	} {
		if got, ok := PostScriptErrorName(err); ok || got != "" {
			t.Errorf("PostScriptErrorName(%v) = %q, %v; want empty, false", err, got, ok)
		}
	}
}
