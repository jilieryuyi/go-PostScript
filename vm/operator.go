package vm

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

// OperatorFunc executes one built-in or user-registered operator.
type OperatorFunc func(*ExecutionContext) error

// OperatorRegistry maps executable operator names to implementations.
type OperatorRegistry struct {
	operators map[string]OperatorFunc
}

func NewOperatorRegistry() *OperatorRegistry {
	return &OperatorRegistry{operators: make(map[string]OperatorFunc)}
}

func (r *OperatorRegistry) Register(name string, operator OperatorFunc) error {
	if r == nil { return fmt.Errorf("vm: nil operator registry") }
	if name == "" { return fmt.Errorf("vm: empty operator name") }
	if operator == nil { return fmt.Errorf("vm: nil operator implementation for %q", name) }
	if r.operators == nil {
		r.operators = make(map[string]OperatorFunc)
	}
	if _, exists := r.operators[name]; exists { return fmt.Errorf("vm: operator %q already registered", name) }
	r.operators[name] = operator
	return nil
}

func (r *OperatorRegistry) Has(name string) bool {
	if r == nil { return false }
	_, ok := r.operators[name]
	return ok
}

// Names returns registered operator names in deterministic lexical order.
func (r *OperatorRegistry) Names() []string {
	if r == nil { return nil }
	names := make([]string, 0, len(r.operators))
	for name := range r.operators { names = append(names, name) }
	sort.Strings(names)
	return names
}

func (r *OperatorRegistry) Execute(name string, context *ExecutionContext) error {
	if r == nil { return fmt.Errorf("vm: nil operator registry") }
	if context == nil { return fmt.Errorf("vm: nil execution context") }
	operator, ok := r.operators[name]
	if !ok { return fmt.Errorf("vm: unknown operator %q", name) }
	if err := context.Tick(); err != nil { return err }
	return operator(context)
}

// NewStandardOperatorRegistryWithError creates the core operator set and reports invalid built-in registrations.
func NewStandardOperatorRegistryWithError() (*OperatorRegistry, error) {
	registry := NewOperatorRegistry()
	if err := registry.Register("dup", operatorDup); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exch", operatorExch); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("pop", operatorPop); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("clear", operatorClear); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("count", operatorCount); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("countdictstack", operatorCountDictStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("dictstack", operatorDictStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cleardictstack", operatorClearDictStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("countexecstack", operatorCountExecStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("execstack", operatorExecStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("add", operatorAdd); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("sub", operatorSub); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("mul", operatorMul); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("div", operatorDiv); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("idiv", operatorIDiv); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("mod", operatorMod); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("dict", operatorDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("def", operatorDef); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("begin", operatorBegin); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("end", operatorEnd); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("currentdict", operatorCurrentDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("load", operatorLoad); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("store", operatorStore); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("where", operatorWhere); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("systemdict", operatorSystemDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("userdict", operatorUserDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exec", operatorExec); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvs", operatorCVS); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvrs", operatorCVRS); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("bind", operatorBind); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("if", operatorIf); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ifelse", operatorIfElse); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("repeat", operatorRepeat); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("loop", operatorLoop); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exit", operatorExit); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("stop", operatorStop); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("stopped", operatorStopped); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("array", operatorArray); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("length", operatorLength); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("maxlength", operatorMaxLength); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("known", operatorKnown); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("undef", operatorUndef); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("get", operatorGet); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("put", operatorPut); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("aload", operatorAload); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("astore", operatorAstore); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("copy", operatorCopy); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("index", operatorIndex); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("roll", operatorRoll); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("mark", operatorMark); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cleartomark", operatorClearToMark); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("counttomark", operatorCountToMark); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("string", operatorString); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("getinterval", operatorGetInterval); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("putinterval", operatorPutInterval); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("search", operatorSearch); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("anchorsearch", operatorAnchorSearch); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("eq", operatorEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ne", operatorNotEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("lt", operatorLessThan); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("le", operatorLessEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("gt", operatorGreaterThan); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ge", operatorGreaterEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("and", operatorAnd); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("or", operatorOr); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("xor", operatorXor); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("not", operatorNot); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("bitshift", operatorBitshift); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("neg", operatorNeg); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("abs", operatorAbs); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ceiling", operatorCeiling); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("floor", operatorFloor); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("round", operatorRound); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("truncate", operatorTruncate); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("sqrt", operatorSqrt); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ln", operatorLn); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("log", operatorLog); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("sin", operatorSin); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cos", operatorCos); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("type", operatorType); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("readonly", operatorReadOnly); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("executeonly", operatorExecuteOnly); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("noaccess", operatorNoAccess); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvx", operatorCvx); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvlit", operatorCvlit); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvi", operatorCvi); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvr", operatorCvr); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvn", operatorCvn); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	return registry, nil
}


// NewStandardOperatorRegistry creates the core operator set. The checked
// constructor is used internally so invalid built-in definitions cannot be
// silently ignored. A failure indicates a programming error in this fixed set.
func NewStandardOperatorRegistry() *OperatorRegistry {
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		panic(err)
	}
	return registry
}

func operatorDup(context *ExecutionContext) error {
	value, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	return context.OperandStack.Push(value)
}

func operatorExch(context *ExecutionContext) error {
	top, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	below, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	if err := context.OperandStack.Push(top); err != nil { return err }
	return context.OperandStack.Push(below)
}

func operatorPop(context *ExecutionContext) error {
	_, err := context.OperandStack.Pop()
	return err
}

func operatorClear(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: clear requires an available execution context and operand stack")
	}
	context.OperandStack.Clear()
	return nil
}

// operatorCount pushes the operand-stack depth before the result is added.
func operatorCount(context *ExecutionContext) error {
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(context.OperandStack.Len())})
}

// operatorCountDictStack pushes the current dictionary-stack depth.
func operatorCountDictStack(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil || context.DictionaryStack == nil {
		return fmt.Errorf("vm: countdictstack requires an available execution and dictionary stack")
	}
	if err := context.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(context.DictionaryStack.Len())})
}

// operatorDictStack copies the dictionary stack into an array in bottom-to-top
// order and returns a shared view of the populated prefix.
func operatorDictStack(context *ExecutionContext) error {
	if context == nil || context.DictionaryStack == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: dictstack requires available execution, operand, and dictionary stacks")
	}
	if err := context.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	operand, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if operand.Kind != object.ArrayKind {
		return fmt.Errorf("vm: dictstack requires an array")
	}
	array, ok := operand.Value.(*object.Array)
	if !ok || array == nil {
		return fmt.Errorf("vm: dictstack received malformed array payload %T", operand.Value)
	}
	if array.Access() != object.ReadWrite {
		return fmt.Errorf("vm: dictstack requires a writable array")
	}
	depth := context.DictionaryStack.Len()
	if array.Len() < depth {
		return fmt.Errorf("vm: dictstack array length %d is smaller than dictionary depth %d", array.Len(), depth)
	}

	// Validate and snapshot the complete source before mutating the destination.
	pending := make([]object.Object, depth)
	for index, dictionary := range context.DictionaryStack.values {
		if dictionary == nil {
			return fmt.Errorf("vm: dictstack contains nil dictionary at index %d", index)
		}
		pending[index] = object.Object{Kind: object.DictionaryKind, Value: dictionary}
	}
	for index, value := range pending {
		if err := array.Put(index, value); err != nil {
			return err
		}
	}
	subarray, err := array.Slice(0, depth)
	if err != nil {
		return err
	}
	if _, err := context.OperandStack.Pop(); err != nil {
		return err
	}
	return context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: subarray})
}

// operatorCountExecStack pushes the number of objects pending on the execution stack.
// visibleExecutionStackSnapshot returns language-visible execution objects
// in bottom-to-top order. Private interpreter control markers are excluded;
// both countexecstack and execstack use this single definition of depth.
func visibleExecutionStackSnapshot(stack *ExecutionStack) []object.Object {
	if stack == nil {
		return nil
	}
	visible := make([]object.Object, 0, stack.Len())
	for _, value := range stack.values {
		if value.Kind == object.InvalidKind {
			if _, internal := value.Value.(*executionMarker); internal {
				continue
			}
		}
		visible = append(visible, value)
	}
	return visible
}

func operatorCountExecStack(context *ExecutionContext) error {
	if context.ExecutionStack == nil {
		return fmt.Errorf("vm: execution stack is unavailable")
	}
	depth := len(visibleExecutionStackSnapshot(context.ExecutionStack))
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(depth)})
}

// operatorExecStack copies pending execution objects into the supplied array.
// Element zero receives the bottommost visible object and element n-1 the top.
func operatorExecStack(context *ExecutionContext) error {
	if context.ExecutionStack == nil {
		return fmt.Errorf("vm: execstack requires an active interpreter")
	}
	operand, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if operand.Kind != object.ArrayKind {
		return fmt.Errorf("vm: execstack requires an array")
	}
	array, ok := operand.Value.(*object.Array)
	if !ok || array == nil {
		return fmt.Errorf("vm: execstack received malformed array payload %T", operand.Value)
	}
	if array.Access() != object.ReadWrite {
		return fmt.Errorf("vm: execstack requires a writable array")
	}

	pending := visibleExecutionStackSnapshot(context.ExecutionStack)
	if array.Len() < len(pending) {
		return fmt.Errorf("vm: execstack array length %d is smaller than execution depth %d", array.Len(), len(pending))
	}
	// Write only after validating the complete destination range.
	for index, value := range pending {
		if err := array.Put(index, value); err != nil {
			return err
		}
	}
	subarray, err := array.Slice(0, len(pending))
	if err != nil {
		return err
	}
	if _, err := context.OperandStack.Pop(); err != nil {
		return err
	}
	return context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: subarray})
}

func numeric(value object.Object) (float64, bool) {
	switch value.Kind {
	case object.IntegerKind:
		v, ok := value.Value.(int64)
		return float64(v), ok
	case object.RealKind:
		v, ok := value.Value.(float64)
		return v, ok
	default:
		return 0, false
	}
}

func binaryNumeric(context *ExecutionContext, operation string, integerResult bool) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operation)
	}
	right, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	left, err := context.OperandStack.Peek(1)
	if err != nil { return err }

	if integerResult && left.Kind == object.IntegerKind && right.Kind == object.IntegerKind {
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		if !lok || !rok { return fmt.Errorf("vm: malformed integer operand") }
		a, b, result := big.NewInt(l), big.NewInt(r), new(big.Int)
		switch operation {
		case "add": result.Add(a, b)
		case "sub": result.Sub(a, b)
		case "mul": result.Mul(a, b)
		default: return fmt.Errorf("vm: unsupported integer operation %q", operation)
		}
		_, _ = context.OperandStack.Pop()
		_, _ = context.OperandStack.Pop()
		if result.IsInt64() {
			return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: result.Int64()})
		}
		real, _ := new(big.Float).SetInt(result).Float64()
		return context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: real})
	}

	l, lok := numeric(left)
	r, rok := numeric(right)
	if !lok || !rok { return fmt.Errorf("vm: numeric operator requires integer or real operands") }
	var result float64
	switch operation {
	case "add": result = l + r
	case "sub": result = l - r
	case "mul": result = l * r
	case "div":
		if r == 0 { return fmt.Errorf("vm: division by zero") }
		result = l / r
	default: return fmt.Errorf("vm: unsupported numeric operation %q", operation)
	}
	if math.IsInf(result, 0) || math.IsNaN(result) { return fmt.Errorf("vm: numeric result is not finite") }
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}

func operatorAdd(c *ExecutionContext) error { return binaryNumeric(c, "add", true) }
func operatorSub(c *ExecutionContext) error { return binaryNumeric(c, "sub", true) }
func operatorMul(c *ExecutionContext) error { return binaryNumeric(c, "mul", true) }
func operatorDiv(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: div requires an available execution context and operand stack")
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	r, ok := numeric(right)
	if !ok { return fmt.Errorf("vm: div requires integer or real operands") }
	if r == 0 { return fmt.Errorf("vm: division by zero") }
	return binaryNumeric(c, "div", false)
}


// operatorDict creates a dictionary with the requested maximum entry count.
func operatorDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: dict requires an available execution context and operand stack")
	}
	size, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, ok := size.Value.(int64)
	if size.Kind != object.IntegerKind || !ok || n < 0 || n > int64(^uint(0)>>1) {
		return fmt.Errorf("vm: dict requires a non-negative integer capacity")
	}
	dictionary, err := object.NewDictionary(int(n))
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
}

// operatorDef defines a literal name in the current dictionary.
func operatorDef(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: def requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	name, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if name.Kind != object.LiteralNameKind {
		return fmt.Errorf("vm: def requires a literal name key")
	}
	if _, ok := name.Value.(string); !ok { return fmt.Errorf("vm: def name has malformed payload %T", name.Value) }
	dictionary, err := c.DictionaryStack.Current()
	if err != nil { return err }
	if err := dictionary.Put(name, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

// operatorBegin pushes a dictionary object onto the dictionary stack.
func operatorBegin(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: begin requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != object.DictionaryKind { return fmt.Errorf("vm: begin requires a dictionary") }
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: begin received malformed dictionary object") }
	if access := dictionary.Access(); access == object.ExecuteOnly || access == object.NoAccess {
		return fmt.Errorf("vm: begin requires a readable dictionary")
	}
	if err := c.DictionaryStack.Push(dictionary); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorEnd(c *ExecutionContext) error {
	if c == nil || c.DictionaryStack == nil || c.DictionaryStack.Len() == 0 {
		return ErrEmptyDictStack
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	permanentDepth, err := c.permanentDictionaryDepth()
	if err != nil {
		return err
	}
	if c.DictionaryStack.Len() <= permanentDepth {
		return ErrDictStackUnderflow
	}
	_, err = c.DictionaryStack.Pop()
	return err
}

// operatorClearDictStack removes all temporary dictionaries while preserving
// the permanent dictionaries installed by InitializeDictionaries.
func operatorClearDictStack(c *ExecutionContext) error {
	if c == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: cleardictstack requires an available dictionary stack")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	permanentDepth, err := c.permanentDictionaryDepth()
	if err != nil {
		return err
	}
	for c.DictionaryStack.Len() > permanentDepth {
		if _, err := c.DictionaryStack.Pop(); err != nil {
			return err
		}
	}
	return nil
}

func operatorCurrentDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: currentdict requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	dictionary, err := c.DictionaryStack.Current()
	if err != nil { return err }
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
}

func operatorLoad(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: load requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	// Dictionary keys are scalar objects, not names only. Let Lookup delegate
	// key validation and access checks to Dictionary.Get just like where/store.
	value, found, err := c.DictionaryStack.Lookup(key)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("%w: %v", ErrUndefinedName, key.Value)
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(value))
}


// operatorStore replaces the nearest existing definition, or defines in the
// current dictionary when the key is not present in the dictionary stack.
func operatorStore(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: store requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	key, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	dictionary, found, err := c.DictionaryStack.Find(key)
	if err != nil { return err }
	if !found {
		dictionary, err = c.DictionaryStack.Current()
		if err != nil { return err }
	}
	if err := dictionary.Put(key, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

// operatorWhere reports the nearest dictionary containing a key.
func operatorWhere(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: where requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	dictionary, found, err := c.DictionaryStack.Find(key)
	if err != nil {
		return err
	}
	if found && c.OperandStack.Len()+1 > c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	if !found {
		return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: false})
	}
	if err := c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		return err
	}
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}


// operatorSystemDict pushes the interpreter's system dictionary.
func operatorSystemDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: systemdict requires an available execution context and operand stack")
	}
	if c.SystemDictionary == nil {
		return fmt.Errorf("vm: systemdict is not initialized")
	}
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: c.SystemDictionary})
}

