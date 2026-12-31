package vm

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/jilieryuyi/go-PostScript/filters"
	"github.com/jilieryuyi/go-PostScript/lexer"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

// operatorPanicError marks a panic recovered at the operator boundary. Execute
// uses this distinction to roll back panic-local operand mutations without
// discarding operands deliberately preserved by ordinary operator errors.
type operatorPanicError struct {
	name            string
	value           any
	operandStack    *OperandStack
	operandValues   []object.Object
	stepsAtDispatch uint64
	stepsAtPanic    uint64
}

func (e *operatorPanicError) Error() string {
	return fmt.Sprintf("vm: operator %q panicked: %v", e.name, e.value)
}

// OperatorFunc executes one built-in or user-registered operator.
type OperatorFunc func(*ExecutionContext) error

// OperatorRegistry maps executable operator names to implementations.
// Its methods are safe for concurrent registration, lookup, enumeration, and execution.
type OperatorRegistry struct {
	mu                       sync.RWMutex
	operators                map[string]OperatorFunc
	scopeOperators           map[string]struct{}
}

func NewOperatorRegistry() *OperatorRegistry {
	return &OperatorRegistry{
		operators:      make(map[string]OperatorFunc),
		scopeOperators: make(map[string]struct{}),
	}
}

func (r *OperatorRegistry) Register(name string, operator OperatorFunc) error {
	if r == nil {
		return fmt.Errorf("vm: nil operator registry")
	}
	if name == "" {
		return fmt.Errorf("vm: empty operator name")
	}
	if operator == nil {
		return fmt.Errorf("vm: nil operator implementation for %q", name)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.operators == nil {
		r.operators = make(map[string]OperatorFunc)
	}
	if _, exists := r.operators[name]; exists {
		return fmt.Errorf("vm: operator %q already registered", name)
	}
	r.operators[name] = operator
	return nil
}

// registerScopeOperator registers a core operator whose implementation is
// permitted to make the corresponding one-step dictionary-stack transition.
func (r *OperatorRegistry) registerScopeOperator(name string, operator OperatorFunc) error {
	if err := r.Register(name, operator); err != nil {
		return err
	}
	r.mu.Lock()
	if r.scopeOperators == nil {
		r.scopeOperators = make(map[string]struct{})
	}
	r.scopeOperators[name] = struct{}{}
	r.mu.Unlock()
	return nil
}

func (r *OperatorRegistry) isScopeOperator(name string) bool {
	if r == nil {
		return false
	}
	r.mu.RLock()
	_, ok := r.scopeOperators[name]
	r.mu.RUnlock()
	return ok
}

func (r *OperatorRegistry) Has(name string) bool {
	if r == nil {
		return false
	}
	r.mu.RLock()
	_, ok := r.operators[name]
	r.mu.RUnlock()
	return ok
}

// Names returns registered operator names in deterministic lexical order.
func (r *OperatorRegistry) Names() []string {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	names := make([]string, 0, len(r.operators))
	for name := range r.operators {
		names = append(names, name)
	}
	r.mu.RUnlock()
	sort.Strings(names)
	return names
}

func (r *OperatorRegistry) Execute(name string, context *ExecutionContext) (err error) {
	if r == nil {
		return fmt.Errorf("vm: nil operator registry")
	}
	if context == nil {
		return fmt.Errorf("vm: nil execution context")
	}
	r.mu.RLock()
	operator, ok := r.operators[name]
	r.mu.RUnlock()
	if !ok {
		return fmt.Errorf("vm: unknown operator %q", name)
	}
	if context.OperandStack == nil {
		return fmt.Errorf("vm: nil operand stack")
	}
	if err := context.Tick(); err != nil {
		return err
	}

	// Never hold the registry lock while invoking extension code: callbacks
	// may register or inspect operators recursively.
	operandStack := context.OperandStack
	stepsAtDispatch := context.steps
	defer func() {
		if recovered := recover(); recovered != nil {
			panicErr := &operatorPanicError{
				name: name, value: recovered, operandStack: operandStack,
				stepsAtDispatch: stepsAtDispatch, stepsAtPanic: context.steps,
			}
			if operandStack != nil {
				panicErr.operandValues = append([]object.Object(nil), operandStack.values...)
			}
			err = panicErr
		}
	}()
	return operator(context)
}

// NewStandardOperatorRegistryWithError creates the core operator set and reports invalid built-in registrations.
func NewStandardOperatorRegistryWithError() (*OperatorRegistry, error) {
	return newStandardOperatorRegistryWithError(NewOperatorRegistry())
}

func newStandardOperatorRegistryWithError(registry *OperatorRegistry) (*OperatorRegistry, error) {
	if registry == nil {
		return nil, fmt.Errorf("vm: nil operator registry")
	}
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
	if err := registry.registerScopeOperator("cleardictstack", operatorClearDictStack); err != nil {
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
	if err := registry.Register("save", operatorSave); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("restore", operatorRestore); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("def", operatorDef); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.registerScopeOperator("begin", operatorBegin); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.registerScopeOperator("end", operatorEnd); err != nil {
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
	if err := registry.Register("for", operatorFor); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("forall", operatorForall); err != nil {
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
	if err := registry.Register("token", operatorToken); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("currentfile", operatorCurrentFile); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("filter", operatorFilter); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("read", operatorRead); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("bytesavailable", operatorBytesAvailable); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("write", operatorWrite); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("closefile", operatorCloseFile); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("status", operatorStatus); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("flushfile", operatorFlushFile); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("readhexstring", operatorReadHexString); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("readstring", operatorReadString); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("writestring", operatorWriteString); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("writehexstring", operatorWriteHexString); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("readline", operatorReadLine); err != nil {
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
	if err := registry.Register("atan", operatorAtan); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("exp", operatorExp); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("rand", operatorRand); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("srand", operatorSRand); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("rrand", operatorRRand); err != nil {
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
	if err := registry.Register("xcheck", operatorXCheck); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("rcheck", operatorRCheck); err != nil {
		return nil, fmt.Errorf("vm: register standard operator: %w", err)
	}
	if err := registry.Register("wcheck", operatorWCheck); err != nil {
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
	if err := registerGraphicsOperators(registry); err != nil {
		return nil, err
	}
	return registry, nil
}

// NewStandardOperatorRegistry creates the core operator set. The checked
// constructor is used internally so invalid built-in definitions cannot be
// silently ignored. A failure indicates a programming error in this fixed set.
func NewStandardOperatorRegistry() *OperatorRegistry {
	return mustStandardOperatorRegistry(NewStandardOperatorRegistryWithError())
}

func mustStandardOperatorRegistry(registry *OperatorRegistry, err error) *OperatorRegistry {
	if err != nil {
		panic(err)
	}
	return registry
}

func operatorDup(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: dup requires an available execution context and operand stack")
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	return context.OperandStack.Push(value)
}

func operatorExch(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: exch requires an available execution context and operand stack")
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	below, err := context.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	_, _ = context.OperandStack.Pop()
	_, _ = context.OperandStack.Pop()
	if err := context.OperandStack.Push(top); err != nil {
		return err
	}
	return context.OperandStack.Push(below)
}

func operatorPop(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: pop requires an available execution context and operand stack")
	}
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
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: count requires an available execution context and operand stack")
	}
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
	if err := array.PutRange(0, pending); err != nil {
		return err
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
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: countexecstack requires an available execution context and operand stack")
	}
	if context.ExecutionStack == nil {
		return fmt.Errorf("vm: execution stack is unavailable")
	}
	depth := len(visibleExecutionStackSnapshot(context.ExecutionStack))
	return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(depth)})
}

// operatorExecStack copies pending execution objects into the supplied array.
// Element zero receives the bottommost visible object and element n-1 the top.
func operatorExecStack(context *ExecutionContext) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: execstack requires an available execution context and operand stack")
	}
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
		return v, ok && !math.IsNaN(v) && !math.IsInf(v, 0)
	default:
		return 0, false
	}
}

func binaryNumeric(context *ExecutionContext, operation string, integerResult bool) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operation)
	}
	right, err := context.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	left, err := context.OperandStack.Peek(1)
	if err != nil {
		return err
	}

	if integerResult && left.Kind == object.IntegerKind && right.Kind == object.IntegerKind {
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		if !lok || !rok {
			return fmt.Errorf("vm: malformed integer operand")
		}
		a, b, result := big.NewInt(l), big.NewInt(r), new(big.Int)
		switch operation {
		case "add":
			result.Add(a, b)
		case "sub":
			result.Sub(a, b)
		case "mul":
			result.Mul(a, b)
		default:
			return fmt.Errorf("vm: unsupported integer operation %q", operation)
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
	if !lok || !rok {
		return postScriptLanguageError(ErrTypeCheck, "vm: numeric operator requires integer or real operands")
	}
	var result float64
	switch operation {
	case "add":
		result = l + r
	case "sub":
		result = l - r
	case "mul":
		result = l * r
	case "div":
		if r == 0 {
			return postScriptLanguageError(ErrUndefinedResult, "vm: division by zero")
		}
		result = l / r
	default:
		return fmt.Errorf("vm: unsupported numeric operation %q", operation)
	}
	if math.IsInf(result, 0) {
		return postScriptLanguageError(ErrRangeCheck, "vm: numeric result out of range")
	}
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
	if err != nil {
		return err
	}
	r, ok := numeric(right)
	if !ok {
		return postScriptLanguageError(ErrTypeCheck, "vm: div requires integer or real operands")
	}
	if r == 0 {
		return postScriptLanguageError(ErrUndefinedResult, "vm: division by zero")
	}
	return binaryNumeric(c, "div", false)
}

// operatorDict creates a dictionary with the requested maximum entry count.
// operatorSave creates a save token for rendering-oriented PostScript programs.
// The interpreter tracks token validity, but does not yet snapshot and reclaim
// VM allocations; dictionary mutations therefore remain visible after restore.
func operatorSave(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: save requires an available execution context and operand stack")
	}
	if c.saveState == nil {
		c.saveState = &saveStateManager{}
	}
	token := &saveToken{manager: c.saveState}
	value := object.Object{Kind: object.SaveKind, Value: token}
	if err := c.OperandStack.Push(value); err != nil {
		return err
	}
	c.saveState.mu.Lock()
	c.saveState.tokens = append(c.saveState.tokens, token)
	c.saveState.mu.Unlock()
	return nil
}

// operatorRestore consumes a live save token. It invalidates that token and
// every newer token, matching PostScript's nested save-point lifetime rules.
// VM heap/dictionary rollback is intentionally not claimed yet.
func operatorRestore(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: restore requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	token, ok := value.Value.(*saveToken)
	if value.Kind != object.SaveKind || !ok || token == nil || token.manager == nil || c.saveState != token.manager {
		return fmt.Errorf("%w: restore requires a live save object", ErrInvalidRestore)
	}
	manager := token.manager
	manager.mu.Lock()
	defer manager.mu.Unlock()
	index := -1
	for i, candidate := range manager.tokens {
		if candidate == token {
			index = i
			break
		}
	}
	if index < 0 {
		return fmt.Errorf("%w: save object is no longer valid", ErrInvalidRestore)
	}
	_, _ = c.OperandStack.Pop()
	for i := index; i < len(manager.tokens); i++ {
		manager.tokens[i] = nil
	}
	manager.tokens = manager.tokens[:index]
	return nil
}

func operatorDict(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: dict requires an available execution context and operand stack")
	}
	size, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	n, ok := size.Value.(int64)
	if size.Kind != object.IntegerKind || !ok || n < 0 || n > int64(^uint(0)>>1) {
		return fmt.Errorf("vm: dict requires a non-negative integer capacity")
	}
	dictionary, err := object.NewDictionary(int(n))
	if err != nil {
		return err
	}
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
	if err != nil {
		return err
	}
	name, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if name.Kind != object.LiteralNameKind {
		return fmt.Errorf("vm: def requires a literal name key")
	}
	if _, ok := name.Value.(string); !ok {
		return fmt.Errorf("vm: def name has malformed payload %T", name.Value)
	}
	dictionary, err := c.DictionaryStack.Current()
	if err != nil {
		return err
	}
	if err := dictionary.Put(name, value); err != nil {
		return err
	}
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
	if err != nil {
		return err
	}
	if value.Kind != object.DictionaryKind {
		return fmt.Errorf("vm: begin requires a dictionary")
	}
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil {
		return fmt.Errorf("vm: begin received malformed dictionary object")
	}
	if access := dictionary.Access(); access == object.ExecuteOnly || access == object.NoAccess {
		return fmt.Errorf("vm: begin requires a readable dictionary")
	}
	if err := c.DictionaryStack.Push(dictionary); err != nil {
		return err
	}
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
	if err != nil {
		return err
	}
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
	key, err = normalizeRuntimeDictionaryKey(key)
	if err != nil {
		return err
	}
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
	if err != nil {
		return err
	}
	key, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	key, err = normalizeRuntimeDictionaryKey(key)
	if err != nil {
		return err
	}
	dictionary, found, err := c.DictionaryStack.Find(key)
	if err != nil {
		return err
	}
	if !found {
		dictionary, err = c.DictionaryStack.Current()
		if err != nil {
			return err
		}
	}
	if err := dictionary.Put(key, value); err != nil {
		return err
	}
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
	key, err = normalizeRuntimeDictionaryKey(key)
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
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: exec requires an available execution context and operand stack")
	}
	if c.ExecutionStack == nil {
		return fmt.Errorf("vm: exec requires an active interpreter")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	// Reject malformed array representations before attempting to schedule
	// work or consuming the operand. In particular, a nil backing payload and
	// nil inline Children are not an empty array.
	if value.Kind == object.ArrayKind {
		if value.Value == nil && value.Children == nil {
			return fmt.Errorf("vm: exec array has no valid contents")
		}
		if value.Value != nil {
			if _, ok := value.Value.(*object.Array); !ok {
				return fmt.Errorf("vm: exec array has malformed contents %T", value.Value)
			}
		}
	}
	if value.Kind == object.StringKind {
		source, err := executableStringBytes(value, "exec")
		if err != nil {
			return err
		}
		parsed, err := parser.ParseSource(source)
		if err != nil {
			return fmt.Errorf("vm: exec string parse: %w", err)
		}
		program, err := object.Convert(parsed)
		if err != nil {
			return fmt.Errorf("vm: exec string conversion: %w", err)
		}
		if len(program.Objects) > c.ExecutionStack.limit-c.ExecutionStack.Len() {
			return ErrStackOverflow
		}
		if err := pushExecutionObjects(c.ExecutionStack, program.Objects); err != nil {
			return err
		}
		_, _ = c.OperandStack.Pop()
		return nil
	}
	if err := scheduleExecObject(c.ExecutionStack, value); err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	return nil
}

func executableStringBytes(value object.Object, operator string) ([]byte, error) {
	if value.Kind != object.StringKind {
		return nil, fmt.Errorf("vm: %s requires a string", operator)
	}
	switch str := value.Value.(type) {
	case *object.String:
		if str == nil {
			return nil, fmt.Errorf("vm: %s has nil string payload", operator)
		}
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
		n, ok := value.Value.(int64)
		if !ok {
			return "", fmt.Errorf("vm: cvs has malformed integer payload %T", value.Value)
		}
		return strconv.FormatInt(n, 10), nil
	case object.RealKind:
		n, ok := value.Value.(float64)
		if !ok {
			return "", fmt.Errorf("vm: cvs has malformed real payload %T", value.Value)
		}
		if math.IsNaN(n) {
			return "NaN", nil
		}
		if math.IsInf(n, 1) {
			return "Infinity", nil
		}
		if math.IsInf(n, -1) {
			return "-Infinity", nil
		}
		return strconv.FormatFloat(n, 'g', -1, 64), nil
	case object.BooleanKind:
		n, ok := value.Value.(bool)
		if !ok {
			return "", fmt.Errorf("vm: cvs has malformed boolean payload %T", value.Value)
		}
		return strconv.FormatBool(n), nil
	case object.NameKind, object.ImmediateNameKind:
		n, ok := value.Value.(string)
		if !ok {
			return "", fmt.Errorf("vm: cvs has malformed name payload %T", value.Value)
		}
		return n, nil
	case object.LiteralNameKind:
		n, ok := value.Value.(string)
		if !ok {
			return "", fmt.Errorf("vm: cvs has malformed literal-name payload %T", value.Value)
		}
		return "/" + n, nil
	case object.StringKind:
		return stringOperand(value, "cvs")
	default:
		return "", fmt.Errorf("vm: cvs does not support object kind %s", value.Kind)
	}
}

