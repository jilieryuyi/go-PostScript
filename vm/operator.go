package vm

import (
	"fmt"
	"math"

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

func binaryNumeric(context *ExecutionContext, operation func(float64, float64) float64, integerSafe bool) error {
	right, err := context.OperandStack.Peek(0)
	if err != nil { return err }
	left, err := context.OperandStack.Peek(1)
	if err != nil { return err }
	l, lok := numeric(left)
	r, rok := numeric(right)
	if !lok || !rok { return fmt.Errorf("vm: numeric operator requires integer or real operands") }
	result := operation(l, r)
	if math.IsInf(result, 0) || math.IsNaN(result) { return fmt.Errorf("vm: numeric result is not finite") }
	if integerSafe && left.Kind == object.IntegerKind && right.Kind == object.IntegerKind && result >= math.MinInt64 && result <= math.MaxInt64 && math.Trunc(result) == result {
		if result < math.MaxInt64 && result > math.MinInt64 {
			_, _ = context.OperandStack.Pop()
			_, _ = context.OperandStack.Pop()
			return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(result)})
		}
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	return context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}

func operatorAdd(c *ExecutionContext) error { return binaryNumeric(c, func(a,b float64) float64 { return a+b }, true) }
func operatorSub(c *ExecutionContext) error { return binaryNumeric(c, func(a,b float64) float64 { return a-b }, true) }
func operatorMul(c *ExecutionContext) error { return binaryNumeric(c, func(a,b float64) float64 { return a*b }, true) }
func operatorDiv(c *ExecutionContext) error {
	right, err := c.OperandStack.Peek(0)
	if err != nil { return err }
	r, ok := numeric(right)
	if !ok { return fmt.Errorf("vm: div requires integer or real operands") }
	if r == 0 { return fmt.Errorf("vm: division by zero") }
	return binaryNumeric(c, func(a,b float64) float64 { return a/b }, false)
}