// operatorUserDict pushes the interpreter's user dictionary.
func operatorUserDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: userdict requires an available execution context and operand stack")
	}
	if c.UserDictionary == nil {
		return fmt.Errorf("vm: userdict is not initialized")
	}
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: c.UserDictionary})
}


// operatorExec schedules an operand object for execution. It consumes the
// operand only after the execution stack has accepted the scheduled work.
func operatorExec(c *ExecutionContext) error {
	if c.ExecutionStack == nil { return fmt.Errorf("vm: exec requires an active interpreter") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind == object.StringKind {
		source, err := executableStringBytes(value, "exec")
		if err != nil { return err }
		parsed, err := parser.ParseSource(source)
		if err != nil { return fmt.Errorf("vm: exec string parse: %w", err) }
		program, err := object.Convert(parsed)
		if err != nil { return fmt.Errorf("vm: exec string conversion: %w", err) }
		if len(program.Objects) > c.ExecutionStack.limit-c.ExecutionStack.Len() { return ErrStackOverflow }
		if err := pushExecutionObjects(c.ExecutionStack, program.Objects); err != nil { return err }
		_, _ = c.OperandStack.Pop()
		return nil
	}
	if err := scheduleObject(c.ExecutionStack, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return nil
}

func executableStringBytes(value object.Object, operator string) ([]byte, error) {
	if value.Kind != object.StringKind { return nil, fmt.Errorf("vm: %s requires a string", operator) }
	switch str := value.Value.(type) {
	case *object.String:
		if str == nil { return nil, fmt.Errorf("vm: %s has nil string payload", operator) }
		return str.ExecutableBytes()
	case string:
		return []byte(str), nil
	default:
		return nil, fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
}

func formatCVSObject(value object.Object) (string, error) {
	switch value.Kind {
	case object.NullKind:
		return "null", nil
	case object.IntegerKind:
		n, ok := value.Value.(int64); if !ok { return "", fmt.Errorf("vm: cvs has malformed integer payload %T", value.Value) }
		return strconv.FormatInt(n,10), nil
	case object.RealKind:
		n, ok := value.Value.(float64); if !ok { return "", fmt.Errorf("vm: cvs has malformed real payload %T", value.Value) }
		if math.IsNaN(n) { return "NaN",nil }; if math.IsInf(n,1) { return "Infinity",nil }; if math.IsInf(n,-1) { return "-Infinity",nil }
		return strconv.FormatFloat(n,'g',-1,64),nil
	case object.BooleanKind:
		n, ok := value.Value.(bool); if !ok { return "", fmt.Errorf("vm: cvs has malformed boolean payload %T", value.Value) }
		return strconv.FormatBool(n),nil
	case object.NameKind, object.ImmediateNameKind:
		n, ok := value.Value.(string); if !ok { return "", fmt.Errorf("vm: cvs has malformed name payload %T", value.Value) }
		return n,nil
	case object.LiteralNameKind:
		n, ok := value.Value.(string); if !ok { return "", fmt.Errorf("vm: cvs has malformed literal-name payload %T", value.Value) }
		return "/"+n,nil
	case object.StringKind:
		return stringOperand(value,"cvs")
	default:
		return "", fmt.Errorf("vm: cvs does not support object kind %s",value.Kind)
	}
}

func writeStringBuffer(buffer *object.String, text string, operator string) (*object.String,error) {
	if buffer == nil { return nil,fmt.Errorf("vm: %s has nil string buffer",operator) }
	if buffer.Access()!=object.ReadWrite { return nil,fmt.Errorf("vm: %s requires a writable string buffer",operator) }
	if len(text)>buffer.Len() { return nil,fmt.Errorf("vm: %s buffer too small: need %d bytes, have %d",operator,len(text),buffer.Len()) }
	for n:=0;n<len(text);n++ { if err:=buffer.Put(n,text[n]);err!=nil{return nil,err} }
	return buffer.Slice(0,len(text))
}

func operatorCVS(c *ExecutionContext) error {
	bufferValue,err:=c.OperandStack.Peek(0); if err!=nil{return err}
	objectValue,err:=c.OperandStack.Peek(1); if err!=nil{return err}
	if bufferValue.Kind!=object.StringKind { return fmt.Errorf("vm: cvs requires a string buffer") }
	buffer,ok:=bufferValue.Value.(*object.String); if !ok||buffer==nil { return fmt.Errorf("vm: cvs requires a runtime string buffer") }
	text,err:=formatCVSObject(objectValue); if err!=nil{return err}
	result,err:=writeStringBuffer(buffer,text,"cvs"); if err!=nil{return err}
	_,_=c.OperandStack.Pop(); _,_=c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind:object.StringKind,Value:result})
}

func operatorCVRS(c *ExecutionContext) error {
	bufferValue,err:=c.OperandStack.Peek(0); if err!=nil{return err}
	radixValue,err:=c.OperandStack.Peek(1); if err!=nil{return err}
	numberValue,err:=c.OperandStack.Peek(2); if err!=nil{return err}
	if bufferValue.Kind!=object.StringKind { return fmt.Errorf("vm: cvrs requires a string buffer") }
	buffer,ok:=bufferValue.Value.(*object.String); if !ok||buffer==nil { return fmt.Errorf("vm: cvrs requires a runtime string buffer") }
	radix,err:=integerOperand(radixValue,"cvrs"); if err!=nil{return err}
	if radix<2||radix>36 { return fmt.Errorf("vm: cvrs radix %d outside [2,36]",radix) }
	if numberValue.Kind!=object.IntegerKind { return fmt.Errorf("vm: cvrs currently requires an integer number") }
	number,err:=integerOperand(numberValue,"cvrs"); if err!=nil{return err}
	text:=strconv.FormatInt(number,int(radix))
	result,err:=writeStringBuffer(buffer,text,"cvrs"); if err!=nil{return err}
	_,_=c.OperandStack.Pop(); _,_=c.OperandStack.Pop(); _,_=c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind:object.StringKind,Value:result})
}

// bindChildren returns a bound copy of a composite object's children. Only
// executable names resolving to operator objects are replaced.
func bindChildren(c *ExecutionContext, children []object.Object) ([]object.Object, error) {
	bound := append([]object.Object(nil), children...)
	for n := range bound {
		child := bound[n]
		switch child.Kind {
		case object.NameKind:
			if !child.Executable { continue }
			name, ok := child.Value.(string)
			if !ok { return nil, fmt.Errorf("vm: bind encountered malformed executable name %T", child.Value) }
			key := object.Object{Kind: object.LiteralNameKind, Value: name}
			resolved, found, err := c.DictionaryStack.Lookup(key)
			if err != nil { return nil, err }
			if found && resolved.Kind == object.OperatorKind { bound[n] = resolved }
		case object.ProcedureKind:
			nested, err := bindChildren(c, child.Children)
			if err != nil { return nil, err }
			child.Children = nested
			bound[n] = child
		case object.ArrayKind:
			if child.Executable {
				nested, err := bindChildren(c, child.Children)
				if err != nil { return nil, err }
				child.Children = nested
				bound[n] = child
			}
		}
	}
	return bound, nil
}

// operatorBind binds executable operator names in a procedure, including
// nested procedures, while leaving literal and non-operator names untouched.
func operatorBind(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if procedure.Kind != object.ProcedureKind {
		return fmt.Errorf("vm: bind requires a procedure")
	}
	bound, err := bindChildren(c, procedure.Children)
	if err != nil { return err }
	procedure.Children = bound
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(procedure)
}


// requireProcedure validates a procedure operand without consuming it.
func requireProcedure(value object.Object, operator string) error {
	if value.Kind != object.ProcedureKind { return fmt.Errorf("vm: %s requires a procedure", operator) }
	return nil
}

func activeExecutionStack(c *ExecutionContext, operator string) (*ExecutionStack, error) {
	if c.ExecutionStack == nil { return nil, fmt.Errorf("vm: %s requires an active interpreter", operator) }
	return c.ExecutionStack, nil
}

// operatorIf executes its procedure when the boolean operand is true.
func operatorIf(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	condition, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if err := requireProcedure(procedure, "if"); err != nil { return err }
	if condition.Kind != object.BooleanKind { return fmt.Errorf("vm: if requires a boolean condition") }
	value, ok := condition.Value.(bool)
	if !ok { return fmt.Errorf("vm: if condition has malformed payload %T", condition.Value) }
	stack, err := activeExecutionStack(c, "if")
	if err != nil { return err }
	if value && len(procedure.Children) > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if value { return pushExecutionObjects(stack, procedure.Children) }
	return nil
}

// operatorIfElse executes one of two procedures based on a boolean operand.
func operatorIfElse(c *ExecutionContext) error {
	falseProcedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	trueProcedure, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	condition, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	if err := requireProcedure(falseProcedure, "ifelse"); err != nil { return err }
	if err := requireProcedure(trueProcedure, "ifelse"); err != nil { return err }
	if condition.Kind != object.BooleanKind { return fmt.Errorf("vm: ifelse requires a boolean condition") }
	value, ok := condition.Value.(bool)
	if !ok { return fmt.Errorf("vm: ifelse condition has malformed payload %T", condition.Value) }
	stack, err := activeExecutionStack(c, "ifelse")
	if err != nil { return err }
	selected := falseProcedure
	if value { selected = trueProcedure }
	if len(selected.Children) > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return pushExecutionObjects(stack, selected.Children)
}

// operatorRepeat schedules a procedure a fixed number of times.
func operatorRepeat(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	count, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if err := requireProcedure(procedure, "repeat"); err != nil { return err }
	n, ok := count.Value.(int64)
	if count.Kind != object.IntegerKind || !ok || n < 0 { return fmt.Errorf("vm: repeat requires a non-negative integer count") }
	stack, err := activeExecutionStack(c, "repeat")
	if err != nil { return err }
	if n > 0 && len(procedure.Children)+1 > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if n == 0 { return nil }
	return stack.pushProcedureScope(&executionMarker{kind: markerRepeat, procedure: procedure, remaining: n})
}

// operatorLoop schedules a procedure until exit or the execution budget is exhausted.
func operatorLoop(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if err := requireProcedure(procedure, "loop"); err != nil { return err }
	stack, err := activeExecutionStack(c, "loop")
	if err != nil { return err }
	if len(procedure.Children)+1 > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	return stack.pushProcedureScope(&executionMarker{kind: markerLoop, procedure: procedure})
}

// operatorExit discards pending work through the nearest repeat/loop scope.
func operatorExit(c *ExecutionContext) error {
	stack, err := activeExecutionStack(c, "exit")
	if err != nil { return err }
	if _, removed := stack.removeNearestMarker(markerLoop, markerRepeat); !removed {
		return fmt.Errorf("vm: exit is not inside a loop")
	}
	return nil
}

// operatorStop exits the nearest stopped scope.
func operatorStop(c *ExecutionContext) error {
	stack, err := activeExecutionStack(c, "stop")
	if err != nil { return err }
	// Validate the control scope before checking result capacity. Outside a
	// stopped scope, stop is an invalid control transfer regardless of whether
	// the operand stack could accept its normal boolean result.
	if !stack.hasMarker(markerStopped) { return fmt.Errorf("vm: stop is not inside stopped") }
	if c.OperandStack.Len() >= c.OperandStack.Limit() { return ErrStackOverflow }
	if !stack.removeThroughMarker(markerStopped) { return fmt.Errorf("vm: stop is not inside stopped") }
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}

// operatorStopped executes a procedure and reports whether stop interrupted it.
func operatorStopped(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if err := requireProcedure(procedure, "stopped"); err != nil { return err }
	stack, err := activeExecutionStack(c, "stopped")
	if err != nil { return err }
	if len(procedure.Children)+1 > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	return stack.pushProcedureScope(&executionMarker{kind: markerStopped, procedure: procedure})
}


// runtimeArray returns an array's current contents and its backing representation.
func runtimeArray(value object.Object) (*object.Array, []object.Object, error) {
	if value.Kind != object.ArrayKind { return nil, nil, fmt.Errorf("vm: expected array, got %s", value.Kind) }
	if array, ok := value.Value.(*object.Array); ok {
		if array == nil { return nil, nil, fmt.Errorf("vm: nil array payload") }
		values, err := array.Values()
		return array, values, err
	}
	if value.Children != nil || value.Value == nil {
		return nil, append([]object.Object(nil), value.Children...), nil
	}
	return nil, nil, fmt.Errorf("vm: array has malformed payload %T", value.Value)
}

func integerOperand(value object.Object, operator string) (int64, error) {
	if value.Kind != object.IntegerKind { return 0, fmt.Errorf("vm: %s requires an integer", operator) }
	n, ok := value.Value.(int64)
	if !ok { return 0, fmt.Errorf("vm: %s has malformed integer payload %T", operator, value.Value) }
	return n, nil
}

func arrayLength(value object.Object) (int, error) {
	switch value.Kind {
	case object.DictionaryKind:
		dictionary, ok := value.Value.(*object.Dictionary)
		if !ok || dictionary == nil { return 0, fmt.Errorf("vm: dictionary has malformed payload %T", value.Value) }
		return dictionary.Len(), nil
	case object.ArrayKind:
		if array, ok := value.Value.(*object.Array); ok {
			if array == nil { return 0, fmt.Errorf("vm: nil array payload") }
			return array.Len(), nil
		}
		if value.Children != nil || value.Value == nil { return len(value.Children), nil }
		return 0, fmt.Errorf("vm: array has malformed payload %T", value.Value)
	case object.ProcedureKind:
		return len(value.Children), nil
	case object.StringKind:
		str, ok := value.Value.(*object.String)
		if !ok || str == nil { return 0, fmt.Errorf("vm: string has malformed payload %T", value.Value) }
		return str.Len(), nil
	default:
		return 0, fmt.Errorf("vm: length is not defined for %s", value.Kind)
	}
}

func operatorArray(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := integerOperand(top, "array")
	if err != nil { return err }
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: array length %d is invalid", n) }
	array, err := object.NewArray(int(n))
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
}

func operatorLength(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := arrayLength(value)
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(n)})
}

func operatorMaxLength(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != object.DictionaryKind { return fmt.Errorf("vm: maxlength requires a dictionary") }
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: maxlength has malformed dictionary payload %T", value.Value) }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(dictionary.Capacity())})
}

func operatorKnown(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: known requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if container.Kind != object.DictionaryKind { return fmt.Errorf("vm: known requires a dictionary") }
	dictionary, ok := container.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: known has malformed dictionary payload %T", container.Value) }
	_, found, err := dictionary.Get(key)
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: found})
}