func writeStringBuffer(buffer *object.String, text string, operator string) (*object.String, error) {
	if buffer == nil {
		return nil, fmt.Errorf("vm: %s has nil string buffer", operator)
	}
	if buffer.Access() != object.ReadWrite {
		return nil, fmt.Errorf("vm: %s requires a writable string buffer", operator)
	}
	if len(text) > buffer.Len() {
		return nil, fmt.Errorf("vm: %s buffer too small: need %d bytes, have %d", operator, len(text), buffer.Len())
	}
	for n := 0; n < len(text); n++ {
		if err := buffer.Put(n, text[n]); err != nil {
			return nil, err
		}
	}
	return buffer.Slice(0, len(text))
}

func operatorCVS(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvs requires an available execution context and operand stack")
	}
	bufferValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	objectValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if bufferValue.Kind != object.StringKind {
		return fmt.Errorf("vm: cvs requires a string buffer")
	}
	buffer, ok := bufferValue.Value.(*object.String)
	if !ok || buffer == nil {
		return fmt.Errorf("vm: cvs requires a runtime string buffer")
	}
	text, err := formatCVSObject(objectValue)
	if err != nil {
		return err
	}
	result, err := writeStringBuffer(buffer, text, "cvs")
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.StringKind, Value: result})
}

func operatorCVRS(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvrs requires an available execution context and operand stack")
	}
	bufferValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	radixValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	numberValue, err := c.OperandStack.Peek(2)
	if err != nil {
		return err
	}
	if bufferValue.Kind != object.StringKind {
		return fmt.Errorf("vm: cvrs requires a string buffer")
	}
	buffer, ok := bufferValue.Value.(*object.String)
	if !ok || buffer == nil {
		return fmt.Errorf("vm: cvrs requires a runtime string buffer")
	}
	radix, err := integerOperand(radixValue, "cvrs")
	if err != nil {
		return err
	}
	if radix < 2 || radix > 36 {
		return fmt.Errorf("vm: cvrs radix %d outside [2,36]", radix)
	}
	if numberValue.Kind != object.IntegerKind {
		return fmt.Errorf("vm: cvrs currently requires an integer number")
	}
	number, err := integerOperand(numberValue, "cvrs")
	if err != nil {
		return err
	}
	text := strconv.FormatInt(number, int(radix))
	result, err := writeStringBuffer(buffer, text, "cvrs")
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.StringKind, Value: result})
}

// bindChildren returns a bound copy of a composite object's children. Only
// executable names resolving to operator objects are replaced.
type pendingArrayBind struct {
	array    *object.Array
	children []object.Object
}

func bindChildren(c *ExecutionContext, children []object.Object) ([]object.Object, error) {
	return bindChildrenWithRootIdentity(c, children, nil)
}

func bindChildrenWithRootIdentity(c *ExecutionContext, children []object.Object, rootIdentity *object.Identity) ([]object.Object, error) {
	active := make(map[any]bool)
	if rootIdentity != nil {
		active[rootIdentity] = true
	}
	pending := make([]pendingArrayBind, 0)
	bound, err := bindChildrenWithActivePath(c, children, active, &pending)
	if err != nil {
		return nil, err
	}
	// Commit reference-backed array updates only after every nested object has
	// been validated and transformed. A later access/cycle error therefore
	// cannot leave earlier arrays partially bound.
	for _, update := range pending {
		if err := update.array.PutRange(0, update.children); err != nil {
			return nil, err
		}
	}
	return bound, nil
}

// bindChildrenWithActivePath tracks only the current recursion path. This
// rejects cyclic composite graphs while still allowing the same acyclic
// composite object to be referenced from multiple procedure branches.
func bindChildrenWithActivePath(c *ExecutionContext, children []object.Object, active map[any]bool, pending *[]pendingArrayBind) ([]object.Object, error) {
	if c == nil || c.DictionaryStack == nil {
		return nil, fmt.Errorf("vm: bind requires an available execution context and dictionary stack")
	}
	if len(children) > 0 {
		identity := &children[0]
		if active[identity] {
			return nil, fmt.Errorf("vm: bind encountered a cyclic executable composite")
		}
		active[identity] = true
		defer delete(active, identity)
	}
	bound := append([]object.Object(nil), children...)
	for n := range bound {
		child := bound[n]
		switch child.Kind {
		case object.NameKind:
			if !child.Executable {
				continue
			}
			name, ok := child.Value.(string)
			if !ok {
				return nil, fmt.Errorf("vm: bind encountered malformed executable name %T", child.Value)
			}
			key := object.Object{Kind: object.LiteralNameKind, Value: name}
			resolved, found, err := c.DictionaryStack.Lookup(key)
			if err != nil {
				return nil, err
			}
			if found && resolved.Kind == object.OperatorKind {
				bound[n] = resolved
			}
		case object.ProcedureKind:
			if child.Identity != nil && child.Children == nil {
				return nil, fmt.Errorf("vm: bind encountered procedure without valid contents")
			}
			if err := requireProcedureWritable(child, "bind"); err != nil {
				return nil, err
			}
			if child.Identity != nil {
				if active[child.Identity] {
					return nil, fmt.Errorf("vm: bind encountered a cyclic executable composite")
				}
				active[child.Identity] = true
			}
			nested, err := bindChildrenWithActivePath(c, child.Children, active, pending)
			if child.Identity != nil {
				delete(active, child.Identity)
			}
			if err != nil {
				return nil, err
			}
			child.Children = nested
			bound[n] = child
		case object.ArrayKind:
			if !child.Executable {
				continue
			}
			if array, ok := child.Value.(*object.Array); ok {
				if array == nil {
					return nil, fmt.Errorf("vm: bind encountered nil reference-backed array")
				}
				if active[array] {
					return nil, fmt.Errorf("vm: bind encountered a cyclic executable composite")
				}
				if array.Access() != object.ReadWrite {
					return nil, fmt.Errorf("vm: bind requires writable executable array")
				}
				active[array] = true
				values, err := array.ExecutableValues()
				if err != nil {
					delete(active, array)
					return nil, err
				}
				nested, err := bindChildrenWithActivePath(c, values, active, pending)
				delete(active, array)
				if err != nil {
					return nil, err
				}
				*pending = append(*pending, pendingArrayBind{array: array, children: nested})
				bound[n] = child
				continue
			}
			if child.Value != nil {
				return nil, fmt.Errorf("vm: bind encountered malformed array payload %T", child.Value)
			}
			nested, err := bindChildrenWithActivePath(c, child.Children, active, pending)
			if err != nil {
				return nil, err
			}
			child.Children = nested
			bound[n] = child
		}
	}
	return bound, nil
}

// operatorBind binds executable operator names in a procedure, including
// nested procedures, while leaving literal and non-operator names untouched.
func operatorBind(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil || c.DictionaryStack == nil {
		return fmt.Errorf("vm: bind requires available operand and dictionary stacks")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if err := requireProcedureWritable(procedure, "bind"); err != nil {
		return err
	}
	bound, err := bindChildrenWithRootIdentity(c, procedure.Children, procedure.Identity)
	if err != nil {
		return err
	}
	procedure.Children = bound
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(procedure)
}

// requireProcedure validates a procedure operand without consuming it.
func requireProcedure(value object.Object, operator string) error {
	if value.Kind != object.ProcedureKind {
		return fmt.Errorf("vm: %s requires a procedure", operator)
	}
	if value.Identity != nil && value.Children == nil {
		return fmt.Errorf("vm: %s procedure has no valid contents", operator)
	}
	return nil
}

func procedureAccess(value object.Object) object.Access {
	if value.Identity == nil {
		return object.ReadWrite
	}
	return value.Identity.Access()
}

func requireProcedureReadable(value object.Object, operator string) error {
	if err := requireProcedure(value, operator); err != nil {
		return err
	}
	access := procedureAccess(value)
	if access == object.ExecuteOnly || access == object.NoAccess {
		return fmt.Errorf("vm: %s procedure is not readable", operator)
	}
	return nil
}

func requireProcedureWritable(value object.Object, operator string) error {
	if err := requireProcedure(value, operator); err != nil {
		return err
	}
	if procedureAccess(value) != object.ReadWrite {
		return fmt.Errorf("vm: %s procedure is not writable", operator)
	}
	return nil
}

func requireProcedureExecutable(value object.Object, operator string) error {
	if err := requireProcedure(value, operator); err != nil {
		return err
	}
	if procedureAccess(value) == object.NoAccess {
		return fmt.Errorf("vm: %s procedure is not executable", operator)
	}
	return nil
}

func activeExecutionStack(c *ExecutionContext, operator string) (*ExecutionStack, error) {
	if c == nil {
		return nil, fmt.Errorf("vm: %s requires an execution context", operator)
	}
	if c.ExecutionStack == nil {
		return nil, fmt.Errorf("vm: %s requires an active interpreter", operator)
	}
	return c.ExecutionStack, nil
}

// operatorIf executes its procedure when the boolean operand is true.
func operatorIf(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: if requires an available execution context and operand stack")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	condition, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(procedure, "if"); err != nil {
		return err
	}
	if condition.Kind != object.BooleanKind {
		return fmt.Errorf("vm: if requires a boolean condition")
	}
	value, ok := condition.Value.(bool)
	if !ok {
		return fmt.Errorf("vm: if condition has malformed payload %T", condition.Value)
	}
	stack, err := activeExecutionStack(c, "if")
	if err != nil {
		return err
	}
	if value && len(procedure.Children) > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if value {
		return pushExecutionObjects(stack, procedure.Children)
	}
	return nil
}

// operatorIfElse executes one of two procedures based on a boolean operand.
func operatorIfElse(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: ifelse requires an available execution context and operand stack")
	}
	falseProcedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	trueProcedure, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	condition, err := c.OperandStack.Peek(2)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(falseProcedure, "ifelse"); err != nil {
		return err
	}
	if err := requireProcedureExecutable(trueProcedure, "ifelse"); err != nil {
		return err
	}
	if condition.Kind != object.BooleanKind {
		return fmt.Errorf("vm: ifelse requires a boolean condition")
	}
	value, ok := condition.Value.(bool)
	if !ok {
		return fmt.Errorf("vm: ifelse condition has malformed payload %T", condition.Value)
	}
	stack, err := activeExecutionStack(c, "ifelse")
	if err != nil {
		return err
	}
	selected := falseProcedure
	if value {
		selected = trueProcedure
	}
	if len(selected.Children) > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return pushExecutionObjects(stack, selected.Children)
}

// operatorRepeat schedules a procedure a fixed number of times.
func operatorRepeat(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: repeat requires an available execution context and operand stack")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	count, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(procedure, "repeat"); err != nil {
		return err
	}
	n, ok := count.Value.(int64)
	if count.Kind != object.IntegerKind || !ok || n < 0 {
		return fmt.Errorf("vm: repeat requires a non-negative integer count")
	}
	stack, err := activeExecutionStack(c, "repeat")
	if err != nil {
		return err
	}
	if n > 0 && len(procedure.Children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if n == 0 {
		return nil
	}
	return stack.pushProcedureScope(&executionMarker{kind: markerRepeat, procedure: procedure, remaining: n})
}

// addForNumbers performs PostScript numeric addition without losing integer precision.
func addForNumbers(left, right object.Object) (object.Object, error) {
	if left.Kind == object.IntegerKind && right.Kind == object.IntegerKind {
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		if !lok || !rok {
			return object.Object{}, fmt.Errorf("vm: for received malformed integer")
		}
		sum := new(big.Int).Add(big.NewInt(l), big.NewInt(r))
		if sum.IsInt64() {
			return object.Object{Kind: object.IntegerKind, Value: sum.Int64()}, nil
		}
		real, _ := new(big.Float).SetInt(sum).Float64()
		if math.IsInf(real, 0) || math.IsNaN(real) {
			return object.Object{}, fmt.Errorf("vm: for increment produced a non-finite number")
		}
		return object.Object{Kind: object.RealKind, Value: real}, nil
	}
	l, lok := numeric(left)
	r, rok := numeric(right)
	if !lok || !rok {
		return object.Object{}, fmt.Errorf("vm: for requires integer or real operands")
	}
	sum := l + r
	if math.IsInf(sum, 0) || math.IsNaN(sum) {
		return object.Object{}, fmt.Errorf("vm: for increment produced a non-finite number")
	}
	return object.Object{Kind: object.RealKind, Value: sum}, nil
}

func forValueInRange(current, limit, increment object.Object) (bool, error) {
	step, err := compareNumericOperands(increment, object.Object{Kind: object.IntegerKind, Value: int64(0)})
	if err != nil {
		return false, err
	}
	if step == 0 {
		return false, fmt.Errorf("vm: for requires a non-zero increment")
	}
	order, err := compareNumericOperands(current, limit)
	if err != nil {
		return false, err
	}
	if step > 0 {
		return order <= 0, nil
	}
	return order >= 0, nil
}

func advanceForMarker(context *ExecutionContext, stack *ExecutionStack, marker *executionMarker) error {
	if marker.terminal {
		return nil
	}
	inRange, err := forValueInRange(marker.current, marker.limit, marker.increment)
	if err != nil || !inRange {
		return err
	}
	next, err := addForNumbers(marker.current, marker.increment)
	if err != nil {
		return err
	}
	stalled, err := compareNumericOperands(next, marker.current)
	if err != nil {
		return err
	}
	// Floating-point precision can make a non-zero increment fail to change
	// the value (for example, MinInt64-1 rounds back to MinInt64). Run the
	// current iteration, then let its terminal marker close the loop.
	// Always schedule the next marker together with this iteration's body.
	// If next is out of range, that marker becomes a harmless terminator after
	// the current (final) body has executed.
	if len(marker.procedure.Children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	if err := context.OperandStack.Push(marker.current); err != nil {
		return err
	}
	nextMarker := *marker
	nextMarker.current = next
	nextMarker.terminal = stalled == 0
	return stack.pushProcedureScope(&nextMarker)
}

// operatorFor executes a procedure for each value in an inclusive numeric range.
func operatorFor(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: for requires an available execution context and operand stack")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	limit, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	increment, err := c.OperandStack.Peek(2)
	if err != nil {
		return err
	}
	initial, err := c.OperandStack.Peek(3)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(procedure, "for"); err != nil {
		return err
	}
	for _, value := range []object.Object{initial, increment, limit} {
		if _, ok := numeric(value); !ok {
			return fmt.Errorf("vm: for requires integer or real operands")
		}
	}
	if _, err := compareNumericOperands(initial, limit); err != nil {
		return err
	}
	step, err := compareNumericOperands(increment, object.Object{Kind: object.IntegerKind, Value: int64(0)})
	if err != nil {
		return err
	}
	if step == 0 {
		return fmt.Errorf("vm: for requires a non-zero increment")
	}
	stack, err := activeExecutionStack(c, "for")
	if err != nil {
		return err
	}
	inRange, err := forValueInRange(initial, limit, increment)
	if err != nil {
		return err
	}
	if inRange {
		next, err := addForNumbers(initial, increment)
		if err != nil {
			return err
		}
		stalled, err := compareNumericOperands(next, initial)
		if err != nil {
			return err
		}
		if len(procedure.Children)+1 > stack.limit-stack.Len() {
			return ErrStackOverflow
		}
		marker := &executionMarker{kind: markerFor, procedure: procedure, current: next, increment: increment, limit: limit, terminal: stalled == 0}
		if err := stack.pushProcedureScope(marker); err != nil {
			return err
		}
	}
	for n := 0; n < 4; n++ {
		_, _ = c.OperandStack.Pop()
	}
	if inRange {
		return c.OperandStack.Push(initial)
	}
	return nil
}

// snapshotForallValues captures the iteration sequence before the procedure starts.
func snapshotForallValues(value object.Object) ([]object.Object, int, error) {
	switch value.Kind {
	case object.ArrayKind:
		_, values, err := runtimeArray(value)
		return values, 1, err
	case object.ProcedureKind:
		if err := requireProcedureReadable(value, "forall source"); err != nil {
			return nil, 0, err
		}
		return append([]object.Object(nil), value.Children...), 1, nil
	case object.StringKind:
		str, err := runtimeString(value, "forall")
		if err != nil {
			return nil, 0, err
		}
		bytes, err := str.Bytes()
		if err != nil {
			return nil, 0, err
		}
		values := make([]object.Object, len(bytes))
		for n, value := range bytes {
			values[n] = object.Object{Kind: object.IntegerKind, Value: int64(value)}
		}
		return values, 1, nil
	case object.DictionaryKind:
		dictionary, ok := value.Value.(*object.Dictionary)
		if !ok || dictionary == nil {
			return nil, 0, fmt.Errorf("vm: forall has malformed dictionary payload %T", value.Value)
		}
		if dictionary.Access() == object.ExecuteOnly || dictionary.Access() == object.NoAccess {
			return nil, 0, fmt.Errorf("vm: forall requires a readable dictionary")
		}
		entries := dictionary.Entries()
		values := make([]object.Object, 0, len(entries)*2)
		for _, entry := range entries {
			values = append(values, entry.Key, entry.Value)
		}
		return values, 2, nil
	default:
		return nil, 0, fmt.Errorf("vm: forall requires an array, procedure, string, or dictionary")
	}
}

// advanceForallMarker schedules the next snapshot item(s) and procedure body.
func advanceForallMarker(context *ExecutionContext, stack *ExecutionStack, marker *executionMarker) error {
	if context == nil || context.OperandStack == nil {
		return fmt.Errorf("vm: forall continuation requires an available execution context and operand stack")
	}
	if stack == nil {
		return fmt.Errorf("vm: forall continuation requires an available execution stack")
	}
	if err := validateExecutionMarker(marker); err != nil {
		return fmt.Errorf("vm: invalid forall continuation marker: %w", err)
	}
	count := len(marker.values) / marker.width
	if marker.index >= count {
		return nil
	}
	if marker.width > context.OperandStack.Limit()-context.OperandStack.Len() {
		return ErrStackOverflow
	}
	if len(marker.procedure.Children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	start := marker.index * marker.width
	for n := 0; n < marker.width; n++ {
		if err := context.OperandStack.Push(marker.values[start+n]); err != nil {
			return err
		}
	}
	nextMarker := *marker
	nextMarker.index++
	return stack.pushProcedureScope(&nextMarker)
}

// operatorForall iterates over a detached snapshot of an array, string, or dictionary.
func operatorForall(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: forall requires an available execution context and operand stack")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	composite, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(procedure, "forall"); err != nil {
		return err
	}
	values, width, err := snapshotForallValues(composite)
	if err != nil {
		return err
	}
	stack, err := activeExecutionStack(c, "forall")
	if err != nil {
		return err
	}
	if len(values) > 0 {
		availableOperands := c.OperandStack.Limit() - (c.OperandStack.Len() - 2)
		if width > availableOperands {
			return ErrStackOverflow
		}
		if len(procedure.Children)+1 > stack.limit-stack.Len() {
			return ErrStackOverflow
		}
		marker := &executionMarker{
			kind:      markerForall,
			procedure: procedure,
			values:    values,
			index:     1,
			width:     width,
		}
		if err := stack.pushProcedureScope(marker); err != nil {
			return err
		}
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if len(values) > 0 {
		for n := 0; n < width; n++ {
			if err := c.OperandStack.Push(values[n]); err != nil {
				return err
			}
		}
	}
	return nil
}

// operatorLoop schedules a procedure until exit or the execution budget is exhausted.
func operatorLoop(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: loop requires an available execution context and operand stack")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(procedure, "loop"); err != nil {
		return err
	}
	stack, err := activeExecutionStack(c, "loop")
	if err != nil {
		return err
	}
	if len(procedure.Children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	return stack.pushProcedureScope(&executionMarker{kind: markerLoop, procedure: procedure})
}

// operatorExit discards pending work through the nearest repeat/loop scope.
func operatorExit(c *ExecutionContext) error {
	stack, err := activeExecutionStack(c, "exit")
	if err != nil {
		return err
	}
	if _, removed := stack.removeNearestMarker(markerLoop, markerRepeat, markerFor, markerForall); !removed {
		return postScriptLanguageError(ErrInvalidExit, "vm: exit is not inside a loop")
	}
	return nil
}

// operatorStop exits the nearest stopped scope.
func operatorStop(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: stop requires an available execution context and operand stack")
	}
	stack, err := activeExecutionStack(c, "stop")
	if err != nil {
		return err
	}
	// Validate the control scope before checking result capacity. Outside a
	// stopped scope, stop is an invalid control transfer regardless of whether
	// the operand stack could accept its normal boolean result.
	if !stack.hasMarker(markerStopped) {
		return postScriptLanguageError(ErrInvalidExit, "vm: stop is not inside stopped")
	}
	if c.OperandStack.Len() >= c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	if !stack.removeThroughMarker(markerStopped) {
		return fmt.Errorf("vm: stop is not inside stopped")
	}
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}

// operatorStopped executes a procedure and reports whether stop interrupted it.
func operatorStopped(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: stopped requires an available execution context and operand stack")
	}
	procedure, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if err := requireProcedureExecutable(procedure, "stopped"); err != nil {
		return err
	}
	stack, err := activeExecutionStack(c, "stopped")
	if err != nil {
		return err
	}
	if len(procedure.Children)+1 > stack.limit-stack.Len() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	return stack.pushProcedureScope(&executionMarker{kind: markerStopped, procedure: procedure})
}

// runtimeArray returns an array's current contents and its backing representation.
func runtimeArray(value object.Object) (*object.Array, []object.Object, error) {
	if value.Kind == object.ProcedureKind {
		if err := requireProcedureReadable(value, "array operation"); err != nil {
			return nil, nil, err
		}
		return nil, append([]object.Object(nil), value.Children...), nil
	}
	if value.Kind != object.ArrayKind {
		return nil, nil, fmt.Errorf("vm: expected array, got %s", value.Kind)
	}
	if array, ok := value.Value.(*object.Array); ok {
		if array == nil {
			return nil, nil, fmt.Errorf("vm: nil array payload")
		}
		values, err := array.Values()
		return array, values, err
	}
	if value.Children != nil || value.Value == nil {
		return nil, append([]object.Object(nil), value.Children...), nil
	}
	return nil, nil, fmt.Errorf("vm: array has malformed payload %T", value.Value)
}

func integerOperand(value object.Object, operator string) (int64, error) {
	if value.Kind != object.IntegerKind {
		return 0, fmt.Errorf("vm: %s requires an integer", operator)
	}
	n, ok := value.Value.(int64)
	if !ok {
		return 0, fmt.Errorf("vm: %s has malformed integer payload %T", operator, value.Value)
	}
	return n, nil
}

func arrayLength(value object.Object) (int, error) {
	if value.Kind == object.ProcedureKind {
		// A procedure's element count is public metadata, just like an
		// ordinary array's length; inspecting its elements still requires
		// readable access through the normal procedure access checks.
		if err := requireProcedure(value, "length"); err != nil {
			return 0, err
		}
		return len(value.Children), nil
	}
	switch value.Kind {
	case object.DictionaryKind:
		dictionary, ok := value.Value.(*object.Dictionary)
		if !ok || dictionary == nil {
			return 0, fmt.Errorf("vm: dictionary has malformed payload %T", value.Value)
		}
		// Dictionary length is public metadata, not an entry lookup. Keep it
		// available regardless of the dictionary's content access attribute.
		return dictionary.Len(), nil
	case object.ArrayKind:
		if array, ok := value.Value.(*object.Array); ok {
			if array == nil {
				return 0, fmt.Errorf("vm: nil array payload")
			}
			return array.Len(), nil
		}
		if value.Children != nil || value.Value == nil {
			return len(value.Children), nil
		}
		return 0, fmt.Errorf("vm: array has malformed payload %T", value.Value)
	case object.StringKind:
		str, ok := value.Value.(*object.String)
		if !ok || str == nil {
			return 0, fmt.Errorf("vm: string has malformed payload %T", value.Value)
		}
		return str.Len(), nil
	default:
		return 0, fmt.Errorf("vm: length is not defined for %s", value.Kind)
	}
}

func operatorArray(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: array requires an available execution context and operand stack")
	}
	top, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	n, err := integerOperand(top, "array")
	if err != nil {
		return err
	}
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1)) {
		return fmt.Errorf("vm: array length %d is invalid", n)
	}
	array, err := object.NewArray(int(n))
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
}

func operatorLength(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: length requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	n, err := arrayLength(value)
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(n)})
}

func operatorMaxLength(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: maxlength requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if value.Kind != object.DictionaryKind {
		return fmt.Errorf("vm: maxlength requires a dictionary")
	}
	dictionary, ok := value.Value.(*object.Dictionary)
	if !ok || dictionary == nil {
		return fmt.Errorf("vm: maxlength has malformed dictionary payload %T", value.Value)
	}
	// Capacity is public dictionary metadata and does not expose entries.
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(dictionary.Capacity())})
}

func operatorKnown(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: known requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	container, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if container.Kind != object.DictionaryKind {
		return fmt.Errorf("vm: known requires a dictionary")
	}
	dictionary, ok := container.Value.(*object.Dictionary)
	if !ok || dictionary == nil {
		return fmt.Errorf("vm: known has malformed dictionary payload %T", container.Value)
	}
	key, err = normalizeRuntimeDictionaryKey(key)
	if err != nil {
		return err
	}
	_, found, err := dictionary.Get(key)
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: found})
}

func operatorUndef(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: undef requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	container, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if container.Kind != object.DictionaryKind {
		return fmt.Errorf("vm: undef requires a dictionary")
	}
	dictionary, ok := container.Value.(*object.Dictionary)
	if !ok || dictionary == nil {
		return fmt.Errorf("vm: undef has malformed dictionary payload %T", container.Value)
	}
	key, err = normalizeRuntimeDictionaryKey(key)
	if err != nil {
		return err
	}
	if _, _, err := dictionary.Delete(key); err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

// normalizeRuntimeDictionaryKey converts a PostScript string object into the
// literal-name key representation used by Dictionary. String keys are names
// by value; reading the bytes enforces the string's access attributes.
func normalizeRuntimeDictionaryKey(key object.Object) (object.Object, error) {
	if key.Kind != object.StringKind {
		return key, nil
	}
	switch value := key.Value.(type) {
	case *object.String:
		if value == nil {
			return key, fmt.Errorf("vm: dictionary string key has nil payload")
		}
		text, err := value.Text()
		if err != nil {
			return key, fmt.Errorf("vm: dictionary string key: %w", err)
		}
		return object.Object{Kind: object.LiteralNameKind, Value: text}, nil
	case string:
		return object.Object{Kind: object.LiteralNameKind, Value: value}, nil
	default:
		return key, nil
	}
}

func operatorGet(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: get requires an available execution context and operand stack")
	}
	key, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	container, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	var result object.Object
	switch container.Kind {
	case object.DictionaryKind:
		dictionary, ok := container.Value.(*object.Dictionary)
		if !ok || dictionary == nil {
			return fmt.Errorf("vm: get has malformed dictionary payload %T", container.Value)
		}
		key, err = normalizeRuntimeDictionaryKey(key)
		if err != nil {
			return err
		}
		var found bool
		result, found, err = dictionary.Get(key)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("vm: get key not found: %v", key.Value)
		}
	case object.ArrayKind, object.ProcedureKind, object.StringKind:
		index, indexErr := integerOperand(key, "get")
		if indexErr != nil {
			return indexErr
		}
		if index < 0 || uint64(index) > uint64(int(^uint(0)>>1)) {
			return fmt.Errorf("vm: get index %d out of range", index)
		}
		if container.Kind == object.ArrayKind || container.Kind == object.ProcedureKind {
			if container.Kind == object.ProcedureKind {
				if err := requireProcedureReadable(container, "get"); err != nil {
					return err
				}
			}
			array, values, arrayErr := runtimeArray(container)
			if arrayErr != nil {
				return arrayErr
			}
			if int(index) >= len(values) {
				return fmt.Errorf("vm: get index %d out of range [0,%d)", index, len(values))
			}
			if array != nil {
				result, err = array.Get(int(index))
				if err != nil {
					return err
				}
			} else {
				result = values[int(index)]
			}
		} else {
			str, ok := container.Value.(*object.String)
			if !ok || str == nil {
				return fmt.Errorf("vm: get has malformed string payload %T", container.Value)
			}
			ch, stringErr := str.Get(int(index))
			if stringErr != nil {
				return stringErr
			}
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
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: put requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	key, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	container, err := c.OperandStack.Peek(2)
	if err != nil {
		return err
	}
	switch container.Kind {
	case object.DictionaryKind:
		dictionary, ok := container.Value.(*object.Dictionary)
		if !ok || dictionary == nil {
			return fmt.Errorf("vm: put has malformed dictionary payload %T", container.Value)
		}
		key, err = normalizeRuntimeDictionaryKey(key)
		if err != nil {
			return err
		}
		if err := dictionary.Put(key, value); err != nil {
			return err
		}
	case object.ArrayKind, object.ProcedureKind, object.StringKind:
		index, indexErr := integerOperand(key, "put")
		if indexErr != nil {
			return indexErr
		}
		if index < 0 || uint64(index) > uint64(int(^uint(0)>>1)) {
			return fmt.Errorf("vm: put index %d out of range", index)
		}
		if container.Kind == object.ArrayKind || container.Kind == object.ProcedureKind {
			if container.Kind == object.ProcedureKind {
				if err := requireProcedureWritable(container, "put"); err != nil {
					return err
				}
			}
			array, values, arrayErr := runtimeArray(container)
			if arrayErr != nil {
				return arrayErr
			}
			if int(index) >= len(values) {
				return fmt.Errorf("vm: put index %d out of range [0,%d)", index, len(values))
			}
			if array != nil {
				if err := array.Put(int(index), value); err != nil {
					return err
				}
			} else {
				container.Children[int(index)] = value
				c.OperandStack.values[c.OperandStack.Len()-3] = container
			}
		} else {
			str, ok := container.Value.(*object.String)
			if !ok || str == nil {
				return fmt.Errorf("vm: put has malformed string payload %T", container.Value)
			}
			ch, err := integerOperand(value, "string put")
			if err != nil {
				return err
			}
			if ch < 0 || ch > 255 {
				return fmt.Errorf("vm: put string byte %d is outside [0,255]", ch)
			}
			if err := str.Put(int(index), byte(ch)); err != nil {
				return err
			}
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
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: aload requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	array, values, err := runtimeArray(value)
	if err != nil {
		return err
	}
	if array != nil {
		values, err = array.Values()
		if err != nil {
			return err
		}
	}
	if len(values) > c.OperandStack.Limit()-c.OperandStack.Len() {
		return ErrStackOverflow
	}
	_, _ = c.OperandStack.Pop()
	for _, item := range values {
		if err := c.OperandStack.Push(normalizeRuntimeObject(item)); err != nil {
			return err
		}
	}
	return c.OperandStack.Push(value)
}

func operatorAstore(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: astore requires an available execution context and operand stack")
	}
	arrayValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if arrayValue.Kind == object.ProcedureKind {
		if err := requireProcedureWritable(arrayValue, "astore"); err != nil {
			return err
		}
	}
	// Check a managed array's destination permission before runtimeArray
	// snapshots its contents. astore needs the length, not read access to the
	// elements, and a write-only destination must fail without probing data.
	if arrayValue.Kind == object.ArrayKind {
		if destination, ok := arrayValue.Value.(*object.Array); ok && destination != nil && destination.Access() != object.ReadWrite {
			return fmt.Errorf("vm: astore destination array is not writable")
		}
	}
	array, values, err := runtimeArray(arrayValue)
	if err != nil {
		return err
	}
	n := len(values)
	if c.OperandStack.Len() < n+1 {
		return ErrStackUnderflow
	}
	items := make([]object.Object, n)
	for i := 0; i < n; i++ {
		items[n-1-i], _ = c.OperandStack.Peek(i + 1)
	}
	if array != nil {
		if array.Access() != object.ReadWrite {
			return fmt.Errorf("vm: astore destination array is not writable")
		}
		if err := array.PutRange(0, items); err != nil {
			return err
		}
	} else {
		if arrayValue.Kind == object.ProcedureKind {
			if err := requireProcedureWritable(arrayValue, "astore"); err != nil {
				return err
			}
		}
		copy(arrayValue.Children, items)
		c.OperandStack.values[c.OperandStack.Len()-1] = arrayValue
	}
	for i := 0; i < n+1; i++ {
		_, _ = c.OperandStack.Pop()
	}
	return c.OperandStack.Push(arrayValue)
}

func operatorCopy(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: copy requires an available execution context and operand stack")
	}
	top, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if top.Kind == object.IntegerKind {
		n, err := integerOperand(top, "copy")
		if err != nil {
			return err
		}
		if n < 0 || uint64(n) > uint64(c.OperandStack.Len()-1) {
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: copy: rangecheck: count %d exceeds available operands", n))
		}
		if n > 0 && n-1 > int64(c.OperandStack.Limit()-c.OperandStack.Len()) {
			return ErrStackOverflow
		}
		start := c.OperandStack.Len() - 1 - int(n)
		items := append([]object.Object(nil), c.OperandStack.values[start:start+int(n)]...)
		_, _ = c.OperandStack.Pop()
		for _, item := range items {
			if err := c.OperandStack.Push(normalizeRuntimeObject(item)); err != nil {
				return err
			}
		}
		return nil
	}
	sourceValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if top.Kind == object.DictionaryKind || sourceValue.Kind == object.DictionaryKind {
		if top.Kind != object.DictionaryKind || sourceValue.Kind != object.DictionaryKind {
			return fmt.Errorf("vm: dictionary copy requires dictionary source and destination")
		}
		destinationDictionary, ok := top.Value.(*object.Dictionary)
		if !ok || destinationDictionary == nil {
			return fmt.Errorf("vm: copy has malformed destination dictionary payload %T", top.Value)
		}
		sourceDictionary, ok := sourceValue.Value.(*object.Dictionary)
		if !ok || sourceDictionary == nil {
			return fmt.Errorf("vm: copy has malformed source dictionary payload %T", sourceValue.Value)
		}
		if err := destinationDictionary.CopyFrom(sourceDictionary); err != nil {
			return err
		}
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		return c.OperandStack.Push(top)
	}
	if top.Kind == object.StringKind || sourceValue.Kind == object.StringKind {
		if top.Kind != object.StringKind || sourceValue.Kind != object.StringKind {
			return fmt.Errorf("vm: string copy requires string source and destination")
		}
		destinationString, err := runtimeString(top, "copy destination")
		if err != nil {
			return err
		}
		// Reject a non-writable destination before attempting to read the
		// source, matching the access-check precedence of array copy.
		if destinationString.Access() != object.ReadWrite {
			return fmt.Errorf("vm: copy destination string is not writable")
		}
		sourceString, err := runtimeString(sourceValue, "copy source")
		if err != nil {
			return err
		}
		sourceBytes, err := sourceString.Bytes()
		if err != nil {
			return err
		}
		if len(sourceBytes) > destinationString.Len() {
			return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: copy: rangecheck: source string length %d exceeds destination length %d", len(sourceBytes), destinationString.Len()))
		}
		// Bytes returns a detached snapshot, making overlapping string views safe.
		if err := destinationString.PutRange(0, sourceBytes); err != nil {
			return err
		}
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		return c.OperandStack.Push(top)
	}
	if top.Kind == object.ProcedureKind {
		if err := requireProcedureWritable(top, "copy"); err != nil {
			return err
		}
	}
	if top.Kind == object.ArrayKind {
		if destinationArray, ok := top.Value.(*object.Array); ok && destinationArray != nil && destinationArray.Access() != object.ReadWrite {
			return fmt.Errorf("vm: copy destination array is not writable")
		}
	}
	destination, destinationContents, err := runtimeArray(top)
	if err != nil {
		return fmt.Errorf("vm: copy destination must be an array, dictionary, or integer count: %w", err)
	}
	_, source, err := runtimeArray(sourceValue)
	if err != nil {
		return err
	}
	if len(source) > len(destinationContents) {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: copy: rangecheck: source length %d exceeds destination length %d", len(source), len(destinationContents)))
	}
	if destination != nil {
		if destination.Access() != object.ReadWrite {
			return fmt.Errorf("vm: copy destination array is not writable")
		}
		if err := destination.PutRange(0, source); err != nil {
			return err
		}
	} else {
		copy(top.Children, source)
		c.OperandStack.values[c.OperandStack.Len()-1] = top
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(top)
}

func operatorIndex(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: index requires an available execution context and operand stack")
	}
	top, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if top.Kind != object.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "vm: index requires an integer")
	}
	n, err := integerOperand(top, "index")
	if err != nil {
		return err
	}
	if n < 0 || n >= int64(c.OperandStack.Len()-1) {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: index: rangecheck: index %d exceeds available operands", n))
	}
	value, _ := c.OperandStack.Peek(int(n) + 1)
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(normalizeRuntimeObject(value))
}

