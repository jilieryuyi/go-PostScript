package vm

import (
    "reflect"
    "testing"

    "github.com/jilieryuyi/go-PostScript/object"
)

func TestStopOnSixtySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSixtySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(726)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
		})},
		stopOnSixtySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall sixty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(726)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall sixty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall sixty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall sixty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSixtySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSixtySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(737)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
		})},
		stopOnSixtySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall sixty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(737)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall sixty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall sixty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall sixty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSixtyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSixtyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(748)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
		})},
		stopOnSixtyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall sixty-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(748)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall sixty-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall sixty-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall sixty-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSixtyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSixtyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(759)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
		})},
		stopOnSixtyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall sixty-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(759)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall sixty-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall sixty-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall sixty-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(770)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
		})},
		stopOnSeventiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(770)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventieth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(781)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
		})},
		stopOnSeventyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(781)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(792)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
		})},
		stopOnSeventySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(792)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(803)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
		})},
		stopOnSeventyThirdElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(803)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(814)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
		})},
		stopOnSeventyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(814)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(825)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
		})},
		stopOnSeventyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(825)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(836)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
		})},
		stopOnSeventySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(836)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(847)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
		})},
		stopOnSeventySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(847)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(858)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
		})},
		stopOnSeventyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(858)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnSeventyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnSeventyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(869)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
		})},
		stopOnSeventyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall seventy-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(869)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall seventy-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall seventy-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall seventy-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnEightiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(880)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
		})},
		stopOnEightiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eightieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(880)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eightieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eightieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eightieth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnEightyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(891)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
		})},
		stopOnEightyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(891)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnEightySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(902)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
		})},
		stopOnEightySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(902)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnEightyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(913)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
		})},
		stopOnEightyThirdElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(913)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnEightyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(924)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
		})},
		stopOnEightyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(924)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnEightyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(935)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
		})},
		stopOnEightyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(935)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnEightySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(946)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
		})},
		stopOnEightySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(946)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnEightySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(957)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
		})},
		stopOnEightySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(957)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnEightyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(968)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
		})},
		stopOnEightyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(968)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnEightyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnEightyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(979)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
		})},
		stopOnEightyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall eighty-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(979)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall eighty-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall eighty-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall eighty-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnNinetyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnNinetyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1034)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
		})},
		stopOnNinetyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall ninety-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1034)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall ninety-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall ninety-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall ninety-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnNinetyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnNinetyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1045)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
		})},
		stopOnNinetyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall ninety-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1045)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall ninety-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall ninety-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall ninety-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnNinetySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnNinetySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1056)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
		})},
		stopOnNinetySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall ninety-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1056)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall ninety-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall ninety-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall ninety-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnNinetySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnNinetySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1067)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
		})},
		stopOnNinetySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall ninety-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1067)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall ninety-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall ninety-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall ninety-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnNinetyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnNinetyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1078)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
		})},
		stopOnNinetyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall ninety-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1078)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall ninety-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall ninety-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall ninety-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnNinetyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnNinetyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1089)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
		})},
		stopOnNinetyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall ninety-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1089)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall ninety-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall ninety-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall ninety-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnOneHundredthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1100)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
		})},
		stopOnOneHundredthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundredth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1100)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundredth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundredth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundredth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnOneHundredFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1111)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
		})},
		stopOnOneHundredFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1111)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnOneHundredSecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1122)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
		})},
		stopOnOneHundredSecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1122)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnOneHundredThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1133)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
		})},
		stopOnOneHundredFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1133)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1144)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
		})},
		stopOnOneHundredFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1144)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1155)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
		})},
		stopOnOneHundredFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1155)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredSixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1166)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
		})},
		stopOnOneHundredSixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1166)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredSeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1177)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
		})},
		stopOnOneHundredSeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1177)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1188)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
		})},
		stopOnOneHundredEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1188)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1199)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
		})},
		stopOnOneHundredNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1199)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredTenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1210)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
		})},
		stopOnOneHundredTenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-tenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1210)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-tenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-tenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-tenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredEleventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredEleventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1221)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
		})},
		stopOnOneHundredEleventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-eleventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1221)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-eleventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-eleventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-eleventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredTwelfthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwelfthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1232)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
		})},
		stopOnOneHundredTwelfthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twelfth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1232)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twelfth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twelfth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twelfth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFourteenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFourteenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1254)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
		})},
		stopOnOneHundredFourteenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fourteenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1254)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fourteenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fourteenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fourteenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFifteenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFifteenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1265)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
		})},
		stopOnOneHundredFifteenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifteenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1265)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifteenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifteenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifteenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredSixteenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixteenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1276)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
		})},
		stopOnOneHundredSixteenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-sixteenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1276)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-sixteenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-sixteenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-sixteenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredSeventeenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSeventeenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1287)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
		})},
		stopOnOneHundredSeventeenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-seventeenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1287)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-seventeenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-seventeenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-seventeenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredEighteenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredEighteenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1298)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
		})},
		stopOnOneHundredEighteenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-eighteenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1298)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-eighteenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-eighteenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-eighteenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredNineteenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredNineteenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1309)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
		})},
		stopOnOneHundredNineteenthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-nineteenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1309)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-nineteenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-nineteenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-nineteenth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredTwentiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1320)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
		})},
		stopOnOneHundredTwentiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twentieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1320)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twentieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twentieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twentieth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredTwentyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1331)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
		})},
		stopOnOneHundredTwentyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1331)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}



func TestStopOnOneHundredTwentySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1342)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
		})},
		stopOnOneHundredTwentySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1342)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}




func TestStopOnOneHundredTwentyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1353)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
		})},
		stopOnOneHundredTwentyThirdElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1353)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}





func TestStopOnOneHundredTwentyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1364)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
		})},
		stopOnOneHundredTwentyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1364)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}






func TestStopOnOneHundredTwentyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1375)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
		})},
		stopOnOneHundredTwentyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1375)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}







func TestStopOnOneHundredTwentySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1386)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
		})},
		stopOnOneHundredTwentySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1386)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredTwentySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1397)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
		})},
		stopOnOneHundredTwentySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1397)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredTwentyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1408)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
		})},
		stopOnOneHundredTwentyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1408)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredTwentyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredTwentyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1419)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
		})},
		stopOnOneHundredTwentyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-twenty-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1419)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-twenty-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-twenty-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-twenty-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1430)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
		})},
		stopOnOneHundredThirtiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirtieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1430)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirtieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirtieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirtieth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1441)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
		})},
		stopOnOneHundredThirtyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1441)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1452)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
		})},
		stopOnOneHundredThirtySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1452)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1463)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
		})},
		stopOnOneHundredThirtyThirdElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1463)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1474)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
		})},
		stopOnOneHundredThirtyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1474)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1485)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
		})},
		stopOnOneHundredThirtyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1485)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1496)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
		})},
		stopOnOneHundredThirtySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1496)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1507)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
		})},
		stopOnOneHundredThirtySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1507)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredThirtyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1518)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
		})},
		stopOnOneHundredThirtyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1518)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredThirtyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredThirtyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1529)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
		})},
		stopOnOneHundredThirtyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-thirty-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1529)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-thirty-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-thirty-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-thirty-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1540)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
		})},
		stopOnOneHundredFortiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fortieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1540)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fortieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fortieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fortieth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1551)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
		})},
		stopOnOneHundredFortyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1551)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1562)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
		})},
		stopOnOneHundredFortySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1562)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1573)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
		})},
		stopOnOneHundredFortyThirdElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1573)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1584)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
		})},
		stopOnOneHundredFortyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1584)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1595)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
		})},
		stopOnOneHundredFortyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1595)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1606)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
		})},
		stopOnOneHundredFortySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1606)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1617)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
		})},
		stopOnOneHundredFortySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1617)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}


func TestStopOnOneHundredFortyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1628)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1485)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
		})},
		stopOnOneHundredFortyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-eighth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1628)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-eighth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-eighth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-eighth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFortyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFortyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1639)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1495)},
			{Kind: object.IntegerKind, Value: int64(1496)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
		})},
		stopOnOneHundredFortyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-forty-ninth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1639)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-forty-ninth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-forty-ninth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-forty-ninth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1650)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
		})},
		stopOnOneHundredFiftiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fiftieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1650)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fiftieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fiftieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fiftieth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1661)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
		})},
		stopOnOneHundredFiftyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1661)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-first-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1672)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
		})},
		stopOnOneHundredFiftySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1672)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-second-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1683)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
		})},
		stopOnOneHundredFiftyThirdElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1683)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-third-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1694)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
		})},
		stopOnOneHundredFiftyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1694)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1705)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
		})},
		stopOnOneHundredFiftyFifthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1705)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1716)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
		})},
		stopOnOneHundredFiftySixthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1716)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftySeventhElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1727)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
		})},
		stopOnOneHundredFiftySeventhElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1727)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftyEighthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1738)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
		})},
		stopOnOneHundredFiftyEighthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1738)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredFiftyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredFiftyNinthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1749)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
		})},
		stopOnOneHundredFiftyNinthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1749)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredSixtiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixtiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1760)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
			{Kind: object.IntegerKind, Value: int64(1760)},
		})},
		stopOnOneHundredSixtiethElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1760)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredSixtyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixtyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1771)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
			{Kind: object.IntegerKind, Value: int64(1760)},
			{Kind: object.IntegerKind, Value: int64(1771)},
		})},
		stopOnOneHundredSixtyFirstElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1771)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredSixtySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixtySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1782)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
			{Kind: object.IntegerKind, Value: int64(1760)},
			{Kind: object.IntegerKind, Value: int64(1771)},
			{Kind: object.IntegerKind, Value: int64(1782)},
		})},
		stopOnOneHundredSixtySecondElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-fifty-seventh-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1782)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-fifty-seventh-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredSixtyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixtyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1804)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
			{Kind: object.IntegerKind, Value: int64(1760)},
			{Kind: object.IntegerKind, Value: int64(1771)},
			{Kind: object.IntegerKind, Value: int64(1782)},
			{Kind: object.IntegerKind, Value: int64(1793)},
			{Kind: object.IntegerKind, Value: int64(1804)},
		})},
		stopOnOneHundredSixtyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-sixty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1804)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-sixty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-sixty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-sixty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredSixtyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixtyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1815)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
			{Kind: object.IntegerKind, Value: int64(1760)},
			{Kind: object.IntegerKind, Value: int64(1771)},
			{Kind: object.IntegerKind, Value: int64(1782)},
			{Kind: object.IntegerKind, Value: int64(1793)},
			{Kind: object.IntegerKind, Value: int64(1804)},
			{Kind: object.IntegerKind, Value: int64(1815)},
		})},
		stopOnOneHundredSixtyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-sixty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1815)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-sixty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-sixty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-sixty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}

func TestStopOnOneHundredSixtySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnOneHundredSixtySixthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1826)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
			{Kind: object.IntegerKind, Value: int64(22)},
			{Kind: object.IntegerKind, Value: int64(33)},
			{Kind: object.IntegerKind, Value: int64(44)},
			{Kind: object.IntegerKind, Value: int64(55)},
			{Kind: object.IntegerKind, Value: int64(66)},
			{Kind: object.IntegerKind, Value: int64(77)},
			{Kind: object.IntegerKind, Value: int64(88)},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.IntegerKind, Value: int64(110)},
			{Kind: object.IntegerKind, Value: int64(121)},
			{Kind: object.IntegerKind, Value: int64(132)},
			{Kind: object.IntegerKind, Value: int64(143)},
			{Kind: object.IntegerKind, Value: int64(154)},
			{Kind: object.IntegerKind, Value: int64(165)},
			{Kind: object.IntegerKind, Value: int64(176)},
			{Kind: object.IntegerKind, Value: int64(187)},
			{Kind: object.IntegerKind, Value: int64(198)},
			{Kind: object.IntegerKind, Value: int64(209)},
			{Kind: object.IntegerKind, Value: int64(220)},
			{Kind: object.IntegerKind, Value: int64(231)},
			{Kind: object.IntegerKind, Value: int64(242)},
			{Kind: object.IntegerKind, Value: int64(253)},
			{Kind: object.IntegerKind, Value: int64(264)},
			{Kind: object.IntegerKind, Value: int64(275)},
			{Kind: object.IntegerKind, Value: int64(286)},
			{Kind: object.IntegerKind, Value: int64(297)},
			{Kind: object.IntegerKind, Value: int64(308)},
			{Kind: object.IntegerKind, Value: int64(319)},
			{Kind: object.IntegerKind, Value: int64(330)},
			{Kind: object.IntegerKind, Value: int64(341)},
			{Kind: object.IntegerKind, Value: int64(352)},
			{Kind: object.IntegerKind, Value: int64(363)},
			{Kind: object.IntegerKind, Value: int64(374)},
			{Kind: object.IntegerKind, Value: int64(385)},
			{Kind: object.IntegerKind, Value: int64(396)},
			{Kind: object.IntegerKind, Value: int64(407)},
			{Kind: object.IntegerKind, Value: int64(418)},
			{Kind: object.IntegerKind, Value: int64(429)},
			{Kind: object.IntegerKind, Value: int64(440)},
			{Kind: object.IntegerKind, Value: int64(451)},
			{Kind: object.IntegerKind, Value: int64(462)},
			{Kind: object.IntegerKind, Value: int64(473)},
			{Kind: object.IntegerKind, Value: int64(484)},
			{Kind: object.IntegerKind, Value: int64(495)},
			{Kind: object.IntegerKind, Value: int64(506)},
			{Kind: object.IntegerKind, Value: int64(517)},
			{Kind: object.IntegerKind, Value: int64(528)},
			{Kind: object.IntegerKind, Value: int64(539)},
			{Kind: object.IntegerKind, Value: int64(550)},
			{Kind: object.IntegerKind, Value: int64(561)},
			{Kind: object.IntegerKind, Value: int64(572)},
			{Kind: object.IntegerKind, Value: int64(583)},
			{Kind: object.IntegerKind, Value: int64(594)},
			{Kind: object.IntegerKind, Value: int64(605)},
			{Kind: object.IntegerKind, Value: int64(616)},
			{Kind: object.IntegerKind, Value: int64(627)},
			{Kind: object.IntegerKind, Value: int64(638)},
			{Kind: object.IntegerKind, Value: int64(649)},
			{Kind: object.IntegerKind, Value: int64(660)},
			{Kind: object.IntegerKind, Value: int64(671)},
			{Kind: object.IntegerKind, Value: int64(682)},
			{Kind: object.IntegerKind, Value: int64(693)},
			{Kind: object.IntegerKind, Value: int64(704)},
			{Kind: object.IntegerKind, Value: int64(715)},
			{Kind: object.IntegerKind, Value: int64(726)},
			{Kind: object.IntegerKind, Value: int64(737)},
			{Kind: object.IntegerKind, Value: int64(748)},
			{Kind: object.IntegerKind, Value: int64(759)},
			{Kind: object.IntegerKind, Value: int64(770)},
			{Kind: object.IntegerKind, Value: int64(781)},
			{Kind: object.IntegerKind, Value: int64(792)},
			{Kind: object.IntegerKind, Value: int64(803)},
			{Kind: object.IntegerKind, Value: int64(814)},
			{Kind: object.IntegerKind, Value: int64(825)},
			{Kind: object.IntegerKind, Value: int64(836)},
			{Kind: object.IntegerKind, Value: int64(847)},
			{Kind: object.IntegerKind, Value: int64(858)},
			{Kind: object.IntegerKind, Value: int64(869)},
			{Kind: object.IntegerKind, Value: int64(880)},
			{Kind: object.IntegerKind, Value: int64(891)},
			{Kind: object.IntegerKind, Value: int64(902)},
			{Kind: object.IntegerKind, Value: int64(913)},
			{Kind: object.IntegerKind, Value: int64(924)},
			{Kind: object.IntegerKind, Value: int64(935)},
			{Kind: object.IntegerKind, Value: int64(946)},
			{Kind: object.IntegerKind, Value: int64(957)},
			{Kind: object.IntegerKind, Value: int64(968)},
			{Kind: object.IntegerKind, Value: int64(979)},
			{Kind: object.IntegerKind, Value: int64(990)},
			{Kind: object.IntegerKind, Value: int64(1001)},
			{Kind: object.IntegerKind, Value: int64(1012)},
			{Kind: object.IntegerKind, Value: int64(1023)},
			{Kind: object.IntegerKind, Value: int64(1034)},
			{Kind: object.IntegerKind, Value: int64(1045)},
			{Kind: object.IntegerKind, Value: int64(1056)},
			{Kind: object.IntegerKind, Value: int64(1067)},
			{Kind: object.IntegerKind, Value: int64(1078)},
			{Kind: object.IntegerKind, Value: int64(1089)},
			{Kind: object.IntegerKind, Value: int64(1100)},
			{Kind: object.IntegerKind, Value: int64(1111)},
			{Kind: object.IntegerKind, Value: int64(1122)},
			{Kind: object.IntegerKind, Value: int64(1133)},
			{Kind: object.IntegerKind, Value: int64(1144)},
			{Kind: object.IntegerKind, Value: int64(1155)},
			{Kind: object.IntegerKind, Value: int64(1166)},
			{Kind: object.IntegerKind, Value: int64(1177)},
			{Kind: object.IntegerKind, Value: int64(1188)},
			{Kind: object.IntegerKind, Value: int64(1199)},
			{Kind: object.IntegerKind, Value: int64(1210)},
			{Kind: object.IntegerKind, Value: int64(1221)},
			{Kind: object.IntegerKind, Value: int64(1232)},
			{Kind: object.IntegerKind, Value: int64(1243)},
			{Kind: object.IntegerKind, Value: int64(1254)},
			{Kind: object.IntegerKind, Value: int64(1265)},
			{Kind: object.IntegerKind, Value: int64(1276)},
			{Kind: object.IntegerKind, Value: int64(1287)},
			{Kind: object.IntegerKind, Value: int64(1298)},
			{Kind: object.IntegerKind, Value: int64(1309)},
			{Kind: object.IntegerKind, Value: int64(1320)},
			{Kind: object.IntegerKind, Value: int64(1331)},
			{Kind: object.IntegerKind, Value: int64(1342)},
			{Kind: object.IntegerKind, Value: int64(1353)},
			{Kind: object.IntegerKind, Value: int64(1364)},
			{Kind: object.IntegerKind, Value: int64(1375)},
			{Kind: object.IntegerKind, Value: int64(1386)},
			{Kind: object.IntegerKind, Value: int64(1397)},
			{Kind: object.IntegerKind, Value: int64(1408)},
			{Kind: object.IntegerKind, Value: int64(1419)},
			{Kind: object.IntegerKind, Value: int64(1430)},
			{Kind: object.IntegerKind, Value: int64(1441)},
			{Kind: object.IntegerKind, Value: int64(1452)},
			{Kind: object.IntegerKind, Value: int64(1463)},
			{Kind: object.IntegerKind, Value: int64(1474)},
			{Kind: object.IntegerKind, Value: int64(1505)},
			{Kind: object.IntegerKind, Value: int64(1506)},
			{Kind: object.IntegerKind, Value: int64(1507)},
			{Kind: object.IntegerKind, Value: int64(1518)},
			{Kind: object.IntegerKind, Value: int64(1529)},
			{Kind: object.IntegerKind, Value: int64(1540)},
			{Kind: object.IntegerKind, Value: int64(1551)},
			{Kind: object.IntegerKind, Value: int64(1562)},
			{Kind: object.IntegerKind, Value: int64(1573)},
			{Kind: object.IntegerKind, Value: int64(1584)},
			{Kind: object.IntegerKind, Value: int64(1595)},
			{Kind: object.IntegerKind, Value: int64(1606)},
			{Kind: object.IntegerKind, Value: int64(1617)},
			{Kind: object.IntegerKind, Value: int64(1628)},
			{Kind: object.IntegerKind, Value: int64(1639)},
			{Kind: object.IntegerKind, Value: int64(1650)},
			{Kind: object.IntegerKind, Value: int64(1661)},
			{Kind: object.IntegerKind, Value: int64(1672)},
			{Kind: object.IntegerKind, Value: int64(1683)},
			{Kind: object.IntegerKind, Value: int64(1694)},
			{Kind: object.IntegerKind, Value: int64(1705)},
			{Kind: object.IntegerKind, Value: int64(1716)},
			{Kind: object.IntegerKind, Value: int64(1727)},
			{Kind: object.IntegerKind, Value: int64(1738)},
			{Kind: object.IntegerKind, Value: int64(1749)},
			{Kind: object.IntegerKind, Value: int64(1760)},
			{Kind: object.IntegerKind, Value: int64(1771)},
			{Kind: object.IntegerKind, Value: int64(1782)},
			{Kind: object.IntegerKind, Value: int64(1793)},
			{Kind: object.IntegerKind, Value: int64(1804)},
			{Kind: object.IntegerKind, Value: int64(1815)},
			{Kind: object.IntegerKind, Value: int64(1826)},
		})},
		stopOnOneHundredSixtyFourthElement,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}

	wrapForall := func(sourceValues []int64, nested object.Object) object.Object {
		body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{nested}}
		body.Children = append(body.Children, object.Object{Kind: object.NameKind, Value: "exec", Executable: true})
		values := make([]object.Object, len(sourceValues))
		for i, value := range sourceValues {
			values[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(values)},
			body,
			{Kind: object.NameKind, Value: "forall", Executable: true},
		}}
	}

	level4Forall := wrapForall([]int64{51, 52}, innerForall)
	level3Forall := wrapForall([]int64{41, 42}, level4Forall)
	level2Forall := wrapForall([]int64{31, 32}, level3Forall)
	level1Forall := wrapForall([]int64{61, 62}, level2Forall)
	outerBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		level1Forall,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(97)},
	}}
	outerValues := make([]object.Object, 21)
	for i := range outerValues {
		outerValues[i] = object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)}
	}
	outerSource := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(outerValues)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outerSource,
		outerBody,
		{Kind: object.NameKind, Value: "forall", Executable: true},
	}}); err != nil {
		t.Fatalf("six-level nested Array Forall one-hundred-sixty-sixth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(1826)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall one-hundred-sixty-sixth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall one-hundred-sixty-sixth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall one-hundred-sixty-sixth-element stop across twenty-one outer iterations = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained six-level nested Array Forall stop marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after six-level nested Array Forall stop = %p, want nil", context.ExecutionStack)
	}
}