func operatorUndef(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: undef requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if container.Kind != object.DictionaryKind { return fmt.Errorf("vm: undef requires a dictionary") }
	dictionary, ok := container.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: undef has malformed dictionary payload %T", container.Value) }
	if _, _, err := dictionary.Delete(key); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorGet(c *ExecutionContext) error {
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	var result object.Object
	switch container.Kind {
	case object.DictionaryKind:
		dictionary, ok := container.Value.(*object.Dictionary)
		if !ok || dictionary == nil { return fmt.Errorf("vm: get has malformed dictionary payload %T", container.Value) }
		var found bool
		result, found, err = dictionary.Get(key)
		if err != nil { return err }
		if !found { return fmt.Errorf("vm: get key not found: %v", key.Value) }
	case object.ArrayKind, object.StringKind:
		index, indexErr := integerOperand(key, "get")
		if indexErr != nil { return indexErr }
		if index < 0 || uint64(index) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: get index %d out of range", index) }
		if container.Kind == object.ArrayKind {
			array, values, arrayErr := runtimeArray(container)
			if arrayErr != nil { return arrayErr }
			if int(index) >= len(values) { return fmt.Errorf("vm: get index %d out of range [0,%d)", index, len(values)) }
			if array != nil { result, err = array.Get(int(index)); if err != nil { return err } } else { result = values[int(index)] }
		} else {
			str, ok := container.Value.(*object.String)
			if !ok || str == nil { return fmt.Errorf("vm: get has malformed string payload %T", container.Value) }
			ch, stringErr := str.Get(int(index))
			if stringErr != nil { return stringErr }
			result = object.Object{Kind: object.IntegerKind, Value: int64(ch)}
		}
	default:
		return fmt.Errorf("vm: get requires an array, string, or dictionary")
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(result))
}

func operatorPut(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	key, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	switch container.Kind {
	case object.DictionaryKind:
		dictionary, ok := container.Value.(*object.Dictionary)
		if !ok || dictionary == nil { return fmt.Errorf("vm: put has malformed dictionary payload %T", container.Value) }
		if err := dictionary.Put(key, value); err != nil { return err }
	case object.ArrayKind, object.StringKind:
		index, indexErr := integerOperand(key, "put")
		if indexErr != nil { return indexErr }
		if index < 0 || uint64(index) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: put index %d out of range", index) }
		if container.Kind == object.ArrayKind {
			array, values, arrayErr := runtimeArray(container)
			if arrayErr != nil { return arrayErr }
			if int(index) >= len(values) { return fmt.Errorf("vm: put index %d out of range [0,%d)", index, len(values)) }
			if array != nil {
				if err := array.Put(int(index), value); err != nil { return err }
			} else {
				container.Children[int(index)] = value
				c.OperandStack.values[c.OperandStack.Len()-3] = container
			}
		} else {
			str, ok := container.Value.(*object.String)
			if !ok || str == nil { return fmt.Errorf("vm: put has malformed string payload %T", container.Value) }
			ch, err := integerOperand(value, "string put")
			if err != nil { return err }
			if ch < 0 || ch > 255 { return fmt.Errorf("vm: put string byte %d is outside [0,255]", ch) }
			if err := str.Put(int(index), byte(ch)); err != nil { return err }
		}
	default:
		return fmt.Errorf("vm: put requires an array, string, or dictionary")
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorAload(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	array, values, err := runtimeArray(value)
	if err != nil { return err }
	if array != nil {
		values, err = array.Values()
		if err != nil { return err }
	}
	if len(values) > c.OperandStack.Limit()-c.OperandStack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	for _, item := range values { if err := c.OperandStack.Push(normalizeRuntimeObject(item)); err != nil { return err } }
	return c.OperandStack.Push(value)
}

func operatorAstore(c *ExecutionContext) error {
	arrayValue, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	array, values, err := runtimeArray(arrayValue)
	if err != nil { return err }
	n := len(values)
	if c.OperandStack.Len() < n+1 { return ErrStackUnderflow }
	items := make([]object.Object, n)
	for i := 0; i < n; i++ {
		items[n-1-i], _ = c.OperandStack.Peek(i+1)
	}
	if array != nil {
		if array.Access() != object.ReadWrite { return fmt.Errorf("vm: astore destination array is not writable") }
		for i, item := range items { if err := array.Put(i, item); err != nil { return err } }
	} else {
		copy(arrayValue.Children, items)
		c.OperandStack.values[c.OperandStack.Len()-1] = arrayValue
	}
	for i := 0; i < n+1; i++ { _, _ = c.OperandStack.Pop() }
	return c.OperandStack.Push(arrayValue)
}

func operatorCopy(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if top.Kind == object.IntegerKind {
		n, err := integerOperand(top, "copy")
		if err != nil { return err }
		if n < 0 || uint64(n) > uint64(c.OperandStack.Len()-1) { return fmt.Errorf("vm: copy count %d exceeds available operands", n) }
		if n > 0 && n-1 > int64(c.OperandStack.Limit()-c.OperandStack.Len()) { return ErrStackOverflow }
		start := c.OperandStack.Len()-1-int(n)
		items := append([]object.Object(nil), c.OperandStack.values[start:start+int(n)]...)
		_, _ = c.OperandStack.Pop()
		for _, item := range items { if err := c.OperandStack.Push(normalizeRuntimeObject(item)); err != nil { return err } }
		return nil
	}
	sourceValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if top.Kind == object.DictionaryKind || sourceValue.Kind == object.DictionaryKind {
		if top.Kind != object.DictionaryKind || sourceValue.Kind != object.DictionaryKind {
			return fmt.Errorf("vm: dictionary copy requires dictionary source and destination")
		}
		destinationDictionary, ok := top.Value.(*object.Dictionary)
		if !ok || destinationDictionary == nil { return fmt.Errorf("vm: copy has malformed destination dictionary payload %T", top.Value) }
		sourceDictionary, ok := sourceValue.Value.(*object.Dictionary)
		if !ok || sourceDictionary == nil { return fmt.Errorf("vm: copy has malformed source dictionary payload %T", sourceValue.Value) }
		if err := destinationDictionary.CopyFrom(sourceDictionary); err != nil { return err }
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		return c.OperandStack.Push(top)
	}
	if top.Kind == object.StringKind || sourceValue.Kind == object.StringKind {
		if top.Kind != object.StringKind || sourceValue.Kind != object.StringKind {
			return fmt.Errorf("vm: string copy requires string source and destination")
		}
		destinationString, err := runtimeString(top, "copy destination")
		if err != nil { return err }
		sourceString, err := runtimeString(sourceValue, "copy source")
		if err != nil { return err }
		sourceBytes, err := sourceString.Bytes()
		if err != nil { return err }
		if len(sourceBytes) > destinationString.Len() {
			return fmt.Errorf("vm: copy source string length %d exceeds destination length %d", len(sourceBytes), destinationString.Len())
		}
		if destinationString.Access() != object.ReadWrite {
			return fmt.Errorf("vm: copy destination string is not writable")
		}
		// Bytes returns a detached snapshot, making overlapping string views safe.
		for i, value := range sourceBytes {
			if err := destinationString.Put(i, value); err != nil { return err }
		}
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		return c.OperandStack.Push(top)
	}
	destination, destinationContents, err := runtimeArray(top)
	if err != nil { return fmt.Errorf("vm: copy destination must be an array, dictionary, or integer count: %w", err) }
	_, source, err := runtimeArray(sourceValue)
	if err != nil { return err }
	if len(source) > len(destinationContents) { return fmt.Errorf("vm: copy source length %d exceeds destination length %d", len(source), len(destinationContents)) }
	if destination != nil {
		if destination.Access() != object.ReadWrite { return fmt.Errorf("vm: copy destination array is not writable") }
		for i, item := range source { if err := destination.Put(i, item); err != nil { return err } }
	} else {
		copy(top.Children, source)
		c.OperandStack.values[c.OperandStack.Len()-1] = top
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(top)
}

func operatorIndex(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := integerOperand(top, "index")
	if err != nil { return err }
	if n < 0 || n >= int64(c.OperandStack.Len()-1) { return fmt.Errorf("vm: index %d exceeds available operands", n) }
	value, _ := c.OperandStack.Peek(int(n)+1)
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(value))
}

func operatorRoll(c *ExecutionContext) error {
	jValue, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	nValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	j, err := integerOperand(jValue, "roll")
	if err != nil { return err }
	n, err := integerOperand(nValue, "roll")
	if err != nil { return err }
	if n < 0 || n > int64(c.OperandStack.Len()-2) { return fmt.Errorf("vm: roll count %d exceeds available operands", n) }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if n <= 1 { return nil }
	shift := j % n
	if shift < 0 { shift += n }
	start := c.OperandStack.Len()-int(n)
	values := append([]object.Object(nil), c.OperandStack.values[start:]...)
	for i := int64(0); i < n; i++ {
		c.OperandStack.values[start+int((i+shift)%n)] = values[int(i)]
	}
	return nil
}

func operatorMark(c *ExecutionContext) error {
	return c.OperandStack.Push(object.Object{Kind: object.MarkKind})
}

func nearestMarkIndex(s *OperandStack) int {
	if s == nil { return -1 }
	for i := len(s.values)-1; i >= 0; i-- { if s.values[i].Kind == object.MarkKind { return i } }
	return -1
}

func operatorClearToMark(c *ExecutionContext) error {
	index := nearestMarkIndex(c.OperandStack)
	if index < 0 { return fmt.Errorf("vm: cleartomark has no matching mark") }
	for i := index; i < len(c.OperandStack.values); i++ { c.OperandStack.values[i] = object.Object{} }
	c.OperandStack.values = c.OperandStack.values[:index]
	return nil
}

func operatorCountToMark(c *ExecutionContext) error {
	index := nearestMarkIndex(c.OperandStack)
	if index < 0 { return fmt.Errorf("vm: counttomark has no matching mark") }
	if c.OperandStack.Len() >= c.OperandStack.Limit() { return ErrStackOverflow }
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(c.OperandStack.Len()-index-1)})
}


// runtimeString extracts a reference-backed PostScript string.
func runtimeString(value object.Object, operator string) (*object.String, error) {
	if value.Kind != object.StringKind {
		return nil, fmt.Errorf("vm: %s requires a string", operator)
	}
	str, ok := value.Value.(*object.String)
	if !ok || str == nil {
		return nil, fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
	return str, nil
}

func checkedInterval(startValue, countValue object.Object, length int, operator string) (int, int, error) {
	start, err := integerOperand(startValue, operator)
	if err != nil { return 0, 0, err }
	count, err := integerOperand(countValue, operator)
	if err != nil { return 0, 0, err }
	if start < 0 || count < 0 || uint64(start) > uint64(length) || uint64(count) > uint64(length)-uint64(start) {
		return 0, 0, fmt.Errorf("vm: %s interval [%d,%d) out of range for length %d", operator, start, start+count, length)
	}
	return int(start), int(count), nil
}

func operatorString(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := integerOperand(top, "string")
	if err != nil { return err }
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: string length %d is invalid", n) }
	str := object.NewString(make([]byte, int(n)))
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.StringKind, Value: str})
}

func operatorGetInterval(c *ExecutionContext) error {
	countValue, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	startValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	var result object.Object
	switch container.Kind {
	case object.ArrayKind:
		array, values, err := runtimeArray(container)
		if err != nil { return err }
		start, count, err := checkedInterval(startValue, countValue, len(values), "getinterval")
		if err != nil { return err }
		if array != nil {
			view, err := array.Slice(start, start+count)
			if err != nil { return err }
			result = object.Object{Kind: object.ArrayKind, Value: view}
		} else {
			result = object.Object{Kind: object.ArrayKind, Children: container.Children[start:start+count]}
		}
	case object.StringKind:
		str, err := runtimeString(container, "getinterval")
		if err != nil { return err }
		start, count, err := checkedInterval(startValue, countValue, str.Len(), "getinterval")
		if err != nil { return err }
		view, err := str.Slice(start, start+count)
		if err != nil { return err }
		result = object.Object{Kind: object.StringKind, Value: view}
	default:
		return fmt.Errorf("vm: getinterval requires an array or string")
	}
	for i:=0;i<3;i++ { _, _ = c.OperandStack.Pop() }
	return c.OperandStack.Push(normalizeRuntimeObject(result))
}

func operatorPutInterval(c *ExecutionContext) error {
	source, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	startValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	destination, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	start, err := integerOperand(startValue, "putinterval")
	if err != nil { return err }

	switch destination.Kind {
	case object.ArrayKind:
		// Check write permission before reading the destination or validating
		// its interval, so access errors take precedence consistently.
		if dst, ok := destination.Value.(*object.Array); ok && dst != nil && dst.Access() != object.ReadWrite {
			return fmt.Errorf("vm: putinterval destination array is not writable")
		}
		dst, dstValues, err := runtimeArray(destination)
		if err != nil { return err }
		_, srcValues, err := runtimeArray(source)
		if err != nil { return fmt.Errorf("vm: putinterval array source: %w", err) }
		if start < 0 || uint64(start) > uint64(len(dstValues)) || uint64(len(srcValues)) > uint64(len(dstValues))-uint64(start) {
			return fmt.Errorf("vm: putinterval destination range [%d,%d) out of range for length %d", start, start+int64(len(srcValues)), len(dstValues))
		}
		if dst != nil {
			if err := dst.PutRange(int(start), srcValues); err != nil { return err }
		} else {
			copy(destination.Children[int(start):int(start)+len(srcValues)], srcValues)
			c.OperandStack.values[c.OperandStack.Len()-3] = destination
		}
	case object.StringKind:
		dst, err := runtimeString(destination, "putinterval")
		if err != nil { return err }
		if dst.Access() != object.ReadWrite {
			return fmt.Errorf("vm: putinterval destination string is not writable")
		}
		src, err := runtimeString(source, "putinterval")
		if err != nil { return fmt.Errorf("vm: putinterval string source: %w", err) }
		sourceBytes, err := src.Bytes()
		if err != nil { return err }
		if start < 0 || uint64(start) > uint64(dst.Len()) || uint64(len(sourceBytes)) > uint64(dst.Len())-uint64(start) {
			return fmt.Errorf("vm: putinterval destination range [%d,%d) out of range for length %d", start, start+int64(len(sourceBytes)), dst.Len())
		}
		if err := dst.PutRange(int(start), sourceBytes); err != nil { return err }
	default:
		return fmt.Errorf("vm: putinterval destination must be an array or string")
	}
	for i := 0; i < 3; i++ { _, _ = c.OperandStack.Pop() }
	return nil
}

func stringSearch(c *ExecutionContext, anchored bool) error {
	seekValue,err:=c.OperandStack.Peek(0)
	if err!=nil{return err}
	sourceValue,err:=c.OperandStack.Peek(1)
	if err!=nil{return err}
	source,err:=runtimeString(sourceValue,"search")
	if err!=nil{return err}
	seek,err:=runtimeString(seekValue,"search")
	if err!=nil{return err}
	sourceBytes,err:=source.Bytes()
	if err!=nil{return err}
	seekBytes,err:=seek.Bytes()
	if err!=nil{return err}
	index:=-1
	if anchored {
		if len(seekBytes)<=len(sourceBytes) && bytes.Equal(sourceBytes[:len(seekBytes)],seekBytes) { index=0 }
	} else {
		index=bytes.Index(sourceBytes,seekBytes)
	}
	if index<0 {
		_,_=c.OperandStack.Pop()
		_,_=c.OperandStack.Pop()
		_ = c.OperandStack.Push(sourceValue)
		return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:false})
	}
	if c.OperandStack.Len()+2 > c.OperandStack.Limit() { return ErrStackOverflow }
	pre,err:=source.Slice(0,index)
	if err!=nil{return err}
	match,err:=source.Slice(index,index+len(seekBytes))
	if err!=nil{return err}
	post,err:=source.Slice(index+len(seekBytes),len(sourceBytes))
	if err!=nil{return err}
	_,_=c.OperandStack.Pop()
	_,_=c.OperandStack.Pop()
	for _,part:=range []*object.String{post,match,pre} {
		if err:=c.OperandStack.Push(object.Object{Kind:object.StringKind,Value:part});err!=nil{return err}
	}
	return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:true})
}

func operatorSearch(c *ExecutionContext) error { return stringSearch(c,false) }
func operatorAnchorSearch(c *ExecutionContext) error { return stringSearch(c,true) }

func sameChildren(left,right []object.Object) bool {
	if len(left)!=len(right) { return false }
	if len(left)==0 { return false }
	return &left[0]==&right[0]
}

func equalIntegerAndReal(integer int64, real float64) bool {
	if math.IsNaN(real) || math.IsInf(real, 0) || math.Trunc(real) != real {
		return false
	}
	integerValue, accuracy := new(big.Float).SetFloat64(real).Int(nil)
	return accuracy == big.Exact && integerValue.IsInt64() && integerValue.Int64() == integer
}

func equalObjects(left,right object.Object) bool {
	if left.Kind!=right.Kind {
		if left.Kind==object.IntegerKind && right.Kind==object.RealKind {
			l,lok:=left.Value.(int64);r,rok:=right.Value.(float64);return lok&&rok&&equalIntegerAndReal(l,r)
		}
		if left.Kind==object.RealKind && right.Kind==object.IntegerKind {
			l,lok:=left.Value.(float64);r,rok:=right.Value.(int64);return lok&&rok&&equalIntegerAndReal(r,l)
		}
		return false
	}
	switch left.Kind {
	case object.NullKind: return true
	case object.IntegerKind:
		l,lok:=left.Value.(int64);r,rok:=right.Value.(int64);return lok&&rok&&l==r
	case object.RealKind:
		l,lok:=left.Value.(float64);r,rok:=right.Value.(float64);return lok&&rok&&l==r
	case object.BooleanKind:
		l,lok:=left.Value.(bool);r,rok:=right.Value.(bool);return lok&&rok&&l==r
	case object.StringKind:
		leftString,leftOK:=left.Value.(*object.String)
		rightString,rightOK:=right.Value.(*object.String)
		return leftOK && rightOK && leftString!=nil && leftString==rightString
	case object.ArrayKind:
		l,lok:=left.Value.(*object.Array);r,rok:=right.Value.(*object.Array)
		if lok||rok { return lok&&rok&&l!=nil&&l==r }
		return sameChildren(left.Children,right.Children)
	case object.DictionaryKind:
		l,lok:=left.Value.(*object.Dictionary);r,rok:=right.Value.(*object.Dictionary)
		return lok&&rok&&l!=nil&&l==r
	case object.ProcedureKind:
		if left.Identity != nil || right.Identity != nil {
			return left.Identity != nil && left.Identity == right.Identity
		}
		return sameChildren(left.Children,right.Children)
	default:
		return reflect.DeepEqual(left.Value,right.Value)
	}
}

func operatorEqual(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: eq requires an available execution context and operand stack") }
	right,err:=c.OperandStack.Peek(0);if err!=nil{return err}
	left,err:=c.OperandStack.Peek(1);if err!=nil{return err}
	result:=equalObjects(left,right)
	_,_=c.OperandStack.Pop();_,_=c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:result})
}
func operatorNotEqual(c *ExecutionContext) error {
	if err:=operatorEqual(c);err!=nil{return err}
	value,err:=c.OperandStack.Pop();if err!=nil{return err}
	equal,_:=value.Value.(bool)
	return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:!equal})
}


// normalizeRuntimeObject materializes literal composite objects as shared
// runtime references before they are exposed on the operand stack.
func normalizeRuntimeObject(value object.Object) object.Object {
	if value.Kind == object.StringKind {
		if text, ok := value.Value.(string); ok {
			value.Value = object.StringFromText(text)
		}
	}
	if value.Kind == object.ArrayKind && value.Value == nil {
		value.Value = object.ArrayFrom(value.Children)
		value.Children = nil
	}
	return value
}

func postScriptTypeName(value object.Object) (string, error) {
	switch value.Kind {
	case object.NullKind: return "nulltype", nil
	case object.IntegerKind: return "integertype", nil
	case object.RealKind: return "realtype", nil
	case object.BooleanKind: return "booleantype", nil
	case object.StringKind: return "stringtype", nil
	case object.NameKind, object.LiteralNameKind, object.ImmediateNameKind, object.EncodedNameKind: return "nametype", nil
	case object.MarkKind: return "marktype", nil
	case object.ArrayKind, object.ProcedureKind: return "arraytype", nil
	case object.DictionaryKind: return "dicttype", nil
	case object.OperatorKind: return "operatortype", nil
	default: return "", fmt.Errorf("vm: type is undefined for object kind %s", value.Kind)
	}
}

func operatorType(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: type requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	name, err := postScriptTypeName(value)
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: name})
}

func restrictObjectAccess(value *object.Object, access object.Access, operator string) error {
	switch value.Kind {
	case object.ArrayKind:
		array, ok := value.Value.(*object.Array)
		if !ok || array == nil { return fmt.Errorf("vm: %s requires a runtime array reference", operator) }
		return array.SetAccess(access)
	case object.StringKind:
		str, ok := value.Value.(*object.String)
		if !ok || str == nil { return fmt.Errorf("vm: %s requires a runtime string reference", operator) }
		return str.SetAccess(access)
	case object.DictionaryKind:
		dict, ok := value.Value.(*object.Dictionary)
		if !ok || dict == nil { return fmt.Errorf("vm: %s requires a runtime dictionary reference", operator) }
		return dict.SetAccess(access)
	default:
		return fmt.Errorf("vm: %s requires an array, string, or dictionary", operator)
	}
}

func operatorAccess(c *ExecutionContext, access object.Access, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	value = normalizeRuntimeObject(value)
	if err := restrictObjectAccess(&value, access, operator); err != nil { return err }
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}
func operatorReadOnly(c *ExecutionContext) error { return operatorAccess(c, object.ReadOnly, "readonly") }
func operatorExecuteOnly(c *ExecutionContext) error { return operatorAccess(c, object.ExecuteOnly, "executeonly") }
func operatorNoAccess(c *ExecutionContext) error { return operatorAccess(c, object.NoAccess, "noaccess") }

func convertExecutable(value object.Object, executable bool) object.Object {
	switch value.Kind {
	case object.NameKind, object.LiteralNameKind:
		if executable { value.Kind = object.NameKind } else { value.Kind = object.LiteralNameKind }
	case object.ProcedureKind:
		if !executable {
			value.Kind = object.ArrayKind
			value.Value = object.ArrayFrom(value.Children)
			value.Children = nil
		}
	}
	value.Executable = executable
	return value
}
func operatorCvx(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: cvx requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	value = normalizeRuntimeObject(value)
	value = convertExecutable(value, true)
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}
func operatorCvlit(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: cvlit requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	value = normalizeRuntimeObject(value)
	value = convertExecutable(value, false)
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}

func stringOperand(value object.Object, operator string) (string, error) {
	if value.Kind != object.StringKind { return "", fmt.Errorf("vm: %s requires a string", operator) }
	switch str := value.Value.(type) {
	case string:
		return str, nil
	case *object.String:
		if str == nil { return "", fmt.Errorf("vm: %s has nil string payload", operator) }
		return str.Text()
	default:
		return "", fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
}

func parseNumericText(value object.Object, operator string) (float64, error) {
	text, err := stringOperand(value, operator)
	if err != nil { return 0, err }
	parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("vm: %s cannot convert string %q to a finite number", operator, text)
	}
	return parsed, nil
}

// parseDecimalInteger truncates a decimal string toward zero without first
// rounding it through float64, preserving values near the int64 boundaries.
func parseDecimalInteger(text string) (int64, error) {
	text = strings.TrimSpace(text)
	if !regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\\.[0-9]*)?|\\.[0-9]+)(?:[eE][+-]?[0-9]+)?package vm

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

// OperatorFunc executes one built-in or user-registered operator.
type OperatorFunc func(*ExecutionContext) error

// OperatorRegistry maps executable operator names to implementations.
type OperatorRegistry struct {
	operators map[string]OperatorFunc
}

func NewOperatorRegistry() *OperatorRegistry {
	return &OperatorRegistry{operators: make(map[string]OperatorFunc)}
}

func (r *OperatorRegistry) Register(name string, operator OperatorFunc) error {
	if r == nil { return fmt.Errorf("vm: nil operator registry") }
	if name == "" { return fmt.Errorf("vm: empty operator name") }
	if operator == nil { return fmt.Errorf("vm: nil operator implementation for %q", name) }
	if r.operators == nil {
		r.operators = make(map[string]OperatorFunc)
	}
	if _, exists := r.operators[name]; exists { return fmt.Errorf("vm: operator %q already registered", name) }
	r.operators[name] = operator
	return nil
}

func (r *OperatorRegistry) Has(name string) bool {
	if r == nil { return false }
	_, ok := r.operators[name]
	return ok
}

// Names returns registered operator names in deterministic lexical order.
func (r *OperatorRegistry) Names() []string {
	if r == nil { return nil }
	names := make([]string, 0, len(r.operators))
	for name := range r.operators { names = append(names, name) }
	sort.Strings(names)
	return names
}

func (r *OperatorRegistry) Execute(name string, context *ExecutionContext) error {
	if r == nil { return fmt.Errorf("vm: nil operator registry") }
	if context == nil { return fmt.Errorf("vm: nil execution context") }
	operator, ok := r.operators[name]
	if !ok { return fmt.Errorf("vm: unknown operator %q", name) }
	if err := context.Tick(); err != nil { return err }
	return operator(context)
}

// NewStandardOperatorRegistryWithError creates the core operator set and reports invalid built-in registrations.
func NewStandardOperatorRegistryWithError() (*OperatorRegistry, error) {
	registry := NewOperatorRegistry()
	if err := registry.Register("dup", operatorDup); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exch", operatorExch); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("pop", operatorPop); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("clear", operatorClear); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("count", operatorCount); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("countdictstack", operatorCountDictStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("dictstack", operatorDictStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cleardictstack", operatorClearDictStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("countexecstack", operatorCountExecStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("execstack", operatorExecStack); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("add", operatorAdd); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("sub", operatorSub); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("mul", operatorMul); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("div", operatorDiv); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("idiv", operatorIDiv); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("mod", operatorMod); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("dict", operatorDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("def", operatorDef); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("begin", operatorBegin); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("end", operatorEnd); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("currentdict", operatorCurrentDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("load", operatorLoad); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("store", operatorStore); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("where", operatorWhere); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("systemdict", operatorSystemDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("userdict", operatorUserDict); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exec", operatorExec); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvs", operatorCVS); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvrs", operatorCVRS); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("bind", operatorBind); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("if", operatorIf); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ifelse", operatorIfElse); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("repeat", operatorRepeat); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("loop", operatorLoop); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exit", operatorExit); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("stop", operatorStop); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("stopped", operatorStopped); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("array", operatorArray); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("length", operatorLength); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("maxlength", operatorMaxLength); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("known", operatorKnown); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("undef", operatorUndef); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("get", operatorGet); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("put", operatorPut); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("aload", operatorAload); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("astore", operatorAstore); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("copy", operatorCopy); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("index", operatorIndex); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("roll", operatorRoll); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("mark", operatorMark); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cleartomark", operatorClearToMark); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("counttomark", operatorCountToMark); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("string", operatorString); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("getinterval", operatorGetInterval); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("putinterval", operatorPutInterval); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("search", operatorSearch); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("anchorsearch", operatorAnchorSearch); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("eq", operatorEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ne", operatorNotEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("lt", operatorLessThan); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("le", operatorLessEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("gt", operatorGreaterThan); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ge", operatorGreaterEqual); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("and", operatorAnd); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("or", operatorOr); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("xor", operatorXor); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("not", operatorNot); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("bitshift", operatorBitshift); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("neg", operatorNeg); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("abs", operatorAbs); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ceiling", operatorCeiling); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("floor", operatorFloor); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("round", operatorRound); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("truncate", operatorTruncate); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("sqrt", operatorSqrt); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("ln", operatorLn); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("log", operatorLog); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("sin", operatorSin); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cos", operatorCos); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("type", operatorType); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("readonly", operatorReadOnly); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("executeonly", operatorExecuteOnly); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("noaccess", operatorNoAccess); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvx", operatorCvx); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvlit", operatorCvlit); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvi", operatorCvi); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvr", operatorCvr); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("cvn", operatorCvn); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	return registry, nil
}


// NewStandardOperatorRegistry creates the core operator set. The checked
// constructor is used internally so invalid built-in definitions cannot be
// silently ignored. A failure indicates a programming error in this fixed set.
func NewStandardOperatorRegistry() *OperatorRegistry {
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		panic(err)
	}
	return registry
}

func operatorDup(context *ExecutionContext) error {
	value, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	return context.OperandStack.Push(value)
}

func operatorExch(context *ExecutionContext) error {
	top, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	below, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	if err := context.OperandStack.Push(top); err != nil { return err }
	return context.OperandStack.Push(below)
}

func operatorPop(context *ExecutionContext) error {
	_, err := context.OperandStack.Pop()
	return err
}

func operatorClear(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: clear requires an available execution context and operand stack")
	}
	context.OperandStack.Clear()
	return nil
}

// operatorCount pushes the operand-stack depth before the result is added.
func operatorCount(context *ExecutionContext) error {
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(context.OperandStack.Len())})
}

// operatorCountDictStack pushes the current dictionary-stack depth.
func operatorCountDictStack(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil || context.DictionaryStack == nil {
		return fmt.Errorf("vm: countdictstack requires an available execution and dictionary stack")
	}
	if err := context.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(context.DictionaryStack.Len())})
}

// operatorDictStack copies the dictionary stack into an array in bottom-to-top
// order and returns a shared view of the populated prefix.
func operatorDictStack(context *ExecutionContext) error {
	if context == nil || context.DictionaryStack == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: dictstack requires available execution, operand, and dictionary stacks")
	}
	if err := context.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	operand, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if operand.Kind != object.ArrayKind {
		return fmt.Errorf("vm: dictstack requires an array")
	}
	array, ok := operand.Value.(*object.Array)
	if !ok || array == nil {
		return fmt.Errorf("vm: dictstack received malformed array payload %T", operand.Value)
	}
	if array.Access() != object.ReadWrite {
		return fmt.Errorf("vm: dictstack requires a writable array")
	}
	depth := context.DictionaryStack.Len()
	if array.Len() < depth {
		return fmt.Errorf("vm: dictstack array length %d is smaller than dictionary depth %d", array.Len(), depth)
	}

	// Validate and snapshot the complete source before mutating the destination.
	pending := make([]object.Object, depth)
	for index, dictionary := range context.DictionaryStack.values {
		if dictionary == nil {
			return fmt.Errorf("vm: dictstack contains nil dictionary at index %d", index)
		}
		pending[index] = object.Object{Kind: object.DictionaryKind, Value: dictionary}
	}
	for index, value := range pending {
		if err := array.Put(index, value); err != nil {
			return err
		}
	}
	subarray, err := array.Slice(0, depth)
	if err != nil {
		return err
	}
	if _, err := context.OperandStack.Pop(); err != nil {
		return err
	}
	return context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: subarray})
}

// operatorCountExecStack pushes the number of objects pending on the execution stack.
// visibleExecutionStackSnapshot returns language-visible execution objects
// in bottom-to-top order. Private interpreter control markers are excluded;
// both countexecstack and execstack use this single definition of depth.
func visibleExecutionStackSnapshot(stack *ExecutionStack) []object.Object {
	if stack == nil {
		return nil
	}
	visible := make([]object.Object, 0, stack.Len())
	for _, value := range stack.values {
		if value.Kind == object.InvalidKind {
			if _, internal := value.Value.(*executionMarker); internal {
				continue
			}
		}
		visible = append(visible, value)
	}
	return visible
}

func operatorCountExecStack(context *ExecutionContext) error {
	if context.ExecutionStack == nil {
		return fmt.Errorf("vm: execution stack is unavailable")
	}
	depth := len(visibleExecutionStackSnapshot(context.ExecutionStack))
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(depth)})
}

// operatorExecStack copies pending execution objects into the supplied array.
// Element zero receives the bottommost visible object and element n-1 the top.
func operatorExecStack(context *ExecutionContext) error {
	if context.ExecutionStack == nil {
		return fmt.Errorf("vm: execstack requires an active interpreter")
	}
	operand, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if operand.Kind != object.ArrayKind {
		return fmt.Errorf("vm: execstack requires an array")
	}
	array, ok := operand.Value.(*object.Array)
	if !ok || array == nil {
		return fmt.Errorf("vm: execstack received malformed array payload %T", operand.Value)
	}
	if array.Access() != object.ReadWrite {
		return fmt.Errorf("vm: execstack requires a writable array")
	}

	pending := visibleExecutionStackSnapshot(context.ExecutionStack)
	if array.Len() < len(pending) {
		return fmt.Errorf("vm: execstack array length %d is smaller than execution depth %d", array.Len(), len(pending))
	}
	// Write only after validating the complete destination range.
	for index, value := range pending {
		if err := array.Put(index, value); err != nil {
			return err
		}
	}
	subarray, err := array.Slice(0, len(pending))
	if err != nil {
		return err
	}
	if _, err := context.OperandStack.Pop(); err != nil {
		return err
	}
	return context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: subarray})
}

func numeric(value object.Object) (float64, bool) {
	switch value.Kind {
	case object.IntegerKind:
		v, ok := value.Value.(int64)
		return float64(v), ok
	case object.RealKind:
		v, ok := value.Value.(float64)
		return v, ok
	default:
		return 0, false
	}
}

func binaryNumeric(context *ExecutionContext, operation string, integerResult bool) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operation)
	}
	right, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	left, err := context.OperandStack.Peek(1)
	if err != nil { return err }

	if integerResult && left.Kind == object.IntegerKind && right.Kind == object.IntegerKind {
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		if !lok || !rok { return fmt.Errorf("vm: malformed integer operand") }
		a, b, result := big.NewInt(l), big.NewInt(r), new(big.Int)
		switch operation {
		case "add": result.Add(a, b)
		case "sub": result.Sub(a, b)
		case "mul": result.Mul(a, b)
		default: return fmt.Errorf("vm: unsupported integer operation %q", operation)
		}
		_, _ = context.OperandStack.Pop()
		_, _ = context.OperandStack.Pop()
		if result.IsInt64() {
			return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: result.Int64()})
		}
		real, _ := new(big.Float).SetInt(result).Float64()
		return context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: real})
	}

	l, lok := numeric(left)
	r, rok := numeric(right)
	if !lok || !rok { return fmt.Errorf("vm: numeric operator requires integer or real operands") }
	var result float64
	switch operation {
	case "add": result = l + r
	case "sub": result = l - r
	case "mul": result = l * r
	case "div":
		if r == 0 { return fmt.Errorf("vm: division by zero") }
		result = l / r
	default: return fmt.Errorf("vm: unsupported numeric operation %q", operation)
	}
	if math.IsInf(result, 0) || math.IsNaN(result) { return fmt.Errorf("vm: numeric result is not finite") }
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}

func operatorAdd(c *ExecutionContext) error { return binaryNumeric(c, "add", true) }
func operatorSub(c *ExecutionContext) error { return binaryNumeric(c, "sub", true) }
func operatorMul(c *ExecutionContext) error { return binaryNumeric(c, "mul", true) }
func operatorDiv(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: div requires an available execution context and operand stack")
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	r, ok := numeric(right)
	if !ok { return fmt.Errorf("vm: div requires integer or real operands") }
	if r == 0 { return fmt.Errorf("vm: division by zero") }
	return binaryNumeric(c, "div", false)
}


// operatorDict creates a dictionary with the requested maximum entry count.
func operatorDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: dict requires an available execution context and operand stack")
	}
	size, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, ok := size.Value.(int64)
	if size.Kind != object.IntegerKind || !ok || n < 0 || n > int64(^uint(0)>>1) {
		return fmt.Errorf("vm: dict requires a non-negative integer capacity")
	}
	dictionary, err := object.NewDictionary(int(n))
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
}

// operatorDef defines a literal name in the current dictionary.
func operatorDef(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: def requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	name, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if name.Kind != object.LiteralNameKind {
		return fmt.Errorf("vm: def requires a literal name key")
	}
	if _, ok := name.Value.(string); !ok { return fmt.Errorf("vm: def name has malformed payload %T", name.Value) }
	dictionary, err := c.DictionaryStack.Current()
	if err != nil { return err }
	if err := dictionary.Put(name, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

// operatorBegin pushes a dictionary object onto the dictionary stack.
func operatorBegin(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: begin requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != object.DictionaryKind { return fmt.Errorf("vm: begin requires a dictionary") }
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: begin received malformed dictionary object") }
	if access := dictionary.Access(); access == object.ExecuteOnly || access == object.NoAccess {
		return fmt.Errorf("vm: begin requires a readable dictionary")
	}
	if err := c.DictionaryStack.Push(dictionary); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorEnd(c *ExecutionContext) error {
	if c == nil || c.DictionaryStack == nil || c.DictionaryStack.Len() == 0 {
		return ErrEmptyDictStack
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	permanentDepth, err := c.permanentDictionaryDepth()
	if err != nil {
		return err
	}
	if c.DictionaryStack.Len() <= permanentDepth {
		return ErrDictStackUnderflow
	}
	_, err = c.DictionaryStack.Pop()
	return err
}

// operatorClearDictStack removes all temporary dictionaries while preserving
// the permanent dictionaries installed by InitializeDictionaries.
func operatorClearDictStack(c *ExecutionContext) error {
	if c == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: cleardictstack requires an available dictionary stack")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	permanentDepth, err := c.permanentDictionaryDepth()
	if err != nil {
		return err
	}
	for c.DictionaryStack.Len() > permanentDepth {
		if _, err := c.DictionaryStack.Pop(); err != nil {
			return err
		}
	}
	return nil
}

func operatorCurrentDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: currentdict requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	dictionary, err := c.DictionaryStack.Current()
	if err != nil { return err }
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
}

func operatorLoad(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: load requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	// Dictionary keys are scalar objects, not names only. Let Lookup delegate
	// key validation and access checks to Dictionary.Get just like where/store.
	value, found, err := c.DictionaryStack.Lookup(key)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("%w: %v", ErrUndefinedName, key.Value)
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(value))
}


// operatorStore replaces the nearest existing definition, or defines in the
// current dictionary when the key is not present in the dictionary stack.
func operatorStore(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: store requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	key, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	dictionary, found, err := c.DictionaryStack.Find(key)
	if err != nil { return err }
	if !found {
		dictionary, err = c.DictionaryStack.Current()
		if err != nil { return err }
	}
	if err := dictionary.Put(key, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

// operatorWhere reports the nearest dictionary containing a key.
func operatorWhere(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: where requires available execution, operand, and dictionary stacks")
	}
	if err := c.DictionaryStack.validateEntries(); err != nil {
		return err
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	dictionary, found, err := c.DictionaryStack.Find(key)
	if err != nil {
		return err
	}
	if found && c.OperandStack.Len()+1 > c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	if !found {
		return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: false})
	}
	if err := c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		return err
	}
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}


// operatorSystemDict pushes the interpreter's system dictionary.
func operatorSystemDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: systemdict requires an available execution context and operand stack")
	}
	if c.SystemDictionary == nil {
		return fmt.Errorf("vm: systemdict is not initialized")
	}
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: c.SystemDictionary})
}

// operatorUserDict pushes the interpreter's user dictionary.
func operatorUserDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: userdict requires an available execution context and operand stack")
	}
	if c.UserDictionary == nil {
		return fmt.Errorf("vm: userdict is not initialized")
	}
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: c.UserDictionary})
}


// operatorExec schedules an operand object for execution. It consumes the
// operand only after the execution stack has accepted the scheduled work.
func operatorExec(c *ExecutionContext) error {
	if c.ExecutionStack == nil { return fmt.Errorf("vm: exec requires an active interpreter") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind == object.StringKind {
		source, err := executableStringBytes(value, "exec")
		if err != nil { return err }
		parsed, err := parser.ParseSource(source)
		if err != nil { return fmt.Errorf("vm: exec string parse: %w", err) }
		program, err := object.Convert(parsed)
		if err != nil { return fmt.Errorf("vm: exec string conversion: %w", err) }
		if len(program.Objects) > c.ExecutionStack.limit-c.ExecutionStack.Len() { return ErrStackOverflow }
		if err := pushExecutionObjects(c.ExecutionStack, program.Objects); err != nil { return err }
		_, _ = c.OperandStack.Pop()
		return nil
	}
	if err := scheduleObject(c.ExecutionStack, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return nil
}

func executableStringBytes(value object.Object, operator string) ([]byte, error) {
	if value.Kind != object.StringKind { return nil, fmt.Errorf("vm: %s requires a string", operator) }
	switch str := value.Value.(type) {
	case *object.String:
		if str == nil { return nil, fmt.Errorf("vm: %s has nil string payload", operator) }
		return str.ExecutableBytes()
	case string:
		return []byte(str), nil
	default:
		return nil, fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
}

func formatCVSObject(value object.Object) (string, error) {
	switch value.Kind {
	case object.NullKind:
		return "null", nil
	case object.IntegerKind:
		n, ok := value.Value.(int64); if !ok { return "", fmt.Errorf("vm: cvs has malformed integer payload %T", value.Value) }
		return strconv.FormatInt(n,10), nil
	case object.RealKind:
		n, ok := value.Value.(float64); if !ok { return "", fmt.Errorf("vm: cvs has malformed real payload %T", value.Value) }
		if math.IsNaN(n) { return "NaN",nil }; if math.IsInf(n,1) { return "Infinity",nil }; if math.IsInf(n,-1) { return "-Infinity",nil }
		return strconv.FormatFloat(n,'g',-1,64),nil
	case object.BooleanKind:
		n, ok := value.Value.(bool); if !ok { return "", fmt.Errorf("vm: cvs has malformed boolean payload %T", value.Value) }
		return strconv.FormatBool(n),nil
	case object.NameKind, object.ImmediateNameKind:
		n, ok := value.Value.(string); if !ok { return "", fmt.Errorf("vm: cvs has malformed name payload %T", value.Value) }
		return n,nil
	case object.LiteralNameKind:
		n, ok := value.Value.(string); if !ok { return "", fmt.Errorf("vm: cvs has malformed literal-name payload %T", value.Value) }
		return "/"+n,nil
	case object.StringKind:
		return stringOperand(value,"cvs")
	default:
		return "", fmt.Errorf("vm: cvs does not support object kind %s",value.Kind)
	}
}

func writeStringBuffer(buffer *object.String, text string, operator string) (*object.String,error) {
	if buffer == nil { return nil,fmt.Errorf("vm: %s has nil string buffer",operator) }
	if buffer.Access()!=object.ReadWrite { return nil,fmt.Errorf("vm: %s requires a writable string buffer",operator) }
	if len(text)>buffer.Len() { return nil,fmt.Errorf("vm: %s buffer too small: need %d bytes, have %d",operator,len(text),buffer.Len()) }
	for n:=0;n<len(text);n++ { if err:=buffer.Put(n,text[n]);err!=nil{return nil,err} }
	return buffer.Slice(0,len(text))
}

func operatorCVS(c *ExecutionContext) error {
	bufferValue,err:=c.OperandStack.Peek(0); if err!=nil{return err}
	objectValue,err:=c.OperandStack.Peek(1); if err!=nil{return err}
	if bufferValue.Kind!=object.StringKind { return fmt.Errorf("vm: cvs requires a string buffer") }
	buffer,ok:=bufferValue.Value.(*object.String); if !ok||buffer==nil { return fmt.Errorf("vm: cvs requires a runtime string buffer") }
	text,err:=formatCVSObject(objectValue); if err!=nil{return err}
	result,err:=writeStringBuffer(buffer,text,"cvs"); if err!=nil{return err}
	_,_=c.OperandStack.Pop(); _,_=c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind:object.StringKind,Value:result})
}

func operatorCVRS(c *ExecutionContext) error {
	bufferValue,err:=c.OperandStack.Peek(0); if err!=nil{return err}
	radixValue,err:=c.OperandStack.Peek(1); if err!=nil{return err}
	numberValue,err:=c.OperandStack.Peek(2); if err!=nil{return err}
	if bufferValue.Kind!=object.StringKind { return fmt.Errorf("vm: cvrs requires a string buffer") }
	buffer,ok:=bufferValue.Value.(*object.String); if !ok||buffer==nil { return fmt.Errorf("vm: cvrs requires a runtime string buffer") }
	radix,err:=integerOperand(radixValue,"cvrs"); if err!=nil{return err}
	if radix<2||radix>36 { return fmt.Errorf("vm: cvrs radix %d outside [2,36]",radix) }
	if numberValue.Kind!=object.IntegerKind { return fmt.Errorf("vm: cvrs currently requires an integer number") }
	number,err:=integerOperand(numberValue,"cvrs"); if err!=nil{return err}
	text:=strconv.FormatInt(number,int(radix))
	result,err:=writeStringBuffer(buffer,text,"cvrs"); if err!=nil{return err}
	_,_=c.OperandStack.Pop(); _,_=c.OperandStack.Pop(); _,_=c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind:object.StringKind,Value:result})
}

// bindChildren returns a bound copy of a composite object's children. Only
// executable names resolving to operator objects are replaced.
func bindChildren(c *ExecutionContext, children []object.Object) ([]object.Object, error) {
	bound := append([]object.Object(nil), children...)
	for n := range bound {
		child := bound[n]
		switch child.Kind {
		case object.NameKind:
			if !child.Executable { continue }
			name, ok := child.Value.(string)
			if !ok { return nil, fmt.Errorf("vm: bind encountered malformed executable name %T", child.Value) }
			key := object.Object{Kind: object.LiteralNameKind, Value: name}
			resolved, found, err := c.DictionaryStack.Lookup(key)
			if err != nil { return nil, err }
			if found && resolved.Kind == object.OperatorKind { bound[n] = resolved }
		case object.ProcedureKind:
			nested, err := bindChildren(c, child.Children)
			if err != nil { return nil, err }
			child.Children = nested
			bound[n] = child
		case object.ArrayKind:
			if child.Executable {
				nested, err := bindChildren(c, child.Children)
				if err != nil { return nil, err }
				child.Children = nested
				bound[n] = child
			}
		}
	}
	return bound, nil
}

// operatorBind binds executable operator names in a procedure, including
// nested procedures, while leaving literal and non-operator names untouched.
func operatorBind(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if procedure.Kind != object.ProcedureKind {
		return fmt.Errorf("vm: bind requires a procedure")
	}
	bound, err := bindChildren(c, procedure.Children)
	if err != nil { return err }
	procedure.Children = bound
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(procedure)
}


// requireProcedure validates a procedure operand without consuming it.
func requireProcedure(value object.Object, operator string) error {
	if value.Kind != object.ProcedureKind { return fmt.Errorf("vm: %s requires a procedure", operator) }
	return nil
}

func activeExecutionStack(c *ExecutionContext, operator string) (*ExecutionStack, error) {
	if c.ExecutionStack == nil { return nil, fmt.Errorf("vm: %s requires an active interpreter", operator) }
	return c.ExecutionStack, nil
}

// operatorIf executes its procedure when the boolean operand is true.
func operatorIf(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	condition, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if err := requireProcedure(procedure, "if"); err != nil { return err }
	if condition.Kind != object.BooleanKind { return fmt.Errorf("vm: if requires a boolean condition") }
	value, ok := condition.Value.(bool)
	if !ok { return fmt.Errorf("vm: if condition has malformed payload %T", condition.Value) }
	stack, err := activeExecutionStack(c, "if")
	if err != nil { return err }
	if value && len(procedure.Children) > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if value { return pushExecutionObjects(stack, procedure.Children) }
	return nil
}

// operatorIfElse executes one of two procedures based on a boolean operand.
func operatorIfElse(c *ExecutionContext) error {
	falseProcedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	trueProcedure, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	condition, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	if err := requireProcedure(falseProcedure, "ifelse"); err != nil { return err }
	if err := requireProcedure(trueProcedure, "ifelse"); err != nil { return err }
	if condition.Kind != object.BooleanKind { return fmt.Errorf("vm: ifelse requires a boolean condition") }
	value, ok := condition.Value.(bool)
	if !ok { return fmt.Errorf("vm: ifelse condition has malformed payload %T", condition.Value) }
	stack, err := activeExecutionStack(c, "ifelse")
	if err != nil { return err }
	selected := falseProcedure
	if value { selected = trueProcedure }
	if len(selected.Children) > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return pushExecutionObjects(stack, selected.Children)
}

// operatorRepeat schedules a procedure a fixed number of times.
func operatorRepeat(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	count, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if err := requireProcedure(procedure, "repeat"); err != nil { return err }
	n, ok := count.Value.(int64)
	if count.Kind != object.IntegerKind || !ok || n < 0 { return fmt.Errorf("vm: repeat requires a non-negative integer count") }
	stack, err := activeExecutionStack(c, "repeat")
	if err != nil { return err }
	if n > 0 && len(procedure.Children)+1 > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if n == 0 { return nil }
	return stack.pushProcedureScope(&executionMarker{kind: markerRepeat, procedure: procedure, remaining: n})
}

// operatorLoop schedules a procedure until exit or the execution budget is exhausted.
func operatorLoop(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if err := requireProcedure(procedure, "loop"); err != nil { return err }
	stack, err := activeExecutionStack(c, "loop")
	if err != nil { return err }
	if len(procedure.Children)+1 > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	return stack.pushProcedureScope(&executionMarker{kind: markerLoop, procedure: procedure})
}

// operatorExit discards pending work through the nearest repeat/loop scope.
func operatorExit(c *ExecutionContext) error {
	stack, err := activeExecutionStack(c, "exit")
	if err != nil { return err }
	if _, removed := stack.removeNearestMarker(markerLoop, markerRepeat); !removed {
		return fmt.Errorf("vm: exit is not inside a loop")
	}
	return nil
}

// operatorStop exits the nearest stopped scope.
func operatorStop(c *ExecutionContext) error {
	stack, err := activeExecutionStack(c, "stop")
	if err != nil { return err }
	// Validate the control scope before checking result capacity. Outside a
	// stopped scope, stop is an invalid control transfer regardless of whether
	// the operand stack could accept its normal boolean result.
	if !stack.hasMarker(markerStopped) { return fmt.Errorf("vm: stop is not inside stopped") }
	if c.OperandStack.Len() >= c.OperandStack.Limit() { return ErrStackOverflow }
	if !stack.removeThroughMarker(markerStopped) { return fmt.Errorf("vm: stop is not inside stopped") }
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}

// operatorStopped executes a procedure and reports whether stop interrupted it.
func operatorStopped(c *ExecutionContext) error {
	procedure, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if err := requireProcedure(procedure, "stopped"); err != nil { return err }
	stack, err := activeExecutionStack(c, "stopped")
	if err != nil { return err }
	if len(procedure.Children)+1 > stack.limit-stack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	return stack.pushProcedureScope(&executionMarker{kind: markerStopped, procedure: procedure})
}


// runtimeArray returns an array's current contents and its backing representation.
func runtimeArray(value object.Object) (*object.Array, []object.Object, error) {
	if value.Kind != object.ArrayKind { return nil, nil, fmt.Errorf("vm: expected array, got %s", value.Kind) }
	if array, ok := value.Value.(*object.Array); ok {
		if array == nil { return nil, nil, fmt.Errorf("vm: nil array payload") }
		values, err := array.Values()
		return array, values, err
	}
	if value.Children != nil || value.Value == nil {
		return nil, append([]object.Object(nil), value.Children...), nil
	}
	return nil, nil, fmt.Errorf("vm: array has malformed payload %T", value.Value)
}

func integerOperand(value object.Object, operator string) (int64, error) {
	if value.Kind != object.IntegerKind { return 0, fmt.Errorf("vm: %s requires an integer", operator) }
	n, ok := value.Value.(int64)
	if !ok { return 0, fmt.Errorf("vm: %s has malformed integer payload %T", operator, value.Value) }
	return n, nil
}

func arrayLength(value object.Object) (int, error) {
	switch value.Kind {
	case object.DictionaryKind:
		dictionary, ok := value.Value.(*object.Dictionary)
		if !ok || dictionary == nil { return 0, fmt.Errorf("vm: dictionary has malformed payload %T", value.Value) }
		return dictionary.Len(), nil
	case object.ArrayKind:
		if array, ok := value.Value.(*object.Array); ok {
			if array == nil { return 0, fmt.Errorf("vm: nil array payload") }
			return array.Len(), nil
		}
		if value.Children != nil || value.Value == nil { return len(value.Children), nil }
		return 0, fmt.Errorf("vm: array has malformed payload %T", value.Value)
	case object.ProcedureKind:
		return len(value.Children), nil
	case object.StringKind:
		str, ok := value.Value.(*object.String)
		if !ok || str == nil { return 0, fmt.Errorf("vm: string has malformed payload %T", value.Value) }
		return str.Len(), nil
	default:
		return 0, fmt.Errorf("vm: length is not defined for %s", value.Kind)
	}
}

func operatorArray(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := integerOperand(top, "array")
	if err != nil { return err }
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: array length %d is invalid", n) }
	array, err := object.NewArray(int(n))
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
}

func operatorLength(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := arrayLength(value)
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(n)})
}

func operatorMaxLength(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != object.DictionaryKind { return fmt.Errorf("vm: maxlength requires a dictionary") }
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: maxlength has malformed dictionary payload %T", value.Value) }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(dictionary.Capacity())})
}

func operatorKnown(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: known requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if container.Kind != object.DictionaryKind { return fmt.Errorf("vm: known requires a dictionary") }
	dictionary, ok := container.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: known has malformed dictionary payload %T", container.Value) }
	_, found, err := dictionary.Get(key)
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: found})
}

func operatorUndef(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: undef requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if container.Kind != object.DictionaryKind { return fmt.Errorf("vm: undef requires a dictionary") }
	dictionary, ok := container.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: undef has malformed dictionary payload %T", container.Value) }
	if _, _, err := dictionary.Delete(key); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorGet(c *ExecutionContext) error {
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	var result object.Object
	switch container.Kind {
	case object.DictionaryKind:
		dictionary, ok := container.Value.(*object.Dictionary)
		if !ok || dictionary == nil { return fmt.Errorf("vm: get has malformed dictionary payload %T", container.Value) }
		var found bool
		result, found, err = dictionary.Get(key)
		if err != nil { return err }
		if !found { return fmt.Errorf("vm: get key not found: %v", key.Value) }
	case object.ArrayKind, object.StringKind:
		index, indexErr := integerOperand(key, "get")
		if indexErr != nil { return indexErr }
		if index < 0 || uint64(index) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: get index %d out of range", index) }
		if container.Kind == object.ArrayKind {
			array, values, arrayErr := runtimeArray(container)
			if arrayErr != nil { return arrayErr }
			if int(index) >= len(values) { return fmt.Errorf("vm: get index %d out of range [0,%d)", index, len(values)) }
			if array != nil { result, err = array.Get(int(index)); if err != nil { return err } } else { result = values[int(index)] }
		} else {
			str, ok := container.Value.(*object.String)
			if !ok || str == nil { return fmt.Errorf("vm: get has malformed string payload %T", container.Value) }
			ch, stringErr := str.Get(int(index))
			if stringErr != nil { return stringErr }
			result = object.Object{Kind: object.IntegerKind, Value: int64(ch)}
		}
	default:
		return fmt.Errorf("vm: get requires an array, string, or dictionary")
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(result))
}

func operatorPut(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	key, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	switch container.Kind {
	case object.DictionaryKind:
		dictionary, ok := container.Value.(*object.Dictionary)
		if !ok || dictionary == nil { return fmt.Errorf("vm: put has malformed dictionary payload %T", container.Value) }
		if err := dictionary.Put(key, value); err != nil { return err }
	case object.ArrayKind, object.StringKind:
		index, indexErr := integerOperand(key, "put")
		if indexErr != nil { return indexErr }
		if index < 0 || uint64(index) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: put index %d out of range", index) }
		if container.Kind == object.ArrayKind {
			array, values, arrayErr := runtimeArray(container)
			if arrayErr != nil { return arrayErr }
			if int(index) >= len(values) { return fmt.Errorf("vm: put index %d out of range [0,%d)", index, len(values)) }
			if array != nil {
				if err := array.Put(int(index), value); err != nil { return err }
			} else {
				container.Children[int(index)] = value
				c.OperandStack.values[c.OperandStack.Len()-3] = container
			}
		} else {
			str, ok := container.Value.(*object.String)
			if !ok || str == nil { return fmt.Errorf("vm: put has malformed string payload %T", container.Value) }
			ch, err := integerOperand(value, "string put")
			if err != nil { return err }
			if ch < 0 || ch > 255 { return fmt.Errorf("vm: put string byte %d is outside [0,255]", ch) }
			if err := str.Put(int(index), byte(ch)); err != nil { return err }
		}
	default:
		return fmt.Errorf("vm: put requires an array, string, or dictionary")
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorAload(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	array, values, err := runtimeArray(value)
	if err != nil { return err }
	if array != nil {
		values, err = array.Values()
		if err != nil { return err }
	}
	if len(values) > c.OperandStack.Limit()-c.OperandStack.Len() { return ErrStackOverflow }
	_, _ = c.OperandStack.Pop()
	for _, item := range values { if err := c.OperandStack.Push(normalizeRuntimeObject(item)); err != nil { return err } }
	return c.OperandStack.Push(value)
}

func operatorAstore(c *ExecutionContext) error {
	arrayValue, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	array, values, err := runtimeArray(arrayValue)
	if err != nil { return err }
	n := len(values)
	if c.OperandStack.Len() < n+1 { return ErrStackUnderflow }
	items := make([]object.Object, n)
	for i := 0; i < n; i++ {
		items[n-1-i], _ = c.OperandStack.Peek(i+1)
	}
	if array != nil {
		if array.Access() != object.ReadWrite { return fmt.Errorf("vm: astore destination array is not writable") }
		for i, item := range items { if err := array.Put(i, item); err != nil { return err } }
	} else {
		copy(arrayValue.Children, items)
		c.OperandStack.values[c.OperandStack.Len()-1] = arrayValue
	}
	for i := 0; i < n+1; i++ { _, _ = c.OperandStack.Pop() }
	return c.OperandStack.Push(arrayValue)
}

func operatorCopy(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if top.Kind == object.IntegerKind {
		n, err := integerOperand(top, "copy")
		if err != nil { return err }
		if n < 0 || uint64(n) > uint64(c.OperandStack.Len()-1) { return fmt.Errorf("vm: copy count %d exceeds available operands", n) }
		if n > 0 && n-1 > int64(c.OperandStack.Limit()-c.OperandStack.Len()) { return ErrStackOverflow }
		start := c.OperandStack.Len()-1-int(n)
		items := append([]object.Object(nil), c.OperandStack.values[start:start+int(n)]...)
		_, _ = c.OperandStack.Pop()
		for _, item := range items { if err := c.OperandStack.Push(normalizeRuntimeObject(item)); err != nil { return err } }
		return nil
	}
	sourceValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if top.Kind == object.DictionaryKind || sourceValue.Kind == object.DictionaryKind {
		if top.Kind != object.DictionaryKind || sourceValue.Kind != object.DictionaryKind {
			return fmt.Errorf("vm: dictionary copy requires dictionary source and destination")
		}
		destinationDictionary, ok := top.Value.(*object.Dictionary)
		if !ok || destinationDictionary == nil { return fmt.Errorf("vm: copy has malformed destination dictionary payload %T", top.Value) }
		sourceDictionary, ok := sourceValue.Value.(*object.Dictionary)
		if !ok || sourceDictionary == nil { return fmt.Errorf("vm: copy has malformed source dictionary payload %T", sourceValue.Value) }
		if err := destinationDictionary.CopyFrom(sourceDictionary); err != nil { return err }
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		return c.OperandStack.Push(top)
	}
	if top.Kind == object.StringKind || sourceValue.Kind == object.StringKind {
		if top.Kind != object.StringKind || sourceValue.Kind != object.StringKind {
			return fmt.Errorf("vm: string copy requires string source and destination")
		}
		destinationString, err := runtimeString(top, "copy destination")
		if err != nil { return err }
		sourceString, err := runtimeString(sourceValue, "copy source")
		if err != nil { return err }
		sourceBytes, err := sourceString.Bytes()
		if err != nil { return err }
		if len(sourceBytes) > destinationString.Len() {
			return fmt.Errorf("vm: copy source string length %d exceeds destination length %d", len(sourceBytes), destinationString.Len())
		}
		if destinationString.Access() != object.ReadWrite {
			return fmt.Errorf("vm: copy destination string is not writable")
		}
		// Bytes returns a detached snapshot, making overlapping string views safe.
		for i, value := range sourceBytes {
			if err := destinationString.Put(i, value); err != nil { return err }
		}
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		return c.OperandStack.Push(top)
	}
	destination, destinationContents, err := runtimeArray(top)
	if err != nil { return fmt.Errorf("vm: copy destination must be an array, dictionary, or integer count: %w", err) }
	_, source, err := runtimeArray(sourceValue)
	if err != nil { return err }
	if len(source) > len(destinationContents) { return fmt.Errorf("vm: copy source length %d exceeds destination length %d", len(source), len(destinationContents)) }
	if destination != nil {
		if destination.Access() != object.ReadWrite { return fmt.Errorf("vm: copy destination array is not writable") }
		for i, item := range source { if err := destination.Put(i, item); err != nil { return err } }
	} else {
		copy(top.Children, source)
		c.OperandStack.values[c.OperandStack.Len()-1] = top
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(top)
}

func operatorIndex(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := integerOperand(top, "index")
	if err != nil { return err }
	if n < 0 || n >= int64(c.OperandStack.Len()-1) { return fmt.Errorf("vm: index %d exceeds available operands", n) }
	value, _ := c.OperandStack.Peek(int(n)+1)
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(value))
}

func operatorRoll(c *ExecutionContext) error {
	jValue, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	nValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	j, err := integerOperand(jValue, "roll")
	if err != nil { return err }
	n, err := integerOperand(nValue, "roll")
	if err != nil { return err }
	if n < 0 || n > int64(c.OperandStack.Len()-2) { return fmt.Errorf("vm: roll count %d exceeds available operands", n) }
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if n <= 1 { return nil }
	shift := j % n
	if shift < 0 { shift += n }
	start := c.OperandStack.Len()-int(n)
	values := append([]object.Object(nil), c.OperandStack.values[start:]...)
	for i := int64(0); i < n; i++ {
		c.OperandStack.values[start+int((i+shift)%n)] = values[int(i)]
	}
	return nil
}

func operatorMark(c *ExecutionContext) error {
	return c.OperandStack.Push(object.Object{Kind: object.MarkKind})
}

func nearestMarkIndex(s *OperandStack) int {
	if s == nil { return -1 }
	for i := len(s.values)-1; i >= 0; i-- { if s.values[i].Kind == object.MarkKind { return i } }
	return -1
}

func operatorClearToMark(c *ExecutionContext) error {
	index := nearestMarkIndex(c.OperandStack)
	if index < 0 { return fmt.Errorf("vm: cleartomark has no matching mark") }
	for i := index; i < len(c.OperandStack.values); i++ { c.OperandStack.values[i] = object.Object{} }
	c.OperandStack.values = c.OperandStack.values[:index]
	return nil
}

func operatorCountToMark(c *ExecutionContext) error {
	index := nearestMarkIndex(c.OperandStack)
	if index < 0 { return fmt.Errorf("vm: counttomark has no matching mark") }
	if c.OperandStack.Len() >= c.OperandStack.Limit() { return ErrStackOverflow }
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(c.OperandStack.Len()-index-1)})
}


// runtimeString extracts a reference-backed PostScript string.
func runtimeString(value object.Object, operator string) (*object.String, error) {
	if value.Kind != object.StringKind {
		return nil, fmt.Errorf("vm: %s requires a string", operator)
	}
	str, ok := value.Value.(*object.String)
	if !ok || str == nil {
		return nil, fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
	return str, nil
}

func checkedInterval(startValue, countValue object.Object, length int, operator string) (int, int, error) {
	start, err := integerOperand(startValue, operator)
	if err != nil { return 0, 0, err }
	count, err := integerOperand(countValue, operator)
	if err != nil { return 0, 0, err }
	if start < 0 || count < 0 || uint64(start) > uint64(length) || uint64(count) > uint64(length)-uint64(start) {
		return 0, 0, fmt.Errorf("vm: %s interval [%d,%d) out of range for length %d", operator, start, start+count, length)
	}
	return int(start), int(count), nil
}

func operatorString(c *ExecutionContext) error {
	top, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	n, err := integerOperand(top, "string")
	if err != nil { return err }
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1)) { return fmt.Errorf("vm: string length %d is invalid", n) }
	str := object.NewString(make([]byte, int(n)))
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.StringKind, Value: str})
}