func operatorRoll(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: roll requires an available execution context and operand stack")
	}
	jValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	nValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if jValue.Kind != object.IntegerKind || nValue.Kind != object.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "vm: roll requires integer operands")
	}
	j, err := integerOperand(jValue, "roll")
	if err != nil {
		return err
	}
	n, err := integerOperand(nValue, "roll")
	if err != nil {
		return err
	}
	if n < 0 || n > int64(c.OperandStack.Len()-2) {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: roll: rangecheck: count %d exceeds available operands", n))
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	if n <= 1 {
		return nil
	}
	shift := j % n
	if shift < 0 {
		shift += n
	}
	start := c.OperandStack.Len() - int(n)
	values := append([]object.Object(nil), c.OperandStack.values[start:]...)
	for i := int64(0); i < n; i++ {
		c.OperandStack.values[start+int((i+shift)%n)] = values[int(i)]
	}
	return nil
}

func operatorMark(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: mark requires an available execution context and operand stack")
	}
	return c.OperandStack.Push(object.Object{Kind: object.MarkKind})
}

func nearestMarkIndex(s *OperandStack) int {
	if s == nil {
		return -1
	}
	for i := len(s.values) - 1; i >= 0; i-- {
		if s.values[i].Kind == object.MarkKind {
			return i
		}
	}
	return -1
}

func operatorClearToMark(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cleartomark requires an available execution context and operand stack")
	}
	index := nearestMarkIndex(c.OperandStack)
	if index < 0 {
		return postScriptLanguageError(ErrUnmatchedMark, "vm: cleartomark has no matching mark")
	}
	for i := index; i < len(c.OperandStack.values); i++ {
		c.OperandStack.values[i] = object.Object{}
	}
	c.OperandStack.values = c.OperandStack.values[:index]
	return nil
}

func operatorCountToMark(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: counttomark requires an available execution context and operand stack")
	}
	index := nearestMarkIndex(c.OperandStack)
	if index < 0 {
		return postScriptLanguageError(ErrUnmatchedMark, "vm: counttomark has no matching mark")
	}
	if c.OperandStack.Len() >= c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(c.OperandStack.Len() - index - 1)})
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
	if err != nil {
		return 0, 0, err
	}
	count, err := integerOperand(countValue, operator)
	if err != nil {
		return 0, 0, err
	}
	if start < 0 || count < 0 || uint64(start) > uint64(length) || uint64(count) > uint64(length)-uint64(start) {
		return 0, 0, fmt.Errorf("vm: %s interval [%d,%d) out of range for length %d", operator, start, uint64(start)+uint64(count), length)
	}
	return int(start), int(count), nil
}

func operatorString(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: string requires an available execution context and operand stack")
	}
	top, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	n, err := integerOperand(top, "string")
	if err != nil {
		return err
	}
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1)) {
		return fmt.Errorf("vm: string length %d is invalid", n)
	}
	str := object.NewString(make([]byte, int(n)))
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.StringKind, Value: str})
}

func operatorToken(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: token requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	switch value.Kind {
	case object.StringKind:
		return operatorStringToken(c, value)
	case object.FileKind:
		file, fileErr := fileOperand(value, "token")
		if fileErr != nil {
			return fileErr
		}
		// Enforce the terminal state at the public operator boundary as well
		// as in operatorFileToken, so no alternate dispatch path can turn a
		// closed file into a clean EOF result.
		if file.IsClosed() {
			if closeErr := file.CloseError(); closeErr != nil {
				return fmt.Errorf("vm: token: file is closed after close error: %w", closeErr)
			}
			return fmt.Errorf("vm: token: file is closed")
		}
		return operatorFileToken(c, value)
	default:
		return fmt.Errorf("vm: token requires a string or file")
	}
}

func operatorStringToken(c *ExecutionContext, value object.Object) error {
	value = normalizeRuntimeObject(value)
	input, ok := value.Value.(*object.String)
	if !ok || input == nil {
		return fmt.Errorf("vm: token has malformed string payload %T", value.Value)
	}
	source, err := input.Bytes()
	if err != nil {
		return err
	}
	tokenObject, endOffset, hasToken, err := parseOneTokenSource(source)
	if err != nil {
		return err
	}
	if hasToken && !hasBinaryTokenPrefix(source) && isAtomicTokenObject(tokenObject) && endOffset < len(source) {
		terminator := source[endOffset]
		if isPostScriptWhitespace(terminator) || terminator == ')' || terminator == '>' || terminator == ']' {
			endOffset++
		}
	}
	if !hasToken {
		c.OperandStack.values[c.OperandStack.Len()-1] = object.Object{Kind: object.BooleanKind, Value: false}
		return nil
	}
	if endOffset < 0 || endOffset > input.Len() {
		return fmt.Errorf("vm: token produced invalid remainder offset %d", endOffset)
	}
	remainder, err := input.Slice(endOffset, input.Len())
	if err != nil {
		return err
	}
	stack := c.OperandStack
	if stack.Len() > stack.limit-2 {
		return ErrStackOverflow
	}
	stack.values[stack.Len()-1] = object.Object{Kind: object.StringKind, Value: remainder}
	stack.values = append(stack.values,
		tokenObject,
		object.Object{Kind: object.BooleanKind, Value: true},
	)
	return nil
}

func operatorFileToken(c *ExecutionContext, value object.Object) error {
	file, err := fileOperand(value, "token")
	if err != nil {
		return err
	}
	// Closed files are terminal errors, not ordinary read-access failures.
	// Keep the original Close error visible without retrying the resource.
	if file.IsClosed() {
		if closeErr := file.CloseError(); closeErr != nil {
			return fmt.Errorf("vm: token: file is closed after close error: %w", closeErr)
		}
		return fmt.Errorf("vm: token: file is closed")
	}
	if !file.CanRead() {
		return fmt.Errorf("vm: token: file is not readable")
	}
	stack := c.OperandStack
	// A successful file token replaces the file with the scanned object and
	// appends true. Reserve that one additional stack slot before reading.
	if stack.Len() >= stack.limit {
		return ErrStackOverflow
	}
	tokenObject, found, err := scanFileToken(file)
	if err != nil {
		return fmt.Errorf("vm: token: %w", err)
	}
	if found {
		if file.ConsumeReadLineErrorRecovery() && tokenObject.Kind == object.NameKind {
			tokenObject.Kind = object.LiteralNameKind
			tokenObject.Executable = false
		}
	}
	base := stack.Len() - 1
	if !found {
		stack.values[base] = object.Object{Kind: object.BooleanKind, Value: false}
		return nil
	}
	stack.values[base] = tokenObject
	stack.values = append(stack.values, object.Object{Kind: object.BooleanKind, Value: true})
	return nil
}

// scanFileToken reads one complete object from a file. Atomic tokens
// consume one whitespace terminator and the closing delimiters ), >, ];
// opening delimiters remain unread for the next token.

func scanFileToken(file *object.File) (object.Object, bool, error) {
	if file == nil {
		return object.Object{}, false, fmt.Errorf("vm: token: nil file")
	}
	// Keep the terminal closed-file state observable at the scanner
	// boundary as well; a normal EOF close is not another clean EOF read.
	if file.IsClosed() {
		if closeErr := file.CloseError(); closeErr != nil {
			return object.Object{}, false, fmt.Errorf("vm: token: file is closed after close error: %w", closeErr)
		}
		return object.Object{}, false, fmt.Errorf("vm: token: file is closed")
	}
	// Snapshot ownership before reading. EOF delivery may consume deferred
	// reader state, but it must not change whether token owns the host closer.
	closeOnEOF := file.HasCloser()
	buffer := make([]byte, 0, 64)
	var first byte
	atomic := false
	for {
		// Token owns EOF only when it is needed to terminate the token.
		// A completed token's trailing whitespace leaves EOF for the next
		// stream operation to observe.
		value, err := readStreamByteWithEOFPolicy(file, "token", false)
		if err == io.EOF {
			// A trailing delimiter already completed the token; EOF belongs
			// to the next operation, not to this token invocation.
			if len(buffer) > 0 && isPostScriptWhitespace(buffer[len(buffer)-1]) {
				tokenObject, _, found, parseErr := parseOneTokenSource(buffer[:len(buffer)-1])
				if parseErr == nil && found {
					return tokenObject, true, nil
				}
			}
			if len(buffer) > 0 {
				// EOF may terminate an otherwise complete final token. Return
				// that token while leaving the deferred EOF for the next stream
				// operation; only an EOF-only token call owns closure.
				tokenObject, _, found, parseErr := parseOneTokenSource(buffer)
				if parseErr != nil {
					// A malformed/incomplete composite is only known to be
					// terminal once EOF has been observed. Finish the owned
					// file lifecycle before returning the parse failure.
					if closeErr := file.Close(); closeErr != nil {
						return object.Object{}, false, errors.Join(parseErr, fmt.Errorf("vm: token: close after EOF parse error: %w", closeErr))
					}
					return object.Object{}, false, parseErr
				}
				if found {
					// Without a trailing delimiter, EOF is what terminates this
					// token. The token operation therefore owns the terminal
					// endpoint and must close it now, propagating Close failures
					// before the caller's operand stack is changed. A token that
					// already consumed trailing whitespace takes the branch above
					// and leaves EOF for the next stream operation.
					// EOF completed this token, so close the File state even
					// when it has no host closer. Close is idempotent and invokes
					// the host closer exactly once when one is present.
					if closeErr := file.Close(); closeErr != nil {
						return object.Object{}, false, fmt.Errorf("vm: token: close at token EOF: %w", closeErr)
					}
					return tokenObject, true, nil
				}
			}
			// Token closes a host-owned endpoint only when EOF itself is the
			// result (there is no completed token to return).
			if closeOnEOF {
				if closeErr := file.Close(); closeErr != nil {
					return object.Object{}, false, fmt.Errorf("vm: token: close at EOF: %w", closeErr)
				}
			}
			return object.Object{}, false, nil
		}
		if err != nil {
			return object.Object{}, false, err
		}
		if len(buffer) == 0 {
			if isPostScriptWhitespace(value) {
				continue
			}
			if value == '%' {
				for {
					commentByte, commentErr := readStreamByte(file, "token")
					if commentErr == io.EOF {
						return object.Object{}, false, nil
					}
					if commentErr != nil {
						return object.Object{}, false, commentErr
					}
					if commentByte == '\n' || commentByte == '\r' || commentByte == '\f' {
						break
					}
				}
				continue
			}
			first = value
			atomic = !isCompositeOrStringStart(first)
			buffer = append(buffer, value)
			if first >= 128 && first <= 131 {
				// Binary object sequences carry their own total byte length.
				// Read exactly that frame before decoding so a malformed record
				// is reported at the sequence boundary instead of consuming the
				// following token while waiting for EOF.
				tokenObject, found, binaryErr := scanFileBinaryObjectSequence(file, buffer)
				return tokenObject, found, binaryErr
			}
			if atomic {
				continue
			}
			// These binary-token type bytes are rejected by the Lexer
			// immediately, without a payload. Do not keep reading the file
			// after that definitive error or consume the following token.
			if first == 147 || first == 148 || first >= 150 && first <= 159 {
				_, _, _, parseErr := parseOneTokenSource(buffer)
				return object.Object{}, false, parseErr
			}
			tokenObject, _, found, parseErr := parseOneTokenSource(buffer)
			if parseErr == nil && found {
				return tokenObject, true, nil
			}
			continue
		}
		if atomic && isPostScriptTokenDelimiter(value) && !(first == '/' && len(buffer) == 1 && value == '/') {
			// PLRM token consumes one terminating whitespace byte and the
			// closing delimiters ), >, and ]. Other opening delimiters belong
			// to the next token and must remain unread.
			consumeDelimiter := isPostScriptWhitespace(value) || value == ')' || value == '>' || value == ']'
			if !consumeDelimiter {
				if err := file.UnreadByte(); err != nil {
					return object.Object{}, false, err
				}
			}
			tokenObject, _, found, parseErr := parseOneTokenSource(buffer)
			if parseErr != nil {
				return object.Object{}, false, parseErr
			}
			if file.HasDeferredDataEOF() {
				file.MarkDataEOFOrigin("token")
			}
			return tokenObject, found, nil
		}
		buffer = append(buffer, value)
		if !atomic {
			tokenObject, _, found, parseErr := parseOneTokenSource(buffer)
			if parseErr == nil && found {
				return tokenObject, true, nil
			}
			if parseErr != nil && isCompleteFileBinaryTokenFrame(buffer) {
				return object.Object{}, false, parseErr
			}
		}
	}
}

// scanFileBinaryObjectSequence reads one length-framed BOS token from a file.
 // The first introducer byte is already present in prefix. A complete malformed
 // sequence is an ordinary token error: it must not read into the following
 // token or turn the error into EOF by draining the rest of the stream.

func isCompleteFileBinaryTokenFrame(buffer []byte) bool {
	if len(buffer) == 0 {
		return false
	}
	typ := buffer[0]
	if typ < 132 || typ > 159 {
		return false
	}
	if typ == 147 || typ == 148 || typ >= 150 {
		return true
	}

	fixed := 0
	switch typ {
	case 132, 133, 138, 139, 140:
		fixed = 5
	case 134, 135:
		fixed = 3
	case 136, 141, 145, 146:
		fixed = 2
	case 142:
		if len(buffer) < 2 {
			return false
		}
		return len(buffer) >= 2+int(buffer[1])
	case 143, 144:
		if len(buffer) < 3 {
			return false
		}
		n := int(buffer[1])<<8 | int(buffer[2])
		if typ == 144 {
			n = int(buffer[2])<<8 | int(buffer[1])
		}
		return len(buffer) >= 3+n
	case 137:
		if len(buffer) < 2 {
			return false
		}
		r := buffer[1]
		switch {
		case r <= 31, r >= 128 && r <= 159:
			fixed = 2 + 4
		case r >= 32 && r <= 47, r >= 160 && r <= 175:
			fixed = 2 + 2
		default:
			return true
		}
	case 149:
		// An unsupported representation is definitive as soon as its byte
		// arrives; the count and payload cannot make it valid.
		if len(buffer) < 2 {
			return false
		}
		r := buffer[1]
		size := 0
		switch {
		case r <= 31, r >= 128 && r <= 159:
			size = 4
		case r >= 32 && r <= 47, r >= 160 && r <= 175:
			size = 2
		case r == 48 || r == 49 || r == 176 || r == 177:
			size = 4
		default:
			return true
		}
		if len(buffer) < 4 {
			return false
		}
		count := int(buffer[2])<<8 | int(buffer[3])
		if r >= 128 {
			count = int(buffer[3])<<8 | int(buffer[2])
		}
		return len(buffer) >= 4+count*size
	default:
		return false
	}
	return len(buffer) >= fixed
}

func scanFileBinaryObjectSequence(file *object.File, prefix []byte) (object.Object, bool, error) {
	if file == nil || len(prefix) != 1 || prefix[0] < 128 || prefix[0] > 131 {
		return object.Object{}, false, fmt.Errorf("vm: token: invalid binary object sequence prefix")
	}
	buffer := append([]byte(nil), prefix...)
	readMore := func(count int) error {
		for i := 0; i < count; i++ {
			value, err := readStreamByteWithEOFPolicy(file, "token", false)
			if err != nil {
				if err == io.EOF {
					if closeErr := file.Close(); closeErr != nil {
						return fmt.Errorf("vm: token: close at truncated binary object sequence: %w", closeErr)
					}
					return io.ErrUnexpectedEOF
				}
				return err
			}
			buffer = append(buffer, value)
		}
		return nil
	}
	if err := readMore(3); err != nil {
		// Preserve non-EOF reader failures; parsing a partial frame can only
		// produce a secondary truncation diagnostic and hide the I/O cause.
		if err != io.ErrUnexpectedEOF {
			return object.Object{}, false, err
		}
		_, _, _, parseErr := parseOneTokenSource(buffer)
		if parseErr != nil {
			return object.Object{}, false, parseErr
		}
		return object.Object{}, false, err
	}
	headerSize := 4
	if buffer[1] == 0 {
		if err := readMore(4); err != nil {
			if err != io.ErrUnexpectedEOF {
				return object.Object{}, false, err
			}
			_, _, _, parseErr := parseOneTokenSource(buffer)
			if parseErr != nil {
				return object.Object{}, false, parseErr
			}
			return object.Object{}, false, err
		}
		headerSize = 8
	}
	little := buffer[0] == 129 || buffer[0] == 131
	var totalSize uint64
	if headerSize == 4 {
		if little {
			totalSize = uint64(buffer[2]) | uint64(buffer[3])<<8
		} else {
			totalSize = uint64(buffer[2])<<8 | uint64(buffer[3])
		}
	} else {
		if little {
			totalSize = uint64(buffer[4]) | uint64(buffer[5])<<8 | uint64(buffer[6])<<16 | uint64(buffer[7])<<24
		} else {
			totalSize = uint64(buffer[4])<<24 | uint64(buffer[5])<<16 | uint64(buffer[6])<<8 | uint64(buffer[7])
		}
	}
	if totalSize > uint64(len(buffer)) {
		remaining := totalSize - uint64(len(buffer))
		if remaining > uint64(int(^uint(0)>>1)) {
			return object.Object{}, false, fmt.Errorf("vm: token: binary object sequence length %d exceeds platform limit", totalSize)
		}
		if err := readMore(int(remaining)); err != nil {
			if err != io.ErrUnexpectedEOF {
				return object.Object{}, false, err
			}
			_, _, _, parseErr := parseOneTokenSource(buffer)
			if parseErr != nil {
				return object.Object{}, false, parseErr
			}
			return object.Object{}, false, err
		}
	}
	tokenObject, _, found, parseErr := parseOneTokenSource(buffer)
	if parseErr != nil {
		return object.Object{}, false, parseErr
	}
	return tokenObject, found, nil
}

func parseOneTokenSource(source []byte) (object.Object, int, bool, error) {
	tokens, hasToken, err := scanOneToken(source)
	if err != nil || !hasToken {
		return object.Object{}, 0, hasToken, err
	}
	parsed, err := parser.New(tokens).Parse()
	if err != nil {
		return object.Object{}, 0, false, err
	}
	program, err := object.Convert(parsed)
	if err != nil {
		return object.Object{}, 0, false, err
	}
	if len(program.Objects) != 1 {
		return object.Object{}, 0, false, fmt.Errorf("token expected one object, parsed %d", len(program.Objects))
	}
	endOffset := tokens[len(tokens)-2].End.Offset
	return normalizeRuntimeObject(program.Objects[0]), endOffset, true, nil
}

func isCompositeOrStringStart(value byte) bool {
	return value == '(' || value == '[' || value == '{' || value == '<' || (value >= 0x80 && value <= 0x9f)
}

func hasBinaryTokenPrefix(source []byte) bool {
	for i := 0; i < len(source); {
		if isPostScriptWhitespace(source[i]) {
			i++
			continue
		}
		if source[i] == '%' {
			// Form Feed terminates PostScript comments just like CR and LF.
			// Keep this prefix probe consistent with Lexer and scanFileToken.
			for i < len(source) && source[i] != '\n' && source[i] != '\r' && source[i] != '\f' {
				i++
			}
			continue
		}
		return source[i] >= 0x80 && source[i] <= 0x9f
	}
	return false
}

func isAtomicTokenObject(value object.Object) bool {
	switch value.Kind {
	case object.IntegerKind, object.RealKind, object.BooleanKind, object.NullKind,
		object.NameKind, object.LiteralNameKind, object.ImmediateNameKind:
		return true
	default:
		return false
	}
}

func isPostScriptTokenDelimiter(value byte) bool {
	if isPostScriptWhitespace(value) {
		return true
	}
	switch value {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	default:
		return value >= 128 && value <= 159
	}
}

// scanOneToken reads exactly one top-level PostScript object. Composite
// delimiters are balanced before parsing, so malformed trailing source does
// not prevent token from returning an earlier valid object.
func scanOneToken(source []byte) ([]lexer.Token, bool, error) {
	scanner := lexer.New(source)
	first, err := scanner.Next()
	if err != nil {
		return nil, false, err
	}
	if first.Kind == lexer.EOF {
		return nil, false, nil
	}
	tokens := []lexer.Token{first}
	var expected []lexer.Kind
	if close, composite := compositeClosingToken(first.Kind); composite {
		expected = append(expected, close)
	}
	for len(expected) > 0 {
		token, err := scanner.Next()
		if err != nil {
			return nil, false, err
		}
		tokens = append(tokens, token)
		if token.Kind == lexer.EOF {
			break
		}
		if close, composite := compositeClosingToken(token.Kind); composite {
			expected = append(expected, close)
			continue
		}
		if isCompositeClosingToken(token.Kind) {
			if token.Kind != expected[len(expected)-1] {
				return nil, false, fmt.Errorf("token: mismatched composite closing delimiter (kind %v)", token.Kind)
			}
			expected = expected[:len(expected)-1]
		}
	}
	last := tokens[len(tokens)-1]
	if last.Kind != lexer.EOF {
		position := last.End
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: position, End: position})
	}
	return tokens, true, nil
}

func compositeClosingToken(kind lexer.Kind) (lexer.Kind, bool) {
	switch kind {
	case lexer.ArrayStart:
		return lexer.ArrayEnd, true
	case lexer.ProcedureStart:
		return lexer.ProcedureEnd, true
	case lexer.DictionaryStart:
		return lexer.DictionaryEnd, true
	default:
		return 0, false
	}
}

func isCompositeClosingToken(kind lexer.Kind) bool {
	return kind == lexer.ArrayEnd || kind == lexer.ProcedureEnd || kind == lexer.DictionaryEnd
}

func operatorGetInterval(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: getinterval requires an available execution context and operand stack")
	}
	countValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	startValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	container, err := c.OperandStack.Peek(2)
	if err != nil {
		return err
	}
	var result object.Object
	switch container.Kind {
	case object.ArrayKind, object.ProcedureKind:
		array, values, err := runtimeArray(container)
		if err != nil {
			return err
		}
		start, count, err := checkedInterval(startValue, countValue, len(values), "getinterval")
		if err != nil {
			return err
		}
		if array != nil {
			view, err := array.Slice(start, start+count)
			if err != nil {
				return err
			}
			result = object.Object{Kind: object.ArrayKind, Value: view}
		} else if container.Kind == object.ProcedureKind {
			view, err := object.ArrayViewForIdentity(container.Children[start:start+count], container.Identity)
			if err != nil {
				return err
			}
			result = object.Object{Kind: object.ArrayKind, Value: view}
		} else {
			result = object.Object{Kind: object.ArrayKind, Children: container.Children[start : start+count]}
		}
	case object.StringKind:
		str, err := runtimeString(container, "getinterval")
		if err != nil {
			return err
		}
		start, count, err := checkedInterval(startValue, countValue, str.Len(), "getinterval")
		if err != nil {
			return err
		}
		view, err := str.Slice(start, start+count)
		if err != nil {
			return err
		}
		result = object.Object{Kind: object.StringKind, Value: view}
	default:
		return fmt.Errorf("vm: getinterval requires an array or string")
	}
	for i := 0; i < 3; i++ {
		_, _ = c.OperandStack.Pop()
	}
	return c.OperandStack.Push(normalizeRuntimeObject(result))
}

func operatorPutInterval(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: putinterval requires an available execution context and operand stack")
	}
	source, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	startValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	destination, err := c.OperandStack.Peek(2)
	if err != nil {
		return err
	}
	start, err := integerOperand(startValue, "putinterval")
	if err != nil {
		return err
	}

	switch destination.Kind {
	case object.ArrayKind, object.ProcedureKind:
		if destination.Kind == object.ProcedureKind {
			if err := requireProcedureWritable(destination, "putinterval"); err != nil {
				return err
			}
		}
		// Check write permission before reading the destination or validating
		// its interval, so access errors take precedence consistently.
		if dst, ok := destination.Value.(*object.Array); ok && dst != nil && dst.Access() != object.ReadWrite {
			return fmt.Errorf("vm: putinterval destination array is not writable")
		}
		dst, dstValues, err := runtimeArray(destination)
		if err != nil {
			return err
		}
		_, srcValues, err := runtimeArray(source)
		if err != nil {
			return fmt.Errorf("vm: putinterval array source: %w", err)
		}
		if start < 0 || uint64(start) > uint64(len(dstValues)) || uint64(len(srcValues)) > uint64(len(dstValues))-uint64(start) {
			return fmt.Errorf("vm: putinterval destination range [%d,%d) out of range for length %d", start, uint64(start)+uint64(len(srcValues)), len(dstValues))
		}
		if dst != nil {
			if err := dst.PutRange(int(start), srcValues); err != nil {
				return err
			}
		} else {
			copy(destination.Children[int(start):int(start)+len(srcValues)], srcValues)
			c.OperandStack.values[c.OperandStack.Len()-3] = destination
		}
	case object.StringKind:
		dst, err := runtimeString(destination, "putinterval")
		if err != nil {
			return err
		}
		if dst.Access() != object.ReadWrite {
			return fmt.Errorf("vm: putinterval destination string is not writable")
		}
		src, err := runtimeString(source, "putinterval")
		if err != nil {
			return fmt.Errorf("vm: putinterval string source: %w", err)
		}
		sourceBytes, err := src.Bytes()
		if err != nil {
			return err
		}
		if start < 0 || uint64(start) > uint64(dst.Len()) || uint64(len(sourceBytes)) > uint64(dst.Len())-uint64(start) {
			return fmt.Errorf("vm: putinterval destination range [%d,%d) out of range for length %d", start, uint64(start)+uint64(len(sourceBytes)), dst.Len())
		}
		if err := dst.PutRange(int(start), sourceBytes); err != nil {
			return err
		}
	default:
		return fmt.Errorf("vm: putinterval destination must be an array or string")
	}
	for i := 0; i < 3; i++ {
		_, _ = c.OperandStack.Pop()
	}
	return nil
}

func stringSearch(c *ExecutionContext, anchored bool) error {
	if c == nil || c.OperandStack == nil {
		operator := "search"
		if anchored {
			operator = "anchorsearch"
		}
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	seekValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	sourceValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	source, err := runtimeString(sourceValue, "search")
	if err != nil {
		return err
	}
	seek, err := runtimeString(seekValue, "search")
	if err != nil {
		return err
	}
	sourceBytes, err := source.Bytes()
	if err != nil {
		return err
	}
	seekBytes, err := seek.Bytes()
	if err != nil {
		return err
	}
	index := -1
	if anchored {
		if len(seekBytes) <= len(sourceBytes) && bytes.Equal(sourceBytes[:len(seekBytes)], seekBytes) {
			index = 0
		}
	} else {
		index = bytes.Index(sourceBytes, seekBytes)
	}
	if index < 0 {
		_, _ = c.OperandStack.Pop()
		_, _ = c.OperandStack.Pop()
		_ = c.OperandStack.Push(sourceValue)
		return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: false})
	}
	if c.OperandStack.Len()+2 > c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	pre, err := source.Slice(0, index)
	if err != nil {
		return err
	}
	match, err := source.Slice(index, index+len(seekBytes))
	if err != nil {
		return err
	}
	post, err := source.Slice(index+len(seekBytes), len(sourceBytes))
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	for _, part := range []*object.String{post, match, pre} {
		if err := c.OperandStack.Push(object.Object{Kind: object.StringKind, Value: part}); err != nil {
			return err
		}
	}
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
}

func operatorSearch(c *ExecutionContext) error       { return stringSearch(c, false) }
func operatorAnchorSearch(c *ExecutionContext) error { return stringSearch(c, true) }

func sameChildren(left, right []object.Object) bool {
	if len(left) != len(right) {
		return false
	}
	if len(left) == 0 {
		return false
	}
	return &left[0] == &right[0]
}

func equalIntegerAndReal(integer int64, real float64) bool {
	if math.IsNaN(real) || math.IsInf(real, 0) || math.Trunc(real) != real {
		return false
	}
	integerValue, accuracy := new(big.Float).SetFloat64(real).Int(nil)
	return accuracy == big.Exact && integerValue.IsInt64() && integerValue.Int64() == integer
}

func equalObjects(left, right object.Object) bool {
	if left.Kind != right.Kind {
		if left.Kind == object.IntegerKind && right.Kind == object.RealKind {
			l, lok := left.Value.(int64)
			r, rok := right.Value.(float64)
			return lok && rok && equalIntegerAndReal(l, r)
		}
		if left.Kind == object.RealKind && right.Kind == object.IntegerKind {
			l, lok := left.Value.(float64)
			r, rok := right.Value.(int64)
			return lok && rok && equalIntegerAndReal(r, l)
		}
		return false
	}
	switch left.Kind {
	case object.NullKind:
		return true
	case object.IntegerKind:
		l, lok := left.Value.(int64)
		r, rok := right.Value.(int64)
		return lok && rok && l == r
	case object.RealKind:
		l, lok := left.Value.(float64)
		r, rok := right.Value.(float64)
		return lok && rok && l == r
	case object.BooleanKind:
		l, lok := left.Value.(bool)
		r, rok := right.Value.(bool)
		return lok && rok && l == r
	case object.StringKind:
		leftString, leftOK := left.Value.(*object.String)
		rightString, rightOK := right.Value.(*object.String)
		return leftOK && rightOK && leftString != nil && leftString == rightString
	case object.ArrayKind:
		l, lok := left.Value.(*object.Array)
		r, rok := right.Value.(*object.Array)
		if lok || rok {
			return lok && rok && l != nil && l == r
		}
		return sameChildren(left.Children, right.Children)
	case object.DictionaryKind:
		l, lok := left.Value.(*object.Dictionary)
		r, rok := right.Value.(*object.Dictionary)
		return lok && rok && l != nil && l == r
	case object.ProcedureKind:
		if left.Identity != nil || right.Identity != nil {
			return left.Identity != nil && left.Identity == right.Identity
		}
		return sameChildren(left.Children, right.Children)
	case object.FileKind:
		leftFile, leftOK := left.Value.(*object.File)
		rightFile, rightOK := right.Value.(*object.File)
		return leftOK && rightOK && leftFile != nil && leftFile == rightFile
	default:
		return reflect.DeepEqual(left.Value, right.Value)
	}
}

