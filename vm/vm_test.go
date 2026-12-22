
func TestExitCrossesTwelveNestedStoppedScopesToFor(t *testing.T) {
	context, err := NewExecutionContext(56, 4, 400)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 96)
	if err != nil {
		t.Fatal(err)
	}

	innerStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(9)},
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Discarded when exit crosses all twelve stopped scopes.
	}}
	seventhStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		innerStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(100)}, // Discarded with the seventh stopped scope.
	}}
	sixthStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		seventhStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(98)}, // Discarded with the sixth stopped scope.
	}}
	fifthStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		sixthStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)}, // Discarded with the fifth stopped scope.
	}}
	fourthStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		fifthStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(96)}, // Discarded with the fourth stopped scope.
	}}
	thirdStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		fourthStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(95)}, // Discarded with the third stopped scope.
	}}
	secondStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		thirdStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(94)}, // Discarded with the second stopped scope.
	}}
	firstStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		secondStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(93)}, // Discarded with the first stopped scope.
	}}
	ninthStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		firstStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(101)}, // Discarded with the ninth stopped scope.
	}}
	tenthStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		ninthStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(102)}, // Discarded with the tenth stopped scope.
	}}
	eleventhStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		tenthStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(103)}, // Discarded with the eleventh stopped scope.
	}}
	twelfthStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		eleventhStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(104)}, // Discarded with the twelfth stopped scope.
	}}
	forBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		twelfthStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(92)}, // Discarded by the for exit.
	}}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
		forBody,
		{Kind: object.NameKind, Value: "for", Executable: true},
		{Kind: object.IntegerKind, Value: int64(9)}, // Runs after exit crosses all stopped scopes.
	}}); err != nil {
		t.Fatalf("for containing twelve nested stopped/exit scopes: %v", err)
	}

	// exit targets for outside all twelve stopped operators. No stopped
	// operator completes normally; the current for value remains while
	// remaining iterations and post-exit body work are skipped.
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(9)},
		{Kind: object.IntegerKind, Value: int64(9)},
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after exit through twelve stopped scopes to for = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after exit through twelve stopped scopes to for = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after exit through twelve stopped scopes to for = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained twelve stopped/for marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after exit through twelve stopped scopes to for = %p, want nil", context.ExecutionStack)
	}
}




func TestExitCrossesTwelveNestedStoppedScopesToLoop(t *testing.T) {
	context, err := NewExecutionContext(64, 4, 440)
	if err != nil {
		t.Fatal(err)