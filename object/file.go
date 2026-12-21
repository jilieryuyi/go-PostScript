package object

import (
	"fmt"
	"io"
	"sync"
)

// FileAccess describes the operations permitted on a runtime PostScript file.
type FileAccess uint8

const (
	FileReadOnly FileAccess = iota
	FileWriteOnly
	FileReadWrite
)

// File is a capability-limited wrapper around host-provided I/O endpoints.
// It does not open paths or grant filesystem access by itself.
type File struct {
	mu           sync.Mutex
	reader       io.Reader
	writer       io.Writer
	closer       io.Closer
	access       FileAccess
	closed       bool
	pendingByte  byte
	hasPending   bool
	lastReadByte byte
	canUnread    bool
}

// NewFile wraps already-authorized I/O endpoints. The caller remains
// responsible for path resolution, sandbox policy, and resource limits.
func NewFile(reader io.Reader, writer io.Writer, closer io.Closer, access FileAccess) (*File, error) {
	if access > FileReadWrite {
		return nil, fmt.Errorf("object: invalid file access mode %d", access)
	}
	if (access == FileReadOnly || access == FileReadWrite) && reader == nil {
		return nil, fmt.Errorf("object: readable file requires a reader")
	}
	if (access == FileWriteOnly || access == FileReadWrite) && writer == nil {
		return nil, fmt.Errorf("object: writable file requires a writer")
	}
	return &File{reader: reader, writer: writer, closer: closer, access: access}, nil
}

// Access returns the file's immutable access mode.
func (f *File) Access() FileAccess {
	if f == nil {
		return FileReadOnly
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.access
}

// CanRead reports whether the open file currently permits reading.
func (f *File) CanRead() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.closed && f.reader != nil && (f.access == FileReadOnly || f.access == FileReadWrite)
}

// CanWrite reports whether the open file currently permits writing.
func (f *File) CanWrite() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.closed && f.writer != nil && (f.access == FileWriteOnly || f.access == FileReadWrite)
}

// IsClosed reports whether Close has been called.
func (f *File) IsClosed() bool {
	if f == nil {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

// Read reads from a readable file. The file lock serializes I/O and Close.
func (f *File) Read(p []byte) (int, error) {
	if f == nil {
		return 0, fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return 0, fmt.Errorf("object: file is closed")
	}
	if f.access == FileWriteOnly || f.reader == nil {
		return 0, fmt.Errorf("object: file is not readable")
	}
	if len(p) == 0 {
		return 0, nil
	}
	if !f.hasPending {
		n, err := f.reader.Read(p)
		f.canUnread = n > 0
		if n > 0 {
			f.lastReadByte = p[n-1]
		}
		return n, err
	}
	p[0] = f.pendingByte
	f.hasPending = false
	if len(p) == 1 {
		f.lastReadByte = p[0]
		f.canUnread = true
		return 1, nil
	}
	n, err := f.reader.Read(p[1:])
	f.lastReadByte = p[n]
	f.canUnread = true
	return n + 1, err
}

// UnreadByte makes one previously read byte available to the next Read.
// It is intended for stream operators that must distinguish CR, LF, and CRLF.
func (f *File) UnreadByte(value byte) error {
	if f == nil {
		return fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return fmt.Errorf("object: file is closed")
	}
	if f.access == FileWriteOnly || f.reader == nil {
		return fmt.Errorf("object: file is not readable")
	}
	if f.hasPending {
		return fmt.Errorf("object: file already has an unread byte")
	}
	if !f.canUnread || value != f.lastReadByte {
		return fmt.Errorf("object: byte does not match the most recently read byte")
	}
	f.pendingByte = value
	f.hasPending = true
	f.canUnread = false
	return nil
}

// Write writes to a writable file. The file lock serializes I/O and Close.
func (f *File) Write(p []byte) (int, error) {
	if f == nil {
		return 0, fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return 0, fmt.Errorf("object: file is closed")
	}
	if f.access == FileReadOnly || f.writer == nil {
		return 0, fmt.Errorf("object: file is not writable")
	}
	f.canUnread = false
	return f.writer.Write(p)
}

// Close closes the underlying resource once. A nil closer still transitions
// the wrapper to closed, which is useful for bounded in-memory streams.
func (f *File) Close() error {
	if f == nil {
		return fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return fmt.Errorf("object: file is already closed")
	}
	f.closed = true
	if f.closer != nil {
		return f.closer.Close()
	}
	return nil
}
