package vm

import (
	"fmt"
	"math"
	"math/big"
	"sort"

	"github.com/jilieryuyi/go-PostScript/object"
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

// NewStandardOperatorRegistry creates the initial core operator set.
func NewStandardOperatorRegistry() *OperatorRegistry {
	registry := NewOperatorRegistry()
	_ = registry.Register("dup", operatorDup)
	_ = registry.Register("exch", operatorExch)
	_ = registry.Register("pop", operatorPop)
	_ = registry.Register("clear", operatorClear)
	_ = registry.Register("add", operatorAdd)
	_ = registry.Register("sub", operatorSub)
	_ = registry.Register("mul", operatorMul)
	_ = registry.Register("div", operatorDiv)
	_ = registry.Register("dict", operatorDict)
	_ = registry.Register("def", operatorDef)
	_ = registry.Register("begin", operatorBegin)
	_ = registry.Register("end", operatorEnd)
	_ = registry.Register("currentdict", operatorCurrentDict)
	_ = registry.Register("load", operatorLoad)
	_ = registry.Register("store", operatorStore)
	_ = registry.Register("where", operatorWhere)
	_ = registry.Register("systemdict", operatorSystemDict)
	_ = registry.Register("userdict", operatorUserDict)
	_ = registry.Register("exec", operatorExec)
	_ = registry.Register("bind", operatorBind)
	_ = registry.Register("if", operatorIf)
	_ = registry.Register("ifelse", operatorIfElse)
	_ = registry.Register("repeat", operatorRepeat)
	_ = registry.Register("loop", operatorLoop)
	_ = registry.Register("exit", operatorExit)
	_ = registry.Register("stop", operatorStop)
	_ = registry.Register("stopped", operatorStopped)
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
	context.OperandStack.Clear()
	return nil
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
	right, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	r, ok := numeric(right)
	if !ok { return fmt.Errorf("vm: div requires integer or real operands") }
	if r == 0 { return fmt.Errorf("vm: division by zero") }
	return binaryNumeric(c, "div", false)
}


// operatorDict creates a dictionary with the requested maximum entry count.
func operatorDict(c *ExecutionContext) error {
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
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if value.Kind != object.DictionaryKind { return fmt.Errorf("vm: begin requires a dictionary") }
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil { return fmt.Errorf("vm: begin received malformed dictionary object") }
	if err := c.DictionaryStack.Push(dictionary); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return nil
}

func operatorEnd(c *ExecutionContext) error {
	if c.DictionaryStack.Len() == 0 { return ErrEmptyDictStack }
	_, err := c.DictionaryStack.Pop()
	return err
}

func operatorCurrentDict(c *ExecutionContext) error {
	dictionary, err := c.DictionaryStack.Current()
	if err != nil { return err }
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
}

func operatorLoad(c *ExecutionContext) error {
	name, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if name.Kind != object.LiteralNameKind { return fmt.Errorf("vm: load requires a literal name") }
	value, found, err := c.DictionaryStack.Lookup(name)
	if err != nil { return err }
	if !found { return fmt.Errorf("%w: %v", ErrUndefinedName, name.Value) }
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(value)
}


// operatorStore replaces the nearest existing definition, or defines in the
// current dictionary when the key is not present in the dictionary stack.
func operatorStore(c *ExecutionContext) error {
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
	key, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	dictionary, found, err := c.DictionaryStack.Find(key)
	if err != nil { return err }
	if found && c.OperandStack.Len()+1 > c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	if !found {
		return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: false})
	}
	if err := c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil { return err }
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}


// operatorSystemDict pushes the interpreter's system dictionary.
func operatorSystemDict(c *ExecutionContext) error {
	if c.SystemDictionary == nil { return fmt.Errorf("vm: systemdict is not initialized") }
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: c.SystemDictionary})
}

// operatorUserDict pushes the interpreter's user dictionary.
func operatorUserDict(c *ExecutionContext) error {
	if c.UserDictionary == nil { return fmt.Errorf("vm: userdict is not initialized") }
	return c.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: c.UserDictionary})
}


// operatorExec schedules an operand object for execution. It consumes the
// operand only after the execution stack has accepted the scheduled work.
func operatorExec(c *ExecutionContext) error {
	if c.ExecutionStack == nil { return fmt.Errorf("vm: exec requires an active interpreter") }
	value, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	if err := scheduleObject(c.ExecutionStack, value); err != nil { return err }
	_, _ = c.OperandStack.Pop()
	return nil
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
	for n := stack.Len()-1; n >= 0; n-- {
		value := stack.values[n]
		marker, ok := value.Value.(*executionMarker)
		if value.Kind == object.InvalidKind && ok && (marker.kind == markerLoop || marker.kind == markerRepeat) {
			for j := n; j < len(stack.values); j++ { stack.values[j] = object.Object{} }
			stack.values = stack.values[:n]
			return nil
		}
	}
	return fmt.Errorf("vm: exit is not inside a loop")
}

// operatorStop exits the nearest stopped scope.
func operatorStop(c *ExecutionContext) error {
	stack, err := activeExecutionStack(c, "stop")
	if err != nil { return err }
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