func operatorEqual(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: eq requires an available execution context and operand stack")
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	left, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	result := equalObjects(left, right)
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: result})
}
func operatorNotEqual(c *ExecutionContext) error {
	if err := operatorEqual(c); err != nil {
		return err
	}
	value, err := c.OperandStack.Pop()
	if err != nil {
		return err
	}
	equal, _ := value.Value.(bool)
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: !equal})
}

// normalizeRuntimeObject materializes literal composite objects as shared
// runtime references before they are exposed on the operand stack.
func normalizeRuntimeObject(value object.Object) object.Object {
	return normalizeRuntimeObjectWithArrays(value, make(map[*object.Array]bool))
}

func normalizeRuntimeObjectWithArrays(value object.Object, seen map[*object.Array]bool) object.Object {
	if value.Kind == object.StringKind {
		if text, ok := value.Value.(string); ok {
			value.Value = object.StringFromText(text)
		}
	}
	// Normalize nested inline objects as well as the outer token. Binary
	// object sequences can contain strings inside arrays; leaving those child
	// payloads as Go strings leaks the parser representation into the VM.
	for i := range value.Children {
		value.Children[i] = normalizeRuntimeObjectWithArrays(value.Children[i], seen)
	}
	// BOS arrays are represented by runtime Array references, not Children.
	// Walk their values in place so nested string payloads are normalized
	// without breaking shared references or recursive array graphs.
	if value.Kind == object.ArrayKind {
		if array, ok := value.Value.(*object.Array); ok && array != nil &&
			array.Access() == object.ReadWrite && !seen[array] {
			seen[array] = true
			if values, err := array.Values(); err == nil {
				for i := range values {
					values[i] = normalizeRuntimeObjectWithArrays(values[i], seen)
				}
				_ = array.PutRange(0, values)
			}
		}
	}
	// A non-nil Children slice is the explicit inline-storage representation.
	// Nil Children together with a nil Value is malformed and must remain so;
	// materializing it as an empty runtime Array would hide invalid contents.
	if value.Kind == object.ArrayKind && value.Value == nil && value.Children != nil {
		value.Value = object.ArrayFrom(value.Children)
		value.Children = nil
	}
	return value
}

func postScriptTypeName(value object.Object) (string, error) {
	switch value.Kind {
	case object.NullKind:
		return "nulltype", nil
	case object.IntegerKind:
		return "integertype", nil
	case object.RealKind:
		return "realtype", nil
	case object.BooleanKind:
		return "booleantype", nil
	case object.StringKind:
		return "stringtype", nil
	case object.NameKind, object.LiteralNameKind, object.ImmediateNameKind, object.EncodedNameKind:
		return "nametype", nil
	case object.MarkKind:
		return "marktype", nil
	case object.ArrayKind, object.ProcedureKind:
		return "arraytype", nil
	case object.DictionaryKind:
		return "dicttype", nil
	case object.OperatorKind:
		return "operatortype", nil
	case object.FileKind:
		return "filetype", nil
	case object.SaveKind:
		return "savetype", nil
	default:
		return "", fmt.Errorf("vm: type is undefined for object kind %s", value.Kind)
	}
}

func operatorType(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: type requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	name, err := postScriptTypeName(value)
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: name})
}

func restrictObjectAccess(value *object.Object, access object.Access, operator string) error {
	switch value.Kind {
	case object.ProcedureKind:
		if value.Identity == nil {
			value.Identity = &object.Identity{}
		}
		return value.Identity.SetAccess(access)
	case object.ArrayKind:
		array, ok := value.Value.(*object.Array)
		if !ok || array == nil {
			return fmt.Errorf("vm: %s requires a runtime array reference", operator)
		}
		return array.SetAccess(access)
	case object.StringKind:
		str, ok := value.Value.(*object.String)
		if !ok || str == nil {
			return fmt.Errorf("vm: %s requires a runtime string reference", operator)
		}
		return str.SetAccess(access)
	case object.DictionaryKind:
		dict, ok := value.Value.(*object.Dictionary)
		if !ok || dict == nil {
			return fmt.Errorf("vm: %s requires a runtime dictionary reference", operator)
		}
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
	if err != nil {
		return err
	}
	if value.Kind == object.ProcedureKind {
		if err := requireProcedure(value, operator); err != nil {
			return err
		}
	}
	value = normalizeRuntimeObject(value)
	if err := restrictObjectAccess(&value, access, operator); err != nil {
		return err
	}
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}
func operatorReadOnly(c *ExecutionContext) error {
	return operatorAccess(c, object.ReadOnly, "readonly")
}
func operatorExecuteOnly(c *ExecutionContext) error {
	return operatorAccess(c, object.ExecuteOnly, "executeonly")
}
func operatorNoAccess(c *ExecutionContext) error {
	return operatorAccess(c, object.NoAccess, "noaccess")
}

func operatorXCheck(c *ExecutionContext) error {
	return unaryCheckOperator(c, "xcheck", func(value object.Object) (bool, error) {
		switch value.Kind {
		case object.ProcedureKind:
			if err := requireProcedure(value, "xcheck"); err != nil {
				return false, err
			}
			return true, nil
		case object.NameKind, object.OperatorKind:
			return true, nil
		case object.ArrayKind:
			array, ok := value.Value.(*object.Array)
			if !ok || array == nil {
				return false, fmt.Errorf("vm: xcheck has malformed array")
			}
			return value.Executable, nil
		case object.StringKind:
			str, ok := value.Value.(*object.String)
			if !ok || str == nil {
				return false, fmt.Errorf("vm: xcheck has malformed string")
			}
			return value.Executable, nil
		default:
			return false, nil
		}
	})
}

func operatorRCheck(c *ExecutionContext) error {
	return unaryCheckOperator(c, "rcheck", func(value object.Object) (bool, error) {
		switch value.Kind {
		case object.ProcedureKind:
			if err := requireProcedure(value, "rcheck"); err != nil {
				return false, err
			}
			access := procedureAccess(value)
			return access == object.ReadWrite || access == object.ReadOnly, nil
		case object.ArrayKind:
			array, ok := value.Value.(*object.Array)
			if !ok || array == nil {
				return false, fmt.Errorf("vm: rcheck has malformed array")
			}
			return array.Access() == object.ReadWrite || array.Access() == object.ReadOnly, nil
		case object.StringKind:
			str, ok := value.Value.(*object.String)
			if !ok || str == nil {
				return false, fmt.Errorf("vm: rcheck has malformed string")
			}
			return str.Access() == object.ReadWrite || str.Access() == object.ReadOnly, nil
		case object.DictionaryKind:
			dict, ok := value.Value.(*object.Dictionary)
			if !ok || dict == nil {
				return false, fmt.Errorf("vm: rcheck has malformed dictionary")
			}
			return dict.Access() == object.ReadWrite || dict.Access() == object.ReadOnly, nil
		case object.FileKind:
			file, ok := value.Value.(*object.File)
			if !ok || file == nil {
				return false, fmt.Errorf("vm: rcheck has malformed file")
			}
			return file.CanRead(), nil
		default:
			return true, nil
		}
	})
}

func operatorWCheck(c *ExecutionContext) error {
	return unaryCheckOperator(c, "wcheck", func(value object.Object) (bool, error) {
		switch value.Kind {
		case object.ProcedureKind:
			if err := requireProcedure(value, "wcheck"); err != nil {
				return false, err
			}
			return procedureAccess(value) == object.ReadWrite, nil
		case object.ArrayKind:
			array, ok := value.Value.(*object.Array)
			if !ok || array == nil {
				return false, fmt.Errorf("vm: wcheck has malformed array")
			}
			return array.Access() == object.ReadWrite, nil
		case object.StringKind:
			str, ok := value.Value.(*object.String)
			if !ok || str == nil {
				return false, fmt.Errorf("vm: wcheck has malformed string")
			}
			return str.Access() == object.ReadWrite, nil
		case object.DictionaryKind:
			dict, ok := value.Value.(*object.Dictionary)
			if !ok || dict == nil {
				return false, fmt.Errorf("vm: wcheck has malformed dictionary")
			}
			return dict.Access() == object.ReadWrite, nil
		case object.FileKind:
			file, ok := value.Value.(*object.File)
			if !ok || file == nil {
				return false, fmt.Errorf("vm: wcheck has malformed file")
			}
			return file.CanWrite(), nil
		default:
			return false, nil
		}
	})
}

func unaryCheckOperator(c *ExecutionContext, name string, check func(object.Object) (bool, error)) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", name)
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	result, err := check(normalizeRuntimeObject(value))
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: result})
}

func convertExecutable(value object.Object, executable bool) (object.Object, error) {
	switch value.Kind {
	case object.NameKind, object.LiteralNameKind:
		if executable {
			value.Kind = object.NameKind
		} else {
			value.Kind = object.LiteralNameKind
		}
	case object.ProcedureKind:
		if !executable {
			array, err := object.ArrayViewForIdentity(value.Children, value.Identity)
			if err != nil {
				return object.Object{}, fmt.Errorf("vm: cvlit procedure array view: %w", err)
			}
			value.Kind = object.ArrayKind
			value.Value = array
			value.Children = nil
		}
	}
	value.Executable = executable
	return value, nil
}
func operatorCvx(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvx requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if value.Kind == object.ProcedureKind {
		if err := requireProcedure(value, "cvx"); err != nil {
			return err
		}
	}
	value = normalizeRuntimeObject(value)
	value, err = convertExecutable(value, true)
	if err != nil {
		return err
	}
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}
func operatorCvlit(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvlit requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	if value.Kind == object.ProcedureKind {
		if err := requireProcedure(value, "cvlit"); err != nil {
			return err
		}
	}
	value = normalizeRuntimeObject(value)
	value, err = convertExecutable(value, false)
	if err != nil {
		return err
	}
	c.OperandStack.values[c.OperandStack.Len()-1] = value
	return nil
}

func stringOperand(value object.Object, operator string) (string, error) {
	if value.Kind != object.StringKind {
		return "", fmt.Errorf("vm: %s requires a string", operator)
	}
	switch str := value.Value.(type) {
	case string:
		return str, nil
	case *object.String:
		if str == nil {
			return "", fmt.Errorf("vm: %s has nil string payload", operator)
		}
		return str.Text()
	default:
		return "", fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
}

func parseNumericText(value object.Object, operator string) (float64, error) {
	text, err := stringOperand(value, operator)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("vm: %s cannot convert string %q to a finite number", operator, text)
	}
	return parsed, nil
}

// parseDecimalInteger truncates a decimal string toward zero without first
// rounding it through float64, preserving values near the int64 boundaries.
var decimalIntegerPattern = regexp.MustCompile(`^([+-]?)([0-9]*)(?:\.([0-9]*))?(?:[eE]([+-]?[0-9]+))?$`)

func parseDecimalInteger(text string) (int64, error) {
	text = strings.TrimSpace(text)
	parts := decimalIntegerPattern.FindStringSubmatch(text)
	if parts == nil || (parts[2] == "" && parts[3] == "") {
		return 0, fmt.Errorf("invalid decimal integer")
	}
	digits := parts[2] + parts[3]
	negative := parts[1] == "-"
	if strings.Trim(digits, "0") == "" {
		return 0, nil
	}
	exponent := 0
	if parts[4] != "" {
		parsed, err := strconv.Atoi(parts[4])
		if err != nil {
			if strings.HasPrefix(parts[4], "-") {
				return 0, nil
			}
			return 0, fmt.Errorf("decimal integer is outside int64 range")
		}
		if parsed < -len(digits) {
			return 0, nil
		}
		if parsed > len(digits)+20 {
			return 0, fmt.Errorf("decimal integer is outside int64 range")
		}
		exponent = parsed
	}
	drop := len(parts[3]) - exponent
	if drop >= len(digits) {
		return 0, nil
	}
	if drop > 0 {
		digits = digits[:len(digits)-drop]
	} else if drop < 0 {
		if len(digits)-drop > 19 {
			return 0, fmt.Errorf("decimal integer is outside int64 range")
		}
		digits += strings.Repeat("0", -drop)
	}
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return 0, nil
	}
	if negative {
		digits = "-" + digits
	}
	integer, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("decimal integer is outside int64 range")
	}
	return integer, nil
}

func operatorCvi(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvi requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	var result int64
	switch value.Kind {
	case object.IntegerKind:
		result, err = integerOperand(value, "cvi")
	case object.RealKind:
		var n float64
		n, ok := value.Value.(float64)
		if !ok {
			return fmt.Errorf("vm: cvi has malformed real payload %T", value.Value)
		}
		n = math.Trunc(n)
		if math.IsNaN(n) || math.IsInf(n, 0) || n < -9223372036854775808.0 || n >= 9223372036854775808.0 {
			return fmt.Errorf("vm: cvi real value is outside int64 range")
		}
		result = int64(n)
	case object.StringKind:
		text, textErr := stringOperand(value, "cvi")
		if textErr != nil {
			return textErr
		}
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
	if err != nil {
		return err
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: result})
}

func operatorCvr(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvr requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	var result float64
	switch value.Kind {
	case object.IntegerKind:
		n, err := integerOperand(value, "cvr")
		if err != nil {
			return err
		}
		result = float64(n)
	case object.RealKind:
		n, ok := value.Value.(float64)
		if !ok {
			return fmt.Errorf("vm: cvr has malformed real payload %T", value.Value)
		}
		result = n
	case object.StringKind:
		result, err = parseNumericText(value, "cvr")
		if err != nil {
			return err
		}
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
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: cvn requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	var name string
	switch value.Kind {
	case object.StringKind:
		name, err = stringOperand(value, "cvn")
		if err != nil {
			return err
		}
	case object.NameKind, object.LiteralNameKind:
		var ok bool
		name, ok = value.Value.(string)
		if !ok {
			return fmt.Errorf("vm: cvn has malformed name payload %T", value.Value)
		}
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
		if !lok || !rok {
			return 0, fmt.Errorf("vm: malformed integer operand")
		}
		switch {
		case l < r:
			return -1, nil
		case l > r:
			return 1, nil
		default:
			return 0, nil
		}
	}
	toRat := func(value object.Object) (*big.Rat, error) {
		switch value.Kind {
		case object.IntegerKind:
			n, ok := value.Value.(int64)
			if !ok {
				return nil, fmt.Errorf("vm: malformed integer operand")
			}
			return new(big.Rat).SetInt64(n), nil
		case object.RealKind:
			n, ok := value.Value.(float64)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
				return nil, fmt.Errorf("vm: malformed or non-finite real operand")
			}
			r := new(big.Rat).SetFloat64(n)
			if r == nil {
				return nil, fmt.Errorf("vm: malformed real operand")
			}
			return r, nil
		default:
			return nil, fmt.Errorf("vm: relational operator requires integer or real operands")
		}
	}
	l, err := toRat(left)
	if err != nil {
		return 0, err
	}
	r, err := toRat(right)
	if err != nil {
		return 0, err
	}
	return l.Cmp(r), nil
}

func relationalOperator(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	left, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	comparison, err := compareNumericOperands(left, right)
	if err != nil {
		return err
	}
	var result bool
	switch operator {
	case "lt":
		result = comparison < 0
	case "le":
		result = comparison <= 0
	case "gt":
		result = comparison > 0
	case "ge":
		result = comparison >= 0
	default:
		return fmt.Errorf("vm: unsupported relational operator %q", operator)
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: result})
}

func operatorLessThan(c *ExecutionContext) error     { return relationalOperator(c, "lt") }
func operatorLessEqual(c *ExecutionContext) error    { return relationalOperator(c, "le") }
func operatorGreaterThan(c *ExecutionContext) error  { return relationalOperator(c, "gt") }
func operatorGreaterEqual(c *ExecutionContext) error { return relationalOperator(c, "ge") }