func operatorGetInterval(c *ExecutionContext) error {
	countValue, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	startValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	container, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	var result object.Object
	switch container.Kind {
	case object.ArrayKind:
		array, values, err := runtimeArray(container)
		if err != nil { return err }
		start, count, err := checkedInterval(startValue, countValue, len(values), "getinterval")
		if err != nil { return err }
		if array != nil {
			view, err := array.Slice(start, start+count)
			if err != nil { return err }
			result = object.Object{Kind: object.ArrayKind, Value: view}
		} else {
			result = object.Object{Kind: object.ArrayKind, Children: container.Children[start:start+count]}
		}
	case object.StringKind:
		str, err := runtimeString(container, "getinterval")
		if err != nil { return err }
		start, count, err := checkedInterval(startValue, countValue, str.Len(), "getinterval")
		if err != nil { return err }
		view, err := str.Slice(start, start+count)
		if err != nil { return err }
		result = object.Object{Kind: object.StringKind, Value: view}
	default:
		return fmt.Errorf("vm: getinterval requires an array or string")
	}
	for i:=0;i<3;i++ { _, _ = c.OperandStack.Pop() }
	return c.OperandStack.Push(normalizeRuntimeObject(result))
}

func operatorPutInterval(c *ExecutionContext) error {
	source, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	startValue, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	destination, err := c.OperandStack.Peek(2)
	if err != nil { return err }
	start, err := integerOperand(startValue, "putinterval")
	if err != nil { return err }

	switch destination.Kind {
	case object.ArrayKind:
		// Check write permission before reading the destination or validating
		// its interval, so access errors take precedence consistently.
		if dst, ok := destination.Value.(*object.Array); ok && dst != nil && dst.Access() != object.ReadWrite {
			return fmt.Errorf("vm: putinterval destination array is not writable")
		}
		dst, dstValues, err := runtimeArray(destination)
		if err != nil { return err }
		_, srcValues, err := runtimeArray(source)
		if err != nil { return fmt.Errorf("vm: putinterval array source: %w", err) }
		if start < 0 || uint64(start) > uint64(len(dstValues)) || uint64(len(srcValues)) > uint64(len(dstValues))-uint64(start) {
			return fmt.Errorf("vm: putinterval destination range [%d,%d) out of range for length %d", start, start+int64(len(srcValues)), len(dstValues))
		}
		if dst != nil {
			if err := dst.PutRange(int(start), srcValues); err != nil { return err }
		} else {
			copy(destination.Children[int(start):int(start)+len(srcValues)], srcValues)
			c.OperandStack.values[c.OperandStack.Len()-3] = destination
		}
	case object.StringKind:
		dst, err := runtimeString(destination, "putinterval")
		if err != nil { return err }
		if dst.Access() != object.ReadWrite {
			return fmt.Errorf("vm: putinterval destination string is not writable")
		}
		src, err := runtimeString(source, "putinterval")
		if err != nil { return fmt.Errorf("vm: putinterval string source: %w", err) }
		sourceBytes, err := src.Bytes()
		if err != nil { return err }
		if start < 0 || uint64(start) > uint64(dst.Len()) || uint64(len(sourceBytes)) > uint64(dst.Len())-uint64(start) {
			return fmt.Errorf("vm: putinterval destination range [%d,%d) out of range for length %d", start, start+int64(len(sourceBytes)), dst.Len())
		}
		if err := dst.PutRange(int(start), sourceBytes); err != nil { return err }
	default:
		return fmt.Errorf("vm: putinterval destination must be an array or string")
	}
	for i := 0; i < 3; i++ { _, _ = c.OperandStack.Pop() }
	return nil
}

func stringSearch(c *ExecutionContext, anchored bool) error {
	seekValue,err:=c.OperandStack.Peek(0)
	if err!=nil{return err}
	sourceValue,err:=c.OperandStack.Peek(1)
	if err!=nil{return err}
	source,err:=runtimeString(sourceValue,"search")
	if err!=nil{return err}
	seek,err:=runtimeString(seekValue,"search")
	if err!=nil{return err}
	sourceBytes,err:=source.Bytes()
	if err!=nil{return err}
	seekBytes,err:=seek.Bytes()
	if err!=nil{return err}
	index:=-1
	if anchored {
		if len(seekBytes)<=len(sourceBytes) && bytes.Equal(sourceBytes[:len(seekBytes)],seekBytes) { index=0 }
	} else {
		index=bytes.Index(sourceBytes,seekBytes)
	}
	if index<0 {
		_,_=c.OperandStack.Pop()
		_,_=c.OperandStack.Pop()
		_ = c.OperandStack.Push(sourceValue)
		return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:false})
	}
	if c.OperandStack.Len()+2 > c.OperandStack.Limit() { return ErrStackOverflow }
	pre,err:=source.Slice(0,index)
	if err!=nil{return err}
	match,err:=source.Slice(index,index+len(seekBytes))
	if err!=nil{return err}
	post,err:=source.Slice(index+len(seekBytes),len(sourceBytes))
	if err!=nil{return err}
	_,_=c.OperandStack.Pop()
	_,_=c.OperandStack.Pop()
	for _,part:=range []*object.String{post,match,pre} {
		if err:=c.OperandStack.Push(object.Object{Kind:object.StringKind,Value:part});err!=nil{return err}
	}
	return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:true})
}

func operatorSearch(c *ExecutionContext) error { return stringSearch(c,false) }
func operatorAnchorSearch(c *ExecutionContext) error { return stringSearch(c,true) }

func sameChildren(left,right []object.Object) bool {
	if len(left)!=len(right) { return false }
	if len(left)==0 { return false }
	return &left[0]==&right[0]
}

func equalIntegerAndReal(integer int64, real float64) bool {
	if math.IsNaN(real) || math.IsInf(real, 0) || math.Trunc(real) != real {
		return false
	}
	integerValue, accuracy := new(big.Float).SetFloat64(real).Int(nil)
	return accuracy == big.Exact && integerValue.IsInt64() && integerValue.Int64() == integer
}

func equalObjects(left,right object.Object) bool {
	if left.Kind!=right.Kind {
		if left.Kind==object.IntegerKind && right.Kind==object.RealKind {
			l,lok:=left.Value.(int64);r,rok:=right.Value.(float64);return lok&&rok&&equalIntegerAndReal(l,r)
		}
		if left.Kind==object.RealKind && right.Kind==object.IntegerKind {
			l,lok:=left.Value.(float64);r,rok:=right.Value.(int64);return lok&&rok&&equalIntegerAndReal(r,l)
		}
		return false
	}
	switch left.Kind {
	case object.NullKind: return true
	case object.IntegerKind:
		l,lok:=left.Value.(int64);r,rok:=right.Value.(int64);return lok&&rok&&l==r
	case object.RealKind:
		l,lok:=left.Value.(float64);r,rok:=right.Value.(float64);return lok&&rok&&l==r
	case object.BooleanKind:
		l,lok:=left.Value.(bool);r,rok:=right.Value.(bool);return lok&&rok&&l==r
	case object.StringKind:
		leftString,leftOK:=left.Value.(*object.String)
		rightString,rightOK:=right.Value.(*object.String)
		return leftOK && rightOK && leftString!=nil && leftString==rightString
	case object.ArrayKind:
		l,lok:=left.Value.(*object.Array);r,rok:=right.Value.(*object.Array)
		if lok||rok { return lok&&rok&&l!=nil&&l==r }
		return sameChildren(left.Children,right.Children)
	case object.DictionaryKind:
		l,lok:=left.Value.(*object.Dictionary);r,rok:=right.Value.(*object.Dictionary)
		return lok&&rok&&l!=nil&&l==r
	case object.ProcedureKind:
		if left.Identity != nil || right.Identity != nil {
			return left.Identity != nil && left.Identity == right.Identity
		}
		return sameChildren(left.Children,right.Children)
	default:
		return reflect.DeepEqual(left.Value,right.Value)
	}
}

func operatorEqual(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: eq requires an available execution context and operand stack") }
	right,err:=c.OperandStack.Peek(0);if err!=nil{return err}
	left,err:=c.OperandStack.Peek(1);if err!=nil{return err}
	result:=equalObjects(left,right)
	_,_=c.OperandStack.Pop();_,_=c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:result})
}
func operatorNotEqual(c *ExecutionContext) error {
	if err:=operatorEqual(c);err!=nil{return err}
	value,err:=c.OperandStack.Pop();if err!=nil{return err}
	equal,_:=value.Value.(bool)
	return c.OperandStack.Push(object.Object{Kind:object.BooleanKind,Value:!equal})
}


// normalizeRuntimeObject materializes literal composite objects as shared
// runtime references before they are exposed on the operand stack.
func normalizeRuntimeObject(value object.Object) object.Object {
	if value.Kind == object.StringKind {
		if text, ok := value.Value.(string); ok {
			value.Value = object.StringFromText(text)
		}
	}
	if value.Kind == object.ArrayKind && value.Value == nil {
		value.Value = object.ArrayFrom(value.Children)
		value.Children = nil
	}
	return value
}

func postScriptTypeName(value object.Object) (string, error) {
	switch value.Kind {
	case object.NullKind: return "nulltype", nil
	case object.IntegerKind: return "integertype", nil
	case object.RealKind: return "realtype", nil
	case object.BooleanKind: return "booleantype", nil
	case object.StringKind: return "stringtype", nil
	case object.NameKind, object.LiteralNameKind, object.ImmediateNameKind, object.EncodedNameKind: return "nametype", nil
	case object.MarkKind: return "marktype", nil
	case object.ArrayKind, object.ProcedureKind: return "arraytype", nil
	case object.DictionaryKind: return "dicttype", nil
	case object.OperatorKind: return "operatortype", nil
	default: return "", fmt.Errorf("vm: type is undefined for object kind %s", value.Kind)
	}
}

