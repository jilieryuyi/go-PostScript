package vm

import (
	"fmt"
	"math"
	"math/big"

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