func booleanOrIntegerBinary(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	right, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	left, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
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
		case "and":
			value = l && r
		case "or":
			value = l || r
		case "xor":
			value = l != r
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
		case "and":
			value = l & r
		case "or":
			value = l | r
		case "xor":
			value = l ^ r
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
func operatorOr(c *ExecutionContext) error  { return booleanOrIntegerBinary(c, "or") }
func operatorXor(c *ExecutionContext) error { return booleanOrIntegerBinary(c, "xor") }

func operatorNot(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: not requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	var result object.Object
	switch value.Kind {
	case object.BooleanKind:
		boolean, ok := value.Value.(bool)
		if !ok {
			return fmt.Errorf("vm: not has malformed boolean operand")
		}
		result = object.Object{Kind: object.BooleanKind, Value: !boolean}
	case object.IntegerKind:
		integer, ok := value.Value.(int64)
		if !ok {
			return fmt.Errorf("vm: not has malformed integer operand")
		}
		result = object.Object{Kind: object.IntegerKind, Value: ^integer}
	default:
		return postScriptLanguageError(ErrTypeCheck, "vm: not requires a boolean or integer")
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
	if err != nil {
		return err
	}
	valueObject, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if shiftObject.Kind != object.IntegerKind || valueObject.Kind != object.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, "vm: bitshift requires two integers")
	}
	shift, shiftOK := shiftObject.Value.(int64)
	value, valueOK := valueObject.Value.(int64)
	if !shiftOK || !valueOK {
		return fmt.Errorf("vm: bitshift has malformed integer operand")
	}
	var result int64
	if shift >= 0 {
		if shift >= 64 {
			result = 0
		} else {
			result = value << uint(shift)
		}
	} else {
		// Avoid negating MinInt64, whose absolute value is not representable.
		magnitude := uint64(-(shift + 1)) + 1
		if magnitude >= 64 {
			if value < 0 {
				result = -1
			}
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
	if err != nil {
		return err
	}
	if value.Kind == object.IntegerKind {
		n, ok := value.Value.(int64)
		if !ok {
			return fmt.Errorf("vm: %s has malformed integer operand", operator)
		}
		switch operator {
		case "neg":
			if n == math.MinInt64 {
				return postScriptLanguageError(ErrRangeCheck, "vm: neg integer overflow")
			}
			_, _ = c.OperandStack.Pop()
			return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: -n})
		case "abs":
			if n == math.MinInt64 {
				return postScriptLanguageError(ErrRangeCheck, "vm: abs integer overflow")
			}
			if n < 0 {
				n = -n
			}
			_, _ = c.OperandStack.Pop()
			return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
		case "ceiling", "floor", "round", "truncate":
			return nil
		}
	}
	if value.Kind != object.IntegerKind && value.Kind != object.RealKind {
		return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires an integer or real operand", operator))
	}
	n, ok := numeric(value)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		if value.Kind == object.RealKind {
			if realValue, valid := value.Value.(float64); valid && (math.IsNaN(realValue) || math.IsInf(realValue, 0)) {
				return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s requires a finite numeric operand", operator))
			}
		}
		return fmt.Errorf("vm: %s requires a finite numeric operand", operator)
	}
	var result float64
	switch operator {
	case "neg":
		result = -n
	case "abs":
		result = math.Abs(n)
	case "ceiling":
		result = math.Ceil(n)
	case "floor":
		result = math.Floor(n)
	case "round":
		// PostScript resolves exact half-way cases toward the greater
		// integer. Split the value first so adjacent representable values
		// around a half-way boundary are not misrounded by adding 0.5.
		whole, fraction := math.Modf(n)
		switch {
		case fraction >= 0.5:
			result = whole + 1
		case fraction < -0.5:
			result = whole - 1
		default:
			result = whole
		}
	case "truncate":
		result = math.Trunc(n)
	case "sqrt":
		if n < 0 {
			return postScriptLanguageError(ErrUndefinedResult, "vm: sqrt domain error")
		}
		result = math.Sqrt(n)
	case "ln":
		if n <= 0 {
			return postScriptLanguageError(ErrUndefinedResult, "vm: ln domain error")
		}
		result = math.Log(n)
	case "log":
		if n <= 0 {
			return postScriptLanguageError(ErrUndefinedResult, "vm: log domain error")
		}
		result = math.Log10(n)
	case "sin":
		degrees := math.Remainder(n, 360)
		result = math.Sin(degrees * math.Pi / 180)
	case "cos":
		degrees := math.Remainder(n, 360)
		result = math.Cos(degrees * math.Pi / 180)
	default:
		return fmt.Errorf("vm: unsupported unary numeric operator %q", operator)
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return fmt.Errorf("vm: %s produced a non-finite result", operator)
	}
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}
func operatorNeg(c *ExecutionContext) error      { return unaryNumericOperator(c, "neg") }
func operatorAbs(c *ExecutionContext) error      { return unaryNumericOperator(c, "abs") }
func operatorCeiling(c *ExecutionContext) error  { return unaryNumericOperator(c, "ceiling") }
func operatorFloor(c *ExecutionContext) error    { return unaryNumericOperator(c, "floor") }
func operatorRound(c *ExecutionContext) error    { return unaryNumericOperator(c, "round") }
func operatorTruncate(c *ExecutionContext) error { return unaryNumericOperator(c, "truncate") }
func operatorSqrt(c *ExecutionContext) error     { return unaryNumericOperator(c, "sqrt") }
func operatorLn(c *ExecutionContext) error       { return unaryNumericOperator(c, "ln") }
func operatorLog(c *ExecutionContext) error      { return unaryNumericOperator(c, "log") }
func operatorSin(c *ExecutionContext) error      { return unaryNumericOperator(c, "sin") }
func operatorCos(c *ExecutionContext) error      { return unaryNumericOperator(c, "cos") }

// binaryNumericMathOperator implements PostScript binary numeric functions.
// It validates both operands and the result before changing the operand stack.
func binaryNumericMathOperator(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	rightObject, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	leftObject, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if (leftObject.Kind != object.IntegerKind && leftObject.Kind != object.RealKind) ||
		(rightObject.Kind != object.IntegerKind && rightObject.Kind != object.RealKind) {
		return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires two numeric operands", operator))
	}
	left, leftOK := numeric(leftObject)
	right, rightOK := numeric(rightObject)
	if !leftOK || !rightOK || math.IsNaN(left) || math.IsNaN(right) ||
		math.IsInf(left, 0) || math.IsInf(right, 0) {
		for _, operand := range []object.Object{leftObject, rightObject} {
			if operand.Kind == object.RealKind {
				if realValue, valid := operand.Value.(float64); valid && (math.IsNaN(realValue) || math.IsInf(realValue, 0)) {
					return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s requires finite numeric operands", operator))
				}
			}
		}
		return fmt.Errorf("vm: %s requires finite numeric operands", operator)
	}
	if operator == "atan" && left == 0 && right == 0 {
		return postScriptLanguageError(ErrUndefinedResult, "vm: atan undefined result for zero numerator and denominator")
	}

	var result float64
	switch operator {
	case "atan":
		// PostScript stack order is num den atan. atan2 preserves the
		// quadrant and the result is expressed in degrees, not radians.
		result = math.Atan2(left, right) * 180 / math.Pi
		if result < 0 {
			result += 360
		}
	case "exp":
		if left == 0 && right < 0 {
			return postScriptLanguageError(ErrUndefinedResult, "vm: exp domain error")
		}
		result = math.Pow(left, right)
	default:
		return fmt.Errorf("vm: unsupported binary numeric operator %q", operator)
	}
	if math.IsNaN(result) {
		return postScriptLanguageError(ErrUndefinedResult, fmt.Sprintf("vm: %s domain error", operator))
	}
	if math.IsInf(result, 0) {
		return postScriptLanguageError(ErrRangeCheck, fmt.Sprintf("vm: %s range error", operator))
	}
	if _, err := c.OperandStack.Pop(); err != nil {
		return err
	}
	if _, err := c.OperandStack.Pop(); err != nil {
		return err
	}
	return c.OperandStack.Push(object.Object{Kind: object.RealKind, Value: result})
}

func operatorAtan(c *ExecutionContext) error { return binaryNumericMathOperator(c, "atan") }
func operatorExp(c *ExecutionContext) error  { return binaryNumericMathOperator(c, "exp") }

const randomStateMask uint64 = 1<<31 - 1

// operatorRand advances the execution-context-local 31-bit linear congruential
// generator and pushes the new state. A failed push never advances the state.
func operatorRand(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: rand requires an available execution context and operand stack")
	}
	if c.OperandStack.Len() >= c.OperandStack.Limit() {
		return ErrStackOverflow
	}
	next := uint32((1103515245*uint64(c.randomState) + 12345) & randomStateMask)
	if err := c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(next)}); err != nil {
		return err
	}
	c.randomState = next
	return nil
}

// operatorSRand sets the context-local random generator seed. The seed is
// normalized into the unsigned 31-bit range before it is committed.
func operatorSRand(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: srand requires an available execution context and operand stack")
	}
	seedObject, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	seed, err := integerOperand(seedObject, "srand")
	if err != nil {
		return err
	}
	normalized := seed % int64(randomStateMask+1)
	if normalized < 0 {
		normalized += int64(randomStateMask + 1)
	}
	if _, err := c.OperandStack.Pop(); err != nil {
		return err
	}
	c.randomState = uint32(normalized)
	return nil
}

// operatorRRand pushes the current context-local random generator state
// without advancing it.
func operatorRRand(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: rrand requires an available execution context and operand stack")
	}
	return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(c.randomState)})
}

// integerDivisionOperator implements PostScript integer quotient and remainder.
// Operands are inspected and validated before either is consumed.
func integerDivisionOperator(c *ExecutionContext, operator string) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: %s requires an available execution context and operand stack", operator)
	}
	rightObject, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	leftObject, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	if leftObject.Kind != object.IntegerKind || rightObject.Kind != object.IntegerKind {
		return postScriptLanguageError(ErrTypeCheck, fmt.Sprintf("vm: %s requires two integers", operator))
	}
	left, err := integerOperand(leftObject, operator)
	if err != nil {
		return err
	}
	right, err := integerOperand(rightObject, operator)
	if err != nil {
		return err
	}
	if right == 0 {
		return postScriptLanguageError(ErrUndefinedResult, fmt.Sprintf("vm: %s division by zero", operator))
	}
	var result int64
	if operator == "idiv" {
		if left == math.MinInt64 && right == -1 {
			return postScriptLanguageError(ErrRangeCheck, "vm: idiv integer overflow")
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
func operatorMod(c *ExecutionContext) error  { return integerDivisionOperator(c, "mod") }

// fileOperand validates a runtime File object without consuming its operand.
func fileOperand(value object.Object, operator string) (*object.File, error) {
	if value.Kind != object.FileKind {
		return nil, fmt.Errorf("vm: %s requires a file", operator)
	}
	file, ok := value.Value.(*object.File)
	if !ok || file == nil {
		return nil, fmt.Errorf("vm: %s has malformed file operand", operator)
	}
	return file, nil
}

// operatorRead implements PostScript read: file becomes integer true, or false at EOF.
// readableFileAccess reports whether a file was opened with read permission.
// A readable file that has reached EOF is closed by readStreamByte; subsequent
// reader operators must still observe EOF rather than report an access error.
func readableFileAccess(file *object.File) bool {
	if file == nil {
		return false
	}
	access := file.Access()
	return access == object.FileReadOnly || access == object.FileReadWrite
}

func operatorRead(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: read requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	file, err := fileOperand(value, "read")
	if err != nil {
		return err
	}
	// Preserve the PostScript access check without treating a readable file
	// already closed at EOF as an access violation; repeated reads at EOF
	// continue to return false.
	if file.Access() == object.FileWriteOnly {
		return fmt.Errorf("vm: read: file is not readable")
	}
	char, readErr := readStreamByte(file, "read")
	if readErr == nil {
		if c.OperandStack.Len() >= c.OperandStack.Limit() {
			if err := file.UnreadByte(); err != nil {
				return fmt.Errorf("vm: read: restore byte after stack overflow: %w", err)
			}
			return ErrStackOverflow
		}
		c.OperandStack.values[len(c.OperandStack.values)-1] = object.Object{Kind: object.IntegerKind, Value: int64(char)}
		return c.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
	}
	if readErr == io.EOF {
		c.OperandStack.values[len(c.OperandStack.values)-1] = object.Object{Kind: object.BooleanKind, Value: false}
		return nil
	}
	return fmt.Errorf("vm: read: %w", readErr)
}

// operatorBytesAvailable replaces a readable file with its immediately
// available byte count, or -1 when the count cannot be determined / EOF was
// seen with no wrapper-level pushed-back byte.
func operatorBytesAvailable(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: bytesavailable requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	value, err := stack.Peek(0)
	if err != nil {
		return err
	}
	file, err := fileOperand(value, "bytesavailable")
	if err != nil {
		return err
	}
	available, err := file.BytesAvailable()
	if err != nil {
		return fmt.Errorf("vm: bytesavailable: %w", err)
	}
	stack.values[stack.Len()-1] = object.Object{Kind: object.IntegerKind, Value: available}
	return nil
}

// operatorWrite writes one byte. External I/O side effects cannot be rolled back.
func operatorWrite(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: write requires an available execution context and operand stack")
	}
	fileValue, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	charValue, err := c.OperandStack.Peek(1)
	if err != nil {
		return err
	}
	file, err := fileOperand(fileValue, "write")
	if err != nil {
		return err
	}
	if !file.CanWrite() {
		return fmt.Errorf("vm: write: file is not writable")
	}
	char, err := integerOperand(charValue, "write")
	if err != nil {
		return err
	}
	if char < 0 || char > 255 {
		return fmt.Errorf("vm: write byte value %d out of range [0,255]", char)
	}
	n, writeErr := file.Write([]byte{byte(char)})
	if writeErr != nil {
		return fmt.Errorf("vm: write: %w", writeErr)
	}
	if n != 1 {
		return io.ErrShortWrite
	}
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return nil
}

// operatorCloseFile closes a runtime file and consumes it only on success.
func operatorCloseFile(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: closefile requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	file, err := fileOperand(value, "closefile")
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("vm: closefile: %w", err)
	}
	_, _ = c.OperandStack.Pop()
	return nil
}

// operatorStatus replaces a file operand with whether the file remains open.
// A closed file is a normal false result, not an I/O error.
func operatorStatus(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: status requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	value, err := stack.Peek(0)
	if err != nil {
		return err
	}
	file, err := fileOperand(value, "status")
	if err != nil {
		return err
	}
	stack.values[stack.Len()-1] = object.Object{Kind: object.BooleanKind, Value: !file.IsClosed()}
	return nil
}

// operatorFlushFile flushes buffered output or discards prefetched input, then
// consumes the file only on success.
func operatorFlushFile(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: flushfile requires an available execution context and operand stack")
	}
	value, err := c.OperandStack.Peek(0)
	if err != nil {
		return err
	}
	file, err := fileOperand(value, "flushfile")
	if err != nil {
		return err
	}
	if err := file.Flush(); err != nil {
		return fmt.Errorf("vm: flushfile: %w", err)
	}
	_, _ = c.OperandStack.Pop()
	return nil
}

// readStreamByte reads one byte while distinguishing EOF from a stalled reader.
// PostScript input files close automatically when EOF is observed; reading an
// already-closed readable file also reports EOF.
func readStreamByte(file *object.File, operator string) (byte, error) {
	return readStreamByteWithEOFPolicy(file, operator, true)
}

// readStreamByteWithEOFPolicy reads one byte and optionally closes the input
// when EOF is observed. readline's CR lookahead uses closeAtEOF=false because
// EOF there only establishes that the CR is a complete line ending; it is not
// an EOF result exposed to the caller. A subsequent reader owns that EOF.
func readStreamByteWithEOFPolicy(file *object.File, operator string, closeAtEOF bool) (byte, error) {
	return readStreamByteWithEOFPolicyImpl(file, operator, closeAtEOF)
}

func readStreamByteWithEOFPolicyImpl(file *object.File, operator string, closeAtEOF bool) (byte, error) {
	if file == nil {
		return 0, fmt.Errorf("vm: %s: nil file", operator)
	}
	if file.IsClosed() {
		// A failed terminal Close is distinct from a normal close: surface
		// its original cause on subsequent operations without retrying I/O.
		if closeErr := file.CloseError(); closeErr != nil {
			return 0, fmt.Errorf("vm: %s: file is closed after close error: %w", operator, closeErr)
		}
		return 0, io.EOF
	}
	var one [1]byte
	n, err := file.Read(one[:])
	if n == 1 {
		if file.HasDeferredDataEOF() {
			file.MarkDataEOFOrigin(operator)
		}
		return one[0], nil
	}
	// Close and Read are individually synchronized by File, but the state
	// check above and Read are separate calls. If a concurrent terminal Close
	// wins that gap, normalize the resulting closed-file error to stable EOF.
	if err != nil && file.IsClosed() {
		if closeErr := file.CloseError(); closeErr != nil {
			return 0, fmt.Errorf("vm: %s: file is closed after close error: %w", operator, closeErr)
		}
		return 0, io.EOF
	}
	if err == io.EOF {
		if closeAtEOF {
			if closeErr := file.Close(); closeErr != nil {
				return 0, fmt.Errorf("vm: %s: close at EOF: %w", operator, closeErr)
			}
		} else {
			file.MarkEOFOrigin(operator)
		}
		return 0, io.EOF
	}
	if err != nil {
		return 0, err
	}
	return 0, fmt.Errorf("vm: %s: file reader made no progress", operator)
}