func operatorType(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: type requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	name, err := postScriptTypeName(value)
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: name})
}

func restrictObjectAccess(value *object.Object, access object.Access, operator string) error {
	switch value.Kind {
	case object.ArrayKind:
		array, ok := value.Value.(*object.Array)
		if !ok || array == nil { return fmt.Errorf("vm: %s requires a runtime array reference", operator) }
		return array.SetAccess(access)
	case object.StringKind:
		str, ok := value.Value.(*object.String)
		if !ok || str == nil { return fmt.Errorf("vm: %s requires a runtime string reference", operator) }
		return str.SetAccess(access)
	case object.DictionaryKind:
		dict, ok := value.Value.(*object.Dictionary)
		if !ok || dict == nil { return fmt.Errorf("vm: %s requires a runtime dictionary reference", operator) }
		return dict.SetAccess(access)
	default:
		return fmt.Errorf("vm: %s requires an array, string, or dictionary", operator)
	}
}

func operatorAccess(c *ExecutionContext, access object.Access, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	value = normalizeRuntimeObject(value)
	if err := restrictObjectAccess(&value, access, operator); err != nil { return err }
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}
func operatorReadOnly(c *ExecutionContext) error { return operatorAccess(c, object.ReadOnly, "readonly") }
func operatorExecuteOnly(c *ExecutionContext) error { return operatorAccess(c, object.ExecuteOnly, "executeonly") }
func operatorNoAccess(c *ExecutionContext) error { return operatorAccess(c, object.NoAccess, "noaccess") }

func convertExecutable(value object.Object, executable bool) object.Object {
	switch value.Kind {
	case object.NameKind, object.LiteralNameKind:
		if executable { value.Kind = object.NameKind } else { value.Kind = object.LiteralNameKind }
	case object.ProcedureKind:
		if !executable {
			value.Kind = object.ArrayKind
			value.Value = object.ArrayFrom(value.Children)
			value.Children = nil
		}
	}
	value.Executable = executable
	return value
}
func operatorCvx(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: cvx requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	value = normalizeRuntimeObject(value)
	value = convertExecutable(value, true)
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}
func operatorCvlit(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: cvlit requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	value = normalizeRuntimeObject(value)
	value = convertExecutable(value, false)
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}

func stringOperand(value object.Object, operator string) (string, error) {
	if value.Kind != object.StringKind { return "", fmt.Errorf("vm: %s requires a string", operator) }
	switch str := value.Value.(type) {
	case string:
		return str, nil
	case *object.String:
		if str == nil { return "", fmt.Errorf("vm: %s has nil string payload", operator) }
		return str.Text()
	default:
		return "", fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
}

func parseNumericText(value object.Object, operator string) (float64, error) {
	text, err := stringOperand(value, operator)
	if err != nil { return 0, err }
	parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("vm: %s cannot convert string %q to a finite number", operator, text)
	}
	return parsed, nil
}

// parseDecimalInteger truncates a decimal string toward zero without first
// rounding it through float64, preserving values near the int64 boundaries.
).MatchString(text) {
		return 0, fmt.Errorf("invalid decimal integer")
	}
	rational, ok := new(big.Rat).SetString(text)
	if !ok {
		return 0, fmt.Errorf("invalid decimal integer")
	}
	integer := new(big.Int).Quo(rational.Num(), rational.Denom())
	if !integer.IsInt64() {
		return 0, fmt.Errorf("decimal integer is outside int64 range")
	}
	return integer.Int64(), nil
}

func operatorCvi(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: cvi requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	var result int64
	switch value.Kind {
	case object.IntegerKind:
		result, err = integerOperand(value, "cvi")
	case object.RealKind:
		var n float64
		n, ok := value.Value.(float64)
		if !ok { return fmt.Errorf("vm: cvi has malformed real payload %T", value.Value) }
		n = math.Trunc(n)
		if math.IsNaN(n) || math.IsInf(n, 0) || n < -9223372036854775808.0 || n >= 9223372036854775808.0 {
			return fmt.Errorf("vm: cvi real value is outside int64 range")
		}
		result = int64(n)
	case object.StringKind:
		text, textErr := stringOperand(value, "cvi")
		if textErr != nil { return textErr }
		trimmed := strings.TrimSpace(text)
		if integer, parseErr := strconv.ParseInt(trimmed, 10, 64); parseErr == nil {
			result = integer
			break
		}
		result, err = parseDecimalInteger(trimmed)
		if err != nil {
			return fmt.Errorf("vm: cvi cannot convert string %q to int64: %w", text, err)
		}
	default:
		return fmt.Errorf("vm: cvi requires an integer, real, or numeric string")
	}
	if err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: result})
}

func operatorCvr(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil { return fmt.Errorf("vm: cvr requires an available execution context and operand stack") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	var result float64
	switch value.Kind {
	case object.IntegerKind:
		n, err := integerOperand(value, "cvr"); if err != nil { return err }; result = float64(n)
	case object.RealKind:
		n, ok := value.Value.(float64); if !ok { return fmt.Errorf("vm: cvr has malformed real payload %T", value.Value) }; result = n
	case object.StringKind:
		result, err = parseNumericText(value, "cvr"); if err != nil { return err }
	default:
		return fmt.Errorf("vm: cvr requires an integer, real, or numeric string")
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return fmt.Errorf("vm: cvr requires a finite real value")
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}

func operatorCvn(c *ExecutionContext) error {
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	var name string
	switch value.Kind {
	case object.StringKind:
		name, err = stringOperand(value, "cvn")
		if err != nil { return err }
	case object.NameKind, object.LiteralNameKind:
		var ok bool
		name, ok = value.Value.(string)
		if !ok { return fmt.Errorf("vm: cvn has malformed name payload %T", value.Value) }
	default:
		return fmt.Errorf("vm: cvn requires a string or name")
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.NameKind, Value: name, Executable: true})
}


// compareNumericOperands compares PostScript integer and real operands without
// first rounding int64 values through float64.
func compareNumericOperands(left, right object.Object) (int, error) {
	if left.Kind == object.IntegerKind && right.Kind == object.IntegerKind {
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		if !lok || !rok { return 0, fmt.Errorf("vm: malformed integer operand") }
		switch { case l < r: return -1, nil; case l > r: return 1, nil; default: return 0, nil }
	}
	toRat := func(value object.Object) (*big.Rat, error) {
		switch value.Kind {
		case object.IntegerKind:
			n, ok := value.Value.(int64)
			if !ok { return nil, fmt.Errorf("vm: malformed integer operand") }
			return new(big.Rat).SetInt64(n), nil
		case object.RealKind:
			n, ok := value.Value.(float64)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
				return nil, fmt.Errorf("vm: malformed or non-finite real operand")
			}
			r := new(big.Rat).SetFloat64(n)
			if r == nil { return nil, fmt.Errorf("vm: malformed real operand") }
			return r, nil
		default:
			return nil, fmt.Errorf("vm: relational operator requires integer or real operands")
		}
	}
	l, err := toRat(left)
	if err != nil { return 0, err }
	r, err := toRat(right)
	if err != nil { return 0, err }
	return l.Cmp(r), nil
}

func relationalOperator(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	left, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	comparison, err := compareNumericOperands(left, right)
	if err != nil { return err }
	var result bool
	switch operator {
	case "lt": result = comparison < 0
	case "le": result = comparison <= 0
	case "gt": result = comparison > 0
	case "ge": result = comparison >= 0
	default: return fmt.Errorf("vm: unsupported relational operator %q", operator)
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: result})
}

func operatorLessThan(c *ExecutionContext) error { return relationalOperator(c, "lt") }
func operatorLessEqual(c *ExecutionContext) error { return relationalOperator(c, "le") }
func operatorGreaterThan(c *ExecutionContext) error { return relationalOperator(c, "gt") }
func operatorGreaterEqual(c *ExecutionContext) error { return relationalOperator(c, "ge") }

func booleanOrIntegerBinary(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	left, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	var result object.Object
	switch left.Kind {
	case object.BooleanKind:
		l, lok := left.Value.(bool)
		r, rok := right.Value.(bool)
		if right.Kind != object.BooleanKind || !lok || !rok {
			return fmt.Errorf("vm: %s requires two booleans or two integers", operator)
		}
		var value bool
		switch operator {
		case "and": value = l && r
		case "or": value = l || r
		case "xor": value = l != r
		}
		result = object.Object{Kind: object.BooleanKind, Value: value}
	case object.IntegerKind:
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		if right.Kind != object.IntegerKind || !lok || !rok {
			return fmt.Errorf("vm: %s requires two booleans or two integers", operator)
		}
		var value int64
		switch operator {
		case "and": value = l & r
		case "or": value = l | r
		case "xor": value = l ^ r
		}
		result = object.Object{Kind: object.IntegerKind, Value: value}
	default:
		return fmt.Errorf("vm: %s requires two booleans or two integers", operator)
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(result)
}

func operatorAnd(c *ExecutionContext) error { return booleanOrIntegerBinary(c, "and") }
func operatorOr(c *ExecutionContext) error { return booleanOrIntegerBinary(c, "or") }
func operatorXor(c *ExecutionContext) error { return booleanOrIntegerBinary(c, "xor") }

func operatorNot(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: not requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	var result object.Object
	switch value.Kind {
	case object.BooleanKind:
		boolean, ok := value.Value.(bool)
		if !ok { return fmt.Errorf("vm: not has malformed boolean operand") }
		result = object.Object{Kind: object.BooleanKind, Value: !boolean}
	case object.IntegerKind:
		integer, ok := value.Value.(int64)
		if !ok { return fmt.Errorf("vm: not has malformed integer operand") }
		result = object.Object{Kind: object.IntegerKind, Value: ^integer}
	default:
		return fmt.Errorf("vm: not requires a boolean or integer")
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(result)
}


// operatorBitshift applies PostScript bitshift using the VM's signed 64-bit
// integer representation. Positive counts shift left; negative counts shift
// right with sign extension. Counts outside the word width produce the
// corresponding all-zero or sign-filled result.
func operatorBitshift(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: bitshift requires an available execution context and operand stack")
	}
	shiftObject, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	valueObject, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if shiftObject.Kind != object.IntegerKind || valueObject.Kind != object.IntegerKind {
		return fmt.Errorf("vm: bitshift requires two integers")
	}
	shift, shiftOK := shiftObject.Value.(int64)
	value, valueOK := valueObject.Value.(int64)
	if !shiftOK || !valueOK {
		return fmt.Errorf("vm: bitshift has malformed integer operand")
	}
	var result int64
	if shift >= 0 {
		if shift >= 64 { result = 0 } else { result = value << uint(shift) }
	} else {
		// Avoid negating MinInt64, whose absolute value is not representable.
		magnitude := uint64(-(shift + 1)) + 1
		if magnitude >= 64 {
			if value < 0 { result = -1 }
		} else {
			result = value >> uint(magnitude)
		}
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: result})
}


// unaryNumericOperator implements the core unary arithmetic and real math
// operators. It validates the complete result before consuming the operand.
func unaryNumericOperator(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind == object.IntegerKind {
		n, ok := value.Value.(int64)
		if !ok { return fmt.Errorf("vm: %s has malformed integer operand", operator) }
		switch operator {
		case "neg":
			if n == math.MinInt64 { return fmt.Errorf("vm: neg integer overflow") }
			_, _ = c.OperandStack.Pop()
			return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: -n})
		case "abs":
			if n == math.MinInt64 { return fmt.Errorf("vm: abs integer overflow") }
			if n < 0 { n = -n }
			_, _ = c.OperandStack.Pop()
			return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
		case "ceiling", "floor", "round", "truncate":
			return nil
		}
	}
	if value.Kind != object.IntegerKind && value.Kind != object.RealKind {
		return fmt.Errorf("vm: %s requires an integer or real operand", operator)
	}
	n, ok := numeric(value)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return fmt.Errorf("vm: %s requires a finite numeric operand", operator)
	}
	var result float64
	switch operator {
	case "neg": result = -n
	case "abs": result = math.Abs(n)
	case "ceiling": result = math.Ceil(n)
	case "floor": result = math.Floor(n)
	case "round": result = math.Round(n)
	case "truncate": result = math.Trunc(n)
	case "sqrt":
		if n < 0 { return fmt.Errorf("vm: sqrt domain error") }
		result = math.Sqrt(n)
	case "ln":
		if n <= 0 { return fmt.Errorf("vm: ln domain error") }
		result = math.Log(n)
	case "log":
		if n <= 0 { return fmt.Errorf("vm: log domain error") }
		result = math.Log10(n)
	case "sin":
		degrees := math.Remainder(n, 360)
		result = math.Sin(degrees * math.Pi / 180)
	case "cos":
		degrees := math.Remainder(n, 360)
		result = math.Cos(degrees * math.Pi / 180)
	default: return fmt.Errorf("vm: unsupported unary numeric operator %q", operator)
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return fmt.Errorf("vm: %s produced a non-finite result", operator)
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}
func operatorNeg(c *ExecutionContext) error { return unaryNumericOperator(c, "neg") }
func operatorAbs(c *ExecutionContext) error { return unaryNumericOperator(c, "abs") }
func operatorCeiling(c *ExecutionContext) error { return unaryNumericOperator(c, "ceiling") }
func operatorFloor(c *ExecutionContext) error { return unaryNumericOperator(c, "floor") }
func operatorRound(c *ExecutionContext) error { return unaryNumericOperator(c, "round") }
func operatorTruncate(c *ExecutionContext) error { return unaryNumericOperator(c, "truncate") }
func operatorSqrt(c *ExecutionContext) error { return unaryNumericOperator(c, "sqrt") }
func operatorLn(c *ExecutionContext) error { return unaryNumericOperator(c, "ln") }
func operatorLog(c *ExecutionContext) error { return unaryNumericOperator(c, "log") }
func operatorSin(c *ExecutionContext) error { return unaryNumericOperator(c, "sin") }
func operatorCos(c *ExecutionContext) error { return unaryNumericOperator(c, "cos") }


// integerDivisionOperator implements PostScript integer quotient and remainder.
// Operands are inspected and validated before either is consumed.
func integerDivisionOperator(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	rightObject, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	leftObject, err := c.OperandStack.Peek(1)
	if err != nil { return err }
	if leftObject.Kind != object.IntegerKind || rightObject.Kind != object.IntegerKind {
		return fmt.Errorf("vm: %s requires two integers", operator)
	}
	left, err := integerOperand(leftObject, operator)
	if err != nil { return err }
	right, err := integerOperand(rightObject, operator)
	if err != nil { return err }
	if right == 0 { return fmt.Errorf("vm: %s division by zero", operator) }
	var result int64
	if operator == "idiv" {
		if left == math.MinInt64 && right == -1 {
			return fmt.Errorf("vm: idiv integer overflow")
		}
		result = left / right
	} else {
		result = left % right
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: result})
}

func operatorIDiv(c *ExecutionContext) error { return integerDivisionOperator(c, "idiv") }
func operatorMod(c *ExecutionContext) error { return integerDivisionOperator(c, "mod") }
