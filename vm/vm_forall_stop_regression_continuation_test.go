package vm

import (
	"reflect"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
)

func TestStopOnFiveHundredAndNineteenthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndNineteenthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5709)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndNineteenthElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-nineteenth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5709)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-nineteenth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-nineteenth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-nineteenth-element stop across twenty-one outer iterations = %d, want 0", got)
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


func TestStopOnFiveHundredAndTwentiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndTwentiethElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5720)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
		5720,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndTwentiethElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-twentieth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5720)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-twentieth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-twentieth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-twentieth-element stop across twenty-one outer iterations = %d, want 0", got)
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


func TestStopOnFiveHundredAndTwentyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndTwentyFirstElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5731)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
		5720,
		5731,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndTwentyFirstElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-twenty-first-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5731)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-twenty-first-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-twenty-first-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-twenty-first-element stop across twenty-one outer iterations = %d, want 0", got)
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


func TestStopOnFiveHundredAndTwentySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndTwentySecondElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5742)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
		5720,
		5731,
		5742,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndTwentySecondElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-twenty-second-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5742)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-twenty-second-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-twenty-second-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-twenty-second-element stop across twenty-one outer iterations = %d, want 0", got)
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


func TestStopOnFiveHundredAndTwentyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndTwentyThirdElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5753)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
		5720,
		5731,
		5742,
		5753,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndTwentyThirdElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-twenty-third-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5753)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-twenty-third-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-twenty-third-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-twenty-third-element stop across twenty-one outer iterations = %d, want 0", got)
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


func TestStopOnFiveHundredAndTwentyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndTwentyFourthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5764)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
		5720,
		5731,
		5742,
		5753,
		5764,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndTwentyFourthElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-twenty-fourth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5764)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-twenty-fourth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-twenty-fourth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-twenty-fourth-element stop across twenty-one outer iterations = %d, want 0", got)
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


func TestStopOnFiveHundredAndTwentyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations(t *testing.T) {
	context, err := NewExecutionContext(256, 4, 4194304)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1024)
	if err != nil {
		t.Fatal(err)
	}

	stopOnFiveHundredAndTwentyFifthElement := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5775)},
		{Kind: object.NameKind, Value: "eq", Executable: true},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "stop", Executable: true},
		}},
		{Kind: object.NameKind, Value: "if", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
	}}
	innerSourceValues := []int64{
		11, 22, 33, 44, 55, 66, 77, 88, 99, 110, 121, 132, 143, 154, 165, 176,
		187, 198, 209, 220, 231, 242, 253, 266, 275, 286, 297, 308, 319, 330, 341, 352,
		363, 374, 385, 396, 407, 418, 429, 440, 451, 462, 473, 484, 495, 506, 517, 528,
		539, 550, 561, 572, 583, 594, 605, 616, 627, 638, 649, 660, 671, 682, 693, 704,
		715, 726, 737, 748, 759, 770, 781, 792, 803, 814, 825, 836, 847, 858, 869, 880,
		891, 902, 913, 924, 935, 946, 957, 968, 979, 990, 1001, 1012, 1023, 1034, 1045, 1056,
		1067, 1078, 1089, 1100, 1111, 1122, 1133, 1144, 1155, 1166, 1177, 1188, 1199, 1210, 1221, 1232,
		1243, 1254, 1266, 1276, 1287, 1298, 1309, 1320, 1331, 1342, 1353, 1364, 1375, 1386, 1397, 1408,
		1419, 1430, 1441, 1452, 1463, 1474, 1505, 1506, 1507, 1518, 1529, 1540, 1551, 1562, 1573, 1584,
		1595, 1606, 1617, 1628, 1639, 1650, 1661, 1672, 1683, 1694, 1705, 1716, 1727, 1738, 1749, 1760,
		1771, 1782, 1793, 1804, 1815, 1826, 1837, 1848, 1859, 1870, 1881, 1892, 1903, 1914, 1925, 1936,
		1947, 1958, 1969, 1980, 1991, 2002, 2013, 2024, 2035, 2046, 2057, 2068, 2079, 2090, 2101, 2112,
		2123, 2134, 2145, 2156, 2167, 2178, 2189, 2200, 2211, 2222, 2233, 2244, 2255, 2266, 2277, 2288,
		2299, 2310, 2321, 2332, 2343, 2354, 2365, 2376, 2387, 2398, 2409, 2420, 2431, 2442, 2453, 2464,
		2475, 2486, 2497, 2508, 2519, 2530, 2541, 2552, 2563, 2664, 2665, 2666, 2667, 2668, 2669, 2660, 2661, 2662, 2673, 2684, 2695, 2706, 2717, 2728, 2739, 2750, 2761, 2772, 2783, 2794, 2805, 2816, 2827, 2838, 2849, 2860, 2871, 2882, 2893, 2904, 2915, 2926, 2937, 2948, 2959, 2970, 2981, 2992, 3003, 3014, 3025, 3036, 3047, 3058, 3069, 3080, 3091, 3102, 3113, 3124, 3135, 3146, 3157, 3168, 3179, 3190, 3201, 3212, 3223, 3234, 3245, 3256, 3267, 3278, 3289, 3300, 3311, 3322, 3421, 3432, 3443, 3454, 3465, 3476, 3487, 3498, 3509, 3520, 3531, 3542, 3553, 3564, 3575, 3586, 3597, 3608, 3619, 3630, 3641, 3652, 3663, 3674, 3685, 3696, 3707, 3718, 3729, 3740, 3751, 3762, 3773, 3784, 3795, 3806, 3817, 3828, 3839, 3850, 3861, 3872, 3883, 3894, 3905, 3916, 3927, 3938, 3949, 3960, 3971, 3982, 3993, 4004, 4015, 4026, 4037, 4048, 4059, 4070,
		4081,
		4092,
		4103,
		4114,
		4125,
		4136,
		4147,
		4158,
		4169,
		4180,
		4191,
		4202,
		4213,
		4224,
		4235,
		4246,
		4257,
		4268,
		4279,
		4290,
		4301,
		4312,
		4323,
		4334,
		4345,
		4356,
		4367,
		4378,
		4389,
		4400,
		4411,
		4422,
		4433,
		4444,
		4455,
		4466,
		4477,
		4488,
		4499,
		4510,
		4521,
		4532,
		4543,
		4554,
		4565,
		4576,
		4587,
		4598,
		4609,
		4620,
		4631,
		4642,
		4653,
		4664,
		4675,
		4686,
		4697,
		4708,
		4719,
		4730,
		4741,
		4752,
		4763,
		4774,
		4785,
		4796,
		4807,
		4818,
		4829,
		4840,
		4851,
		4862,
		4873,
		4884,
		4895,
		4906,
		4917,
		4928,
		4939,
		4950,
		4961,
		4972,
		4983,
		4994,
		5005,
		5016,
		5027,
		5038,
		5049,
		5060,
		5071,
		5082,
		5093,
		5104,
		5115,
		5126,
		5137,
		5148,
		5159,
		5170,
		5181,
		5192,
		5203,
		5214,
		5225,
		5236,
		5247,
		5258,
		5269,
		5280,
		5291,
		5302,
		5313,
		5324,
		5335,
		5346,
		5357,
		5368,
		5379,
		5390,
		5401,
		5412,
		5423,
		5434,
		5445,
		5456,
		5467,
		5478,
		5489,
		5500,
		5511,
		5522,
		5533,
		5544,
		5555,
		5566,
		5577,
		5588,
		5599,
		5610,
		5621,
		5632,
		5643,
		5654,
		5665,
		5676,
		5687,
		5698,
		5709,
		5720,
		5731,
		5742,
		5753,
		5764,
		5775,
	}
	
	innerValues := make([]object.Object, len(innerSourceValues))
	for i, value := range innerSourceValues {
		innerValues[i] = object.Object{Kind: object.IntegerKind, Value: value}
	}
	innerForall := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom(innerValues)}, stopOnFiveHundredAndTwentyFifthElement, {Kind: object.NameKind, Value: "forall", Executable: true}}}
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
		t.Fatalf("six-level nested Array Forall five-hundred-and-twenty-fifth-element stop preserving twenty-one outer iterations: %v", err)
	}

	want := make([]object.Object, 0, 21*8)
	for i := range outerValues {
		want = append(want,
			object.Object{Kind: object.IntegerKind, Value: int64((i + 1) * 101)},
			object.Object{Kind: object.IntegerKind, Value: int64(61)},
			object.Object{Kind: object.IntegerKind, Value: int64(31)},
			object.Object{Kind: object.IntegerKind, Value: int64(41)},
			object.Object{Kind: object.IntegerKind, Value: int64(51)},
			object.Object{Kind: object.IntegerKind, Value: int64(5775)},
			object.Object{Kind: object.BooleanKind, Value: true},
			object.Object{Kind: object.IntegerKind, Value: int64(97)},
		)
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after six-level nested Array Forall five-hundred-and-twenty-fifth-element stop across twenty-one outer iterations = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.At(index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after six-level nested Array Forall five-hundred-and-twenty-fifth-element stop across twenty-one outer iterations = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after six-level nested Array Forall five-hundred-and-twenty-fifth-element stop across twenty-one outer iterations = %d, want 0", got)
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
