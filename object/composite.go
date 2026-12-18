package object

import "fmt"

// Access describes runtime access permissions for composite objects.
type Access uint8

const (
	ReadWrite Access = iota
	ReadOnly
	ExecuteOnly
	NoAccess
)

// Array is a mutable, reference-backed sequence of PostScript objects.
// Copies of an Array value share the same backing storage.
type Array struct {
	values []Object
	access Access
}

// NewArray creates an array with the requested length, initialized with null objects.
func NewArray(length int) (*Array, error) {
	if length < 0 {
		return nil, fmt.Errorf("object: negative array length %d", length)
	}
	return &Array{values: make([]Object, length), access: ReadWrite}, nil
}

// ArrayFrom creates an array initialized from values. The input slice is copied.
func ArrayFrom(values []Object) *Array {
	return &Array{values: append([]Object(nil), values...), access: ReadWrite}
}

// Len returns the number of elements.
func (a *Array) Len() int {
	if a == nil { return 0 }
	return len(a.values)
}

// CanExecute reports whether execution is permitted.\nfunc (a *Array) CanExecute() bool {\n\treturn a != nil && (a.access == ReadWrite || a.access == ExecuteOnly)\n}\n\n// Access returns the current access permission.
func (a *Array) Access() Access {
	if a == nil { return ReadOnly }
	return a.access
}

// SetAccess changes access permissions.
func (a *Array) SetAccess(access Access) error {
	if a == nil { return fmt.Errorf("object: nil array") }
	if access > WriteOnly { return fmt.Errorf("object: invalid access mode %d", access) }
	if !accessCanRestrict(a.access, access) {
		return fmt.Errorf("object: array access cannot be increased from %d to %d", a.access, access)
	}
	a.access = access
	return nil
}

// Get returns the element at index.
func (a *Array) Get(index int) (Object, error) {
	if a == nil { return Object{}, fmt.Errorf("object: nil array") }
	if a.access == WriteOnly { return Object{}, fmt.Errorf("object: array is write-only") }
	if index < 0 || index >= len(a.values) { return Object{}, fmt.Errorf("object: array index %d out of range [0,%d)", index, len(a.values)) }
	return a.values[index], nil
}

// Put replaces the element at index.
func (a *Array) Put(index int, value Object) error {
	if a == nil { return fmt.Errorf("object: nil array") }
	if a.access != ReadWrite { return fmt.Errorf("object: array is not writable") }
	if index < 0 || index >= len(a.values) { return fmt.Errorf("object: array index %d out of range [0,%d)", index, len(a.values)) }
	a.values[index] = value
	return nil
}

// Slice returns a new array containing values in [start,end).
func (a *Array) Slice(start, end int) (*Array, error) {
	if a == nil { return nil, fmt.Errorf("object: nil array") }
	if a.access == WriteOnly { return nil, fmt.Errorf("object: array is write-only") }
	if start < 0 || end < start || end > len(a.values) {
		return nil, fmt.Errorf("object: invalid array slice [%d,%d) for length %d", start, end, len(a.values))
	}
	return &Array{values: append([]Object(nil), a.values[start:end]...), access: ReadWrite}, nil
}

// Values returns a detached snapshot of the array elements.
func (a *Array) Values() ([]Object, error) {
	if a == nil { return nil, fmt.Errorf("object: nil array") }
	if a.access == WriteOnly { return nil, fmt.Errorf("object: array is write-only") }
	return append([]Object(nil), a.values...), nil
}

// String is a mutable byte string. Copies of a String value share backing storage.
type String struct {
	bytes []byte
	access Access
}

// NewString creates a mutable string by copying data.
func NewString(data []byte) *String {
	return &String{bytes: append([]byte(nil), data...), access: ReadWrite}
}

// StringFromText creates a string from UTF-8 source text.
func StringFromText(text string) *String {
	return NewString([]byte(text))
}

// Len returns the byte length, not the rune count.
func (s *String) Len() int {
	if s == nil { return 0 }
	return len(s.bytes)
}

// CanExecute reports whether execution is permitted.\nfunc (s *String) CanExecute() bool {\n\treturn s != nil && (s.access == ReadWrite || s.access == ExecuteOnly)\n}\n\n// Access returns the current access permission.
func (s *String) Access() Access {
	if s == nil { return ReadOnly }
	return s.access
}

// SetAccess changes access permissions.
func (s *String) SetAccess(access Access) error {
	if s == nil { return fmt.Errorf("object: nil string") }
	if access > WriteOnly { return fmt.Errorf("object: invalid access mode %d", access) }
	if !accessCanRestrict(s.access, access) {
		return fmt.Errorf("object: string access cannot be increased from %d to %d", s.access, access)
	}
	s.access = access
	return nil
}

// Get returns the byte at index.
func (s *String) Get(index int) (byte, error) {
	if s == nil { return 0, fmt.Errorf("object: nil string") }
	if s.access == WriteOnly { return 0, fmt.Errorf("object: string is write-only") }
	if index < 0 || index >= len(s.bytes) { return 0, fmt.Errorf("object: string index %d out of range [0,%d)", index, len(s.bytes)) }
	return s.bytes[index], nil
}

// Put replaces the byte at index.
func (s *String) Put(index int, value byte) error {
	if s == nil { return fmt.Errorf("object: nil string") }
	if s.access != ReadWrite { return fmt.Errorf("object: string is not writable") }
	if index < 0 || index >= len(s.bytes) { return fmt.Errorf("object: string index %d out of range [0,%d)", index, len(s.bytes)) }
	s.bytes[index] = value
	return nil
}

// Bytes returns a detached byte snapshot.
func (s *String) Bytes() ([]byte, error) {
	if s == nil { return nil, fmt.Errorf("object: nil string") }
	if s.access == WriteOnly { return nil, fmt.Errorf("object: string is write-only") }
	return append([]byte(nil), s.bytes...), nil
}

// Text returns the byte contents as a Go string.
func (s *String) Text() (string, error) {
	data, err := s.Bytes()
	if err != nil { return "", err }
	return string(data), nil
}

func accessCanRestrict(current, next Access) bool {
	allowsRead := func(access Access) bool { return access != WriteOnly }
	allowsWrite := func(access Access) bool { return access != ReadOnly }
	return (!allowsRead(next) || allowsRead(current)) && (!allowsWrite(next) || allowsWrite(current))
}