func isPostScriptWhitespace(value byte) bool {
	switch value {
	case 0, '\t', '\n', '\f', '\r', ' ':
		return true
	default:
		return false
	}
}

func hexNibble(value byte) (byte, bool) {
	switch {
	case value >= '0' && value <= '9':
		return value - '0', true
	case value >= 'A' && value <= 'F':
		return value - 'A' + 10, true
	case value >= 'a' && value <= 'f':
		return value - 'a' + 10, true
	default:
		return 0, false
	}
}

// operatorReadHexString decodes hexadecimal bytes into a writable PostScript
// string. It ignores non-hexadecimal bytes and pads a final odd nibble with 0.
func operatorReadHexString(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: readhexstring requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	stringValue, err := stack.Peek(0)
	if err != nil {
		return err
	}
	fileValue, err := stack.Peek(1)
	if err != nil {
		return err
	}
	file, err := fileOperand(fileValue, "readhexstring")
	if err != nil {
		return err
	}
	if !file.CanRead() && !(file.IsClosed() && readableFileAccess(file)) {
		return fmt.Errorf("vm: readhexstring: file is not readable")
	}
	if stringValue.Kind != object.StringKind {
		return fmt.Errorf("vm: readhexstring requires a string")
	}
	stringValue = normalizeRuntimeObject(stringValue)
	target, ok := stringValue.Value.(*object.String)
	if !ok || target == nil {
		return fmt.Errorf("vm: readhexstring has malformed string payload %T", stringValue.Value)
	}
	if target.Access() != object.ReadWrite {
		return postScriptLanguageError(ErrInvalidAccess, "vm: readhexstring: invalidaccess: string is not writable")
	}

	decoded := make([]byte, 0, target.Len())
	var high byte
	hasHigh := false
	// EOF padding an unmatched high nibble produces a valid final byte,
	// but does not mean the requested destination was completely filled by
	// a complete pair of input digits.
	// An empty destination is already completely filled and must succeed
	// without reading or otherwise advancing the input stream.
	filled := target.Len() == 0
	// Preserve EOF ownership from token/readline. A data+EOF result first
	// produced by this invocation is also owned here, including after partial
	// hexadecimal input or an unmatched high nibble.
	dataEOFOrigin := file.DataEOFOrigin()
	flushedEOF := file.WasFlushedToEOF()
	inheritedDeferredEOF := flushedEOF || (dataEOFOrigin != "" && dataEOFOrigin != "readhexstring")
	ownedDeferredEOF := dataEOFOrigin == "readhexstring"
	readAnyInput := false
	for len(decoded) < target.Len() {
		// Capture data+EOF before Read consumes the deferred terminal error.
		// This preserves Close-error propagation for this operation's final
		// input while leaving an upstream operator's EOF untouched.
		deferredDataEOF := file.HasDeferredDataEOF()
		value, readErr := readStreamByteWithEOFPolicy(file, "readhexstring", false)
		if readErr == io.EOF {
			observedOwnedDataEOF := deferredDataEOF && file.DataEOFOrigin() == "readhexstring"
			if !inheritedDeferredEOF && (ownedDeferredEOF || observedOwnedDataEOF || !readAnyInput) {
				if closeErr := file.Close(); closeErr != nil {
					return fmt.Errorf("vm: readhexstring: close at deferred EOF: %w", closeErr)
				}
			}
			if hasHigh {
				decoded = append(decoded, high<<4)
			}
			break
		}
		if readErr != nil {
			return readErr
		}
		readAnyInput = true
		if isPostScriptWhitespace(value) {
			continue
		}
		nibble, valid := hexNibble(value)
		if !valid {
			// PostScript readhexstring ignores every non-hexadecimal byte,
			// not only the six whitespace characters.
			continue
		}
		if !hasHigh {
			high = nibble
			hasHigh = true
			continue
		}
		decoded = append(decoded, high<<4|nibble)
		hasHigh = false
		if len(decoded) == target.Len() {
			filled = true
		}
	}
	if err := target.PutRange(0, decoded); err != nil {
		if target.Access() != object.ReadWrite {
			return postScriptLanguageErrorWithCause(ErrInvalidAccess, err, fmt.Sprintf("vm: readhexstring: invalidaccess: %v", err))
		}
		return err
	}
	substring, err := target.Slice(0, len(decoded))
	if err != nil {
		return err
	}
	base := stack.Len() - 2
	stack.values[base] = object.Object{Kind: object.StringKind, Value: substring}
	stack.values[base+1] = object.Object{Kind: object.BooleanKind, Value: filled}
	return nil
}

// readableFileString validates a readable PostScript string without consuming it.
func readableFileString(value object.Object, operator string) ([]byte, error) {
	if value.Kind != object.StringKind {
		return nil, fmt.Errorf("vm: %s requires a string", operator)
	}
	value = normalizeRuntimeObject(value)
	str, ok := value.Value.(*object.String)
	if !ok || str == nil {
		return nil, fmt.Errorf("vm: %s has malformed string payload %T", operator, value.Value)
	}
	return str.Bytes()
}

// writeFileBytes writes one complete buffer. A short write is surfaced rather
// than silently consuming operands after an incomplete external side effect.
func writeFileBytes(file *object.File, data []byte, operator string) error {
	if len(data) == 0 {
		return nil
	}
	n, err := file.WriteDiscardingUnread(data)
	if err != nil {
		return fmt.Errorf("vm: %s: %w", operator, err)
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

// operatorWriteString writes the bytes of a readable PostScript string.
func operatorWriteString(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: writestring requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	fileValue, err := stack.Peek(0)
	if err != nil {
		return err
	}
	stringValue, err := stack.Peek(1)
	if err != nil {
		return err
	}
	file, err := fileOperand(fileValue, "writestring")
	if err != nil {
		return err
	}
	if !file.CanWrite() {
		return fmt.Errorf("vm: writestring: file is not writable")
	}
	data, err := readableFileString(stringValue, "writestring")
	if err != nil {
		return err
	}
	if err := writeFileBytes(file, data, "writestring"); err != nil {
		return err
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}

// operatorWriteHexString writes a PostScript string as uppercase hexadecimal.
func operatorWriteHexString(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: writehexstring requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	fileValue, err := stack.Peek(0)
	if err != nil {
		return err
	}
	stringValue, err := stack.Peek(1)
	if err != nil {
		return err
	}
	file, err := fileOperand(fileValue, "writehexstring")
	if err != nil {
		return err
	}
	if !file.CanWrite() {
		return fmt.Errorf("vm: writehexstring: file is not writable")
	}
	data, err := readableFileString(stringValue, "writehexstring")
	if err != nil {
		return err
	}
	if len(data) > int(^uint(0)>>1)/2 {
		return fmt.Errorf("vm: writehexstring input is too large")
	}
	encoded := make([]byte, len(data)*2)
	const digits = "0123456789ABCDEF"
	for i, value := range data {
		encoded[i*2] = digits[value>>4]
		encoded[i*2+1] = digits[value&0x0f]
	}
	if err := writeFileBytes(file, encoded, "writehexstring"); err != nil {
		return err
	}
	stack.values = stack.values[:stack.Len()-2]
	return nil
}

// operatorReadString reads bytes into a writable PostScript string until it
// is full or the file reaches EOF, returning the actual-length substring.
func operatorReadString(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: readstring requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	stringValue, err := stack.Peek(0)
	if err != nil {
		return err
	}
	fileValue, err := stack.Peek(1)
	if err != nil {
		return err
	}
	file, err := fileOperand(fileValue, "readstring")
	if err != nil {
		return err
	}
	if !file.CanRead() && !(file.IsClosed() && readableFileAccess(file)) {
		return fmt.Errorf("vm: readstring: file is not readable")
	}
	if stringValue.Kind != object.StringKind {
		return fmt.Errorf("vm: readstring requires a string")
	}
	stringValue = normalizeRuntimeObject(stringValue)
	target, ok := stringValue.Value.(*object.String)
	if !ok || target == nil {
		return fmt.Errorf("vm: readstring has malformed string payload %T", stringValue.Value)
	}
	if target.Access() != object.ReadWrite {
		return postScriptLanguageError(ErrInvalidAccess, "vm: readstring: invalidaccess: string is not writable")
	}
	if target.Len() == 0 {
		return postScriptLanguageError(ErrRangeCheck, "vm: readstring: rangecheck: zero-length string")
	}

	// A deferred data+EOF condition already present at entry belongs to
	// the operator that consumed that input (for example token/readline).
	// Also recognize data+EOF first produced by this invocation: the final
	// bytes are delivered before EOF, but this operator still owns that EOF
	// and must propagate any host Close error.
	dataEOFOrigin := file.DataEOFOrigin()
	flushedEOF := file.WasFlushedToEOF()
	inheritedDeferredEOF := flushedEOF || (dataEOFOrigin != "" && dataEOFOrigin != "readstring")
	ownedDeferredEOF := dataEOFOrigin == "readstring"
	data := make([]byte, 0, target.Len())
	for len(data) < target.Len() {
		// Capture a data-bearing EOF before Read consumes its deferred error.
		// Only this operator's own final data+EOF may close after partial input.
		deferredDataEOF := file.HasDeferredDataEOF()
		value, readErr := readStreamByteWithEOFPolicy(file, "readstring", false)
		if readErr == io.EOF {
			observedOwnedDataEOF := deferredDataEOF && file.DataEOFOrigin() == "readstring"
			if !inheritedDeferredEOF && (ownedDeferredEOF || observedOwnedDataEOF || len(data) == 0) {
				if closeErr := file.Close(); closeErr != nil {
					return fmt.Errorf("vm: readstring: close at deferred EOF: %w", closeErr)
				}
			}
			break
		}
		if readErr != nil {
			return readErr
		}
		data = append(data, value)
	}
	if err := target.PutRange(0, data); err != nil {
		if target.Access() != object.ReadWrite {
			return postScriptLanguageErrorWithCause(ErrInvalidAccess, err, fmt.Sprintf("vm: readstring: invalidaccess: %v", err))
		}
		return err
	}
	substring, err := target.Slice(0, len(data))
	if err != nil {
		return err
	}
	base := stack.Len() - 2
	stack.values[base] = object.Object{Kind: object.StringKind, Value: substring}
	stack.values[base+1] = object.Object{Kind: object.BooleanKind, Value: len(data) == target.Len()}
	return nil
}

// operatorReadLine reads through LF, CR, or CRLF. A CR not followed by LF
// pushes the following byte back so the next line retains its first byte.
func operatorReadLine(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: readline requires an available execution context and operand stack")
	}
	stack := c.OperandStack
	if stack.Len() < 2 {
		return ErrStackUnderflow
	}
	stringValue, err := stack.Peek(0)
	if err != nil {
		return err
	}
	fileValue, err := stack.Peek(1)
	if err != nil {
		return err
	}
	file, err := fileOperand(fileValue, "readline")
	if err != nil {
		return err
	}
	if !file.CanRead() {
		// CanRead may lose a race with terminal Close after an earlier state
		// check. Prefer the stable closed-file result over an access error.
		if file.IsClosed() {
			return fmt.Errorf("vm: readline: file is closed")
		}
		return fmt.Errorf("vm: readline: file is not readable")
	}
	if stringValue.Kind != object.StringKind {
		return fmt.Errorf("vm: readline requires a string")
	}
	stringValue = normalizeRuntimeObject(stringValue)
	target, ok := stringValue.Value.(*object.String)
	if !ok || target == nil {
		return fmt.Errorf("vm: readline has malformed string payload %T", stringValue.Value)
	}
	if target.Access() != object.ReadWrite {
		return postScriptLanguageError(ErrInvalidAccess, "vm: readline: invalidaccess: string is not writable")
	}

	line := make([]byte, 0, target.Len())
	terminated := false
	for len(line) < target.Len() {
		value, readErr := readStreamByte(file, "readline")
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
		switch value {
		case '\n':
			terminated = true
		case '\r':
			terminated = true
			next, nextErr := readStreamByteWithEOFPolicy(file, "readline", false)
			if nextErr == nil && next != '\n' {
				if err := file.UnreadByte(); err != nil {
					return err
				}
				// The pushed-back byte belongs to readline's boundary. Preserve
				// that ownership across later string readers and their EOF.
				file.MarkEOFOrigin("readline")
			} else if nextErr != nil && nextErr != io.EOF {
				file.MarkReadLineErrorRecovery()
				return nextErr
			}
		default:
			line = append(line, value)
		}
		if terminated {
			break
		}
	}
	if !terminated && len(line) == target.Len() {
		return postScriptLanguageError(ErrRangeCheck, "vm: readline: rangecheck: string filled before line terminator")
	}
	if file.HasDeferredDataEOF() {
		file.MarkDataEOFOrigin("readline")
	}
	if err := target.PutRange(0, line); err != nil {
		if target.Access() != object.ReadWrite {
			return postScriptLanguageErrorWithCause(ErrInvalidAccess, err, fmt.Sprintf("vm: readline: invalidaccess: %v", err))
		}
		return err
	}
	substring, err := target.Slice(0, len(line))
	if err != nil {
		return err
	}
	base := stack.Len() - 2
	stack.values[base] = object.Object{Kind: object.StringKind, Value: substring}
	stack.values[base+1] = object.Object{Kind: object.BooleanKind, Value: terminated}
	return nil
}


// operatorFilter constructs a read-only file over a streaming decoder.
// Closing the returned file closes only its decoder, never the caller-owned source.
type drainingFilterReader struct {
	reader  io.ReadCloser
	source  *object.File
	drained bool
}

func (r *drainingFilterReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if err == io.EOF && !r.drained {
		r.drained = true
		_, drainErr := io.Copy(io.Discard, r.source)
		if drainErr != nil {
			return n, drainErr
		}
	}
	return n, err
}

func (r *drainingFilterReader) Close() error {
	return r.reader.Close()
}

func operatorFilter(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: filter requires an available execution context and operand stack")
	}
	if c.OperandStack.Len() < 2 {
		return ErrStackUnderflow
	}
	nameValue, _ := c.OperandStack.Peek(0)
	sourceValue, _ := c.OperandStack.Peek(1)
	if nameValue.Kind != object.LiteralNameKind {
		return postScriptLanguageError(ErrTypeCheck, "filter requires a literal filter name")
	}
	name, ok := nameValue.Value.(string)
	if !ok || name == "" {
		return postScriptLanguageError(ErrTypeCheck, "filter name is malformed")
	}
	source, err := fileOperand(sourceValue, "filter")
	if err != nil {
		return err
	}
	if !source.CanRead() {
		return postScriptLanguageError(ErrInvalidAccess, "filter source file is not readable")
	}
	var reader io.Reader
	var closer io.Closer
	switch name {
	case "ASCII85Decode":
		reader, err = filters.NewASCII85Reader(source)
	case "FlateDecode":
		var decoded io.ReadCloser
		decoded, err = filters.NewFlateReader(source)
		if err == nil {
			if c.filterKinds[source] == "ASCII85Decode" {
				draining := &drainingFilterReader{reader: decoded, source: source}
				reader, closer = draining, draining
			} else {
				reader, closer = decoded, decoded
			}
		}
	default:
		return fmt.Errorf("%w: filter %q", ErrUndefinedName, name)
	}
	if err != nil {
		return fmt.Errorf("vm: filter %s: %w", name, err)
	}
	filtered, err := object.NewFile(reader, nil, closer, object.FileReadOnly)
	if err != nil {
		if closer != nil {
			_ = closer.Close()
		}
		return fmt.Errorf("vm: filter %s: create filtered file: %w", name, err)
	}
	if c.filterKinds == nil {
		c.filterKinds = make(map[*object.File]string)
	}
	c.filterKinds[filtered] = name
	_, _ = c.OperandStack.Pop()
	_, _ = c.OperandStack.Pop()
	return c.OperandStack.Push(object.Object{Kind: object.FileKind, Value: filtered})
}
// operatorCurrentFile pushes the active input stream as a read-only file.
func operatorCurrentFile(c *ExecutionContext) error {
	if c == nil || c.OperandStack == nil {
		return fmt.Errorf("vm: currentfile requires an available execution context and operand stack")
	}
	if c.CurrentFile == nil || !c.CurrentFile.CanRead() {
		return fmt.Errorf("vm: currentfile has no active readable input stream")
	}
	return c.OperandStack.Push(object.Object{Kind: object.FileKind, Value: c.CurrentFile})
}
