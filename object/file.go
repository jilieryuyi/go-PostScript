package object

import (
	"errors"
	"fmt"
	"io"
	"reflect"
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
	sharedIO     bool
	closed       bool
	closeErr     error
	eof          bool
	pendingErr   error
	pendingDataEOF bool
	observedDataEOF bool
	dataEOFOrigin string
	flushEOF bool
	pendingByte  byte
	hasPending   bool
	pendingCanUnread bool
	pendingUnreadRevoked bool
	lastReadUnreadRevoked bool
	coalescePending bool
	literalizeNextToken bool
	lastReadByte byte
	canUnread    bool
}

// isNilFileEndpoint detects both nil interfaces and interfaces containing
// nil-able typed values. I/O endpoints are caller-provided and must not defer
// a typed-nil dereference until the first operation.
func isNilFileEndpoint(endpoint any) bool {
	if endpoint == nil {
		return true
	}
	value := reflect.ValueOf(endpoint)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// sameFileEndpoint reports whether the readable and writable capabilities
// refer to the same host endpoint. Pointer identity is checked explicitly so
// shared ReadWrite streams retain their ordering and deferred-error semantics.
func sameFileEndpoint(reader io.Reader, writer io.Writer) bool {
	if isNilFileEndpoint(reader) || isNilFileEndpoint(writer) {
		return false
	}
	readerValue := reflect.ValueOf(reader)
	writerValue := reflect.ValueOf(writer)
	if readerValue.Type() != writerValue.Type() {
		return false
	}
	if readerValue.Kind() == reflect.Ptr {
		return readerValue.Pointer() == writerValue.Pointer()
	}
	if !readerValue.Type().Comparable() {
		return false
	}
	return readerValue.Interface() == writerValue.Interface()
}

// NewFile wraps already-authorized I/O endpoints. The caller remains
// responsible for path resolution, sandbox policy, and resource limits.
func NewFile(reader io.Reader, writer io.Writer, closer io.Closer, access FileAccess) (*File, error) {
	if access > FileReadWrite {
		return nil, fmt.Errorf("object: invalid file access mode %d", access)
	}
	if (access == FileReadOnly || access == FileReadWrite) && isNilFileEndpoint(reader) {
		return nil, fmt.Errorf("object: readable file requires a reader")
	}
	if (access == FileWriteOnly || access == FileReadWrite) && isNilFileEndpoint(writer) {
		return nil, fmt.Errorf("object: writable file requires a writer")
	}
	// A typed-nil optional closer behaves like an absent closer; retaining it
	// would defer a nil-pointer panic until Close is called.
	if isNilFileEndpoint(closer) {
		closer = nil
	}
	sharedIO := sameFileEndpoint(reader, writer)
	return &File{reader: reader, writer: writer, closer: closer, access: access, sharedIO: sharedIO}, nil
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

// CloseError reports the terminal error returned by the Close operation.
// It remains available after the host endpoints have been released.
func (f *File) CloseError() error {
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closeErr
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

	// A reader may legally return data and an error together. Deliver the data
	// first and retain the error for the next call so stream operators cannot
	// accidentally discard a one-shot error while processing the final bytes.
	if f.hasPending {
		p[0] = f.pendingByte
		f.hasPending = false
		f.lastReadByte = p[0]
		// Delivering the queued byte establishes a fresh logical read
		// position. Its eligibility must not be inherited from the stale
		// pre-write snapshot: the byte has now been consumed by this Read.
		f.lastReadUnreadRevoked = f.pendingUnreadRevoked
		f.canUnread = !f.lastReadUnreadRevoked
		f.pendingCanUnread = false
		f.pendingUnreadRevoked = false
		// A Discard-side invalidation must survive delivery of the queued
		// byte; ordinary Write invalidation does not, because consuming the
		// byte establishes a fresh logical read position.

		// A shared endpoint normally returns pushback alone so newly
		// appended bytes remain ordered on the next Read. When a write or
		// writer Flush explicitly reopened an EOF epoch, coalescePending
		// permits this read to append those newly published bytes. Independent
		// readers may use the remaining buffer for ordinary read-ahead.
		if f.pendingErr != nil || f.eof || len(p) == 1 || (f.sharedIO && !f.coalescePending) {
			f.coalescePending = false
			return 1, nil
		}
		n, err := f.reader.Read(p[1:])
		if n < 0 || n > len(p)-1 {
			countErr := fmt.Errorf("object: reader returned invalid count %d for buffer length %d", n, len(p)-1)
			f.pendingByte = p[0]
			f.hasPending = true
			f.canUnread = false
			f.pendingCanUnread = false
			f.pendingUnreadRevoked = true
			if err != nil {
				return 0, errors.Join(countErr, err)
			}
			return 0, countErr
		}
		// A zero-byte, nil-error read made no progress; retain the
		// coalescing permission so the next Read can still collect bytes
		// published in the reopened shared-endpoint EOF epoch.
		if n > 0 || err != nil {
			f.coalescePending = false
		}
		if n > 0 {
			f.lastReadByte = p[n]
			f.lastReadUnreadRevoked = false
			f.canUnread = true
		}
		if err != nil {
			f.pendingErr = err
			f.pendingDataEOF = err == io.EOF
			if err == io.EOF {
				f.observedDataEOF = true
				f.eof = true
			}
		}
		return n + 1, nil
	}

	if f.pendingErr != nil {
		err := f.pendingErr
		f.pendingErr = nil
		// Keep observedDataEOF sticky after delivering the deferred EOF: a later
		// operator must know that this terminal condition was inherited.
		// A shared ReadWrite endpoint may receive new bytes after EOF. Keep
		// the last successfully read byte eligible for UnreadByte so callers
		// can preserve their position before a subsequent shared write.
		if err != io.EOF || !f.sharedIO {
			f.canUnread = false
		}
		if err == io.EOF {
			f.eof = true
			// The caller has now observed the deferred data-bearing EOF.
			// Do not keep reporting it as pending to BytesAvailable.
			f.pendingDataEOF = false
		}
		return 0, err
	}
	// Once EOF has been observed, do not consult a non-conforming or
	// one-shot reader again; the exhausted state is stable.
	if f.eof {
		// Shared ReadWrite endpoints may be appended to after EOF. Preserve
		// the last successful byte for UnreadByte until a write or another
		// non-EOF read supersedes it.
		if !f.sharedIO {
			f.canUnread = false
		}
		return 0, io.EOF
	}

	n, err := f.reader.Read(p)
	if n < 0 || n > len(p) {
		// A failed read cannot leave the previous successful byte eligible
		// for UnreadByte; otherwise callers could replay stale input.
		f.canUnread = false
		countErr := fmt.Errorf("object: reader returned invalid count %d for buffer length %d", n, len(p))
		if err != nil {
			return 0, errors.Join(countErr, err)
		}
		return 0, countErr
	}
	// A shared pushback coalescing window lasts only until the next
	// underlying read makes progress or reports a terminal/error result.
	// Preserve it across 0, nil so a later Read can still collect appended
	// bytes, but do not leave it armed after those bytes have been consumed.
	if f.coalescePending && (n > 0 || err != nil) {
		f.coalescePending = false
	}
	if n > 0 {
		f.lastReadByte = p[n-1]
		f.lastReadUnreadRevoked = false
		f.canUnread = true
		if err != nil {
			f.pendingErr = err
			f.pendingDataEOF = err == io.EOF
			if err == io.EOF {
				f.observedDataEOF = true
				f.eof = true
			}
			return n, nil
		}
		return n, nil
	}
	// A read that returns no byte supersedes the previous successful read;
	// UnreadByte must not replay a byte across an intervening error or empty read.
	f.canUnread = false
	if err == io.EOF {
		f.eof = true
	}
	return n, err
}

// BytesAvailable reports immediately readable bytes when the underlying
// reader can determine that count without blocking. A wrapper-level pushed-back
// byte is included even after EOF has been observed. It returns -1 when EOF has
// been observed with no pushed-back byte or availability cannot be determined.
func (f *File) BytesAvailable() (int64, error) {
	if f == nil {
		return -1, fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return -1, fmt.Errorf("object: file is closed")
	}
	if f.access == FileWriteOnly || f.reader == nil {
		return -1, fmt.Errorf("object: file is not readable")
	}
	// A deferred EOF has not yet been observed by the caller. Continue to
	// report the underlying reader's known availability (including zero);
	// only the subsequent zero-byte Read that returns EOF makes exhaustion
	// observable to BytesAvailable.
	// Once EOF has been fully observed or Flush has drained the input,
	// underlying Len/Buffered methods may still report zero.
	if f.eof && f.pendingErr == nil && !f.hasPending && !f.pendingDataEOF {
		return -1, nil
	}
	// A successful Flush records EOF as a pending terminal result for the
	// next Read, but unlike a data-bearing deferred EOF it has already
	// discarded every wrapper byte and revoked UnreadByte eligibility.
	if f.eof && f.pendingErr == io.EOF && !f.pendingDataEOF && !f.hasPending {
		return -1, nil
	}
	// A data-bearing EOF is deferred until the caller asks for another
	// byte. While that EOF is pending, report the underlying reader's known
	// availability (often zero) rather than treating EOF as already observed.
	if f.eof && f.pendingErr != io.EOF && !f.pendingDataEOF {
		if f.hasPending {
			return 1, nil
		}
		return -1, nil
	}
	// A data-bearing EOF observed by read remains indeterminate after its
	// final pushed-back byte is consumed. Token may mark ownership either while
	// returning its final delimiter byte or at the token boundary; an empty
	// origin is therefore treated as the just-completed token's deferred EOF.
	if f.pendingDataEOF && f.pendingErr == io.EOF && !f.hasPending && f.dataEOFOrigin != "token" && f.dataEOFOrigin != "" {
		return -1, nil
	}
	// A deferred non-EOF error is delivered before the underlying reader is
	// consulted again. Bytes behind that error are therefore not immediately
	// readable until the caller has observed the error.
	if f.pendingErr != nil && f.pendingErr != io.EOF {
		if f.hasPending {
			return 1, nil
		}
		return 0, nil
	}
	available := -1
	if reader, ok := f.reader.(interface{ Len() int }); ok {
		available = reader.Len()
	}
	// Prefer Len when it reports a usable count, but allow Buffered to
	// provide a count when a reader exposes both interfaces and Len reports
	// an unknown (negative) value.
	if available < 0 {
		if reader, ok := f.reader.(interface{ Buffered() int }); ok {
			available = reader.Buffered()
		}
	}
	if available < 0 {
		if f.hasPending {
			return 1, nil
		}
		return -1, nil
	}
	count := int64(available)
	if f.hasPending && count < int64(^uint64(0)>>1) {
		count++
	}
	return count, nil
}

// UnreadByte makes one previously read byte available to the next Read.
// It is intended for stream operators that must distinguish CR, LF, and CRLF.
func (f *File) UnreadByte() error {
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
	if !f.canUnread || f.lastReadUnreadRevoked {
		return fmt.Errorf("object: no byte is available to unread")
	}
	f.pendingByte = f.lastReadByte
	f.hasPending = true
	f.pendingCanUnread = f.canUnread
	f.pendingUnreadRevoked = false
	f.coalescePending = false
	// Keep the last-read byte eligible for a subsequent unread after the
	// pushed-back byte is consumed. hasPending prevents duplicate pushback
	// while the byte is already queued.
	return nil
}

// Write writes to a writable file. The file lock serializes I/O and Close.
func (f *File) Write(p []byte) (int, error) {
	return f.write(p, false)
}

// WriteDiscardingUnread writes bytes and, when at least one byte is committed,
// discards a wrapper-level pushed-back byte on a shared endpoint. Stream
// operators use this when output changes the logical read position.
func (f *File) WriteDiscardingUnread(p []byte) (int, error) {
	return f.write(p, true)
}

func (f *File) write(p []byte, discardUnread bool) (int, error) {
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
	// A zero-length write is a no-op and must not invalidate read-side
	// UnreadByte eligibility on a shared ReadWrite endpoint.
	if len(p) == 0 {
		return 0, nil
	}
	// Discard-unread writes revoke UnreadByte eligibility as soon as the
	// attempt begins, even if the writer later reports an invalid count.
	// Ordinary writes defer this transition until the count is validated.
	if discardUnread {
		f.canUnread = false
		f.pendingCanUnread = false
		if f.hasPending {
			f.pendingUnreadRevoked = true
		}
	}
	n, err := f.writer.Write(p)
	if n < 0 || n > len(p) {
		// An invalid result cannot describe committed bytes. For an
		// independent host writer, however, the write attempt still ends
		// the preceding read history. A shared endpoint keeps its read-side
		// state intact because no valid write progress was reported.
		if !f.sharedIO {
			f.canUnread = false
		}
		countErr := fmt.Errorf("object: writer returned invalid count %d for buffer length %d", n, len(p))
		if err != nil {
			return 0, errors.Join(countErr, err)
		}
		return 0, countErr
	}
	// A valid write attempt invalidates UnreadByte eligibility, even when
	// the endpoint reports zero progress or a write error. A queued pushback
	// byte remains deliverable, but must not later restore the pre-write
	// host-read history when it is consumed.
	f.canUnread = false
	f.pendingCanUnread = false
	if f.hasPending {
		// A valid write attempt changes the shared endpoint's logical input
		// history even when it makes no host-side progress. Keep queued
		// pushback deliverable, but do not let its delivery revive the
		// pre-write UnreadByte snapshot.
		f.pendingUnreadRevoked = true
	}
	if !f.sharedIO || (discardUnread && n > 0) {
		f.hasPending = false
		f.coalescePending = false
		f.pendingCanUnread = false
	}
	// A positive write to the same endpoint appends input after any
	// wrapper-level pushback. Permit a larger Read to return both in stream
	// order; if the underlying read also reports an error, Read defers that
	// error until the returned data has been consumed.
	if n > 0 && f.sharedIO {
		if f.hasPending {
			f.coalescePending = true
		}
		f.eof = false
		// New shared-endpoint input begins a fresh EOF ownership epoch,
		// even when the previous deferred EOF has already been delivered.
		f.observedDataEOF = false
		f.dataEOFOrigin = ""
		f.flushEOF = false
		if f.pendingErr == io.EOF {
			f.pendingErr = nil
			f.pendingDataEOF = false
		}
	}
	if n < len(p) && err == nil {
		return n, io.ErrShortWrite
	}
	return n, err
}

// Flush commits pending output for writable files. For readable files it
// discards pending wrapper input and reads through EOF without closing the file,
// matching PostScript flushfile semantics.
func (f *File) Flush() error {
	if f == nil {
		return fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return fmt.Errorf("object: file is closed")
	}

	// Flush output first for ReadWrite files. Input flushfile then discards
	// buffered input and drains the remaining stream through EOF.
	if f.access == FileWriteOnly || f.access == FileReadWrite {
		if f.writer == nil {
			return fmt.Errorf("object: file is not writable")
		}
		if flusher, ok := f.writer.(interface{ Flush() error }); ok {
			flushErr := flusher.Flush()
			// Flush may publish data before returning an error. For a shared
			// endpoint, invalidate stale read-side EOF regardless of the result
			// so callers can still read any bytes the writer made visible.
			if f.sharedIO {
				// A shared writer Flush may publish staged input even when it
				// returns an error. Without a queued pushback byte, that
				// publication supersedes the previous host-read history.
				// Preserve eligibility only for the still-queued pushback,
				// whose delivery remains ordered ahead of published bytes.
				if !f.hasPending {
					f.canUnread = false
				}
				if f.hasPending && (f.eof || f.pendingErr == io.EOF) {
					f.coalescePending = true
				}
				// A shared writer flush may publish a new input epoch even when
				// EOF was already delivered by an earlier Read. Reset all EOF
				// ownership metadata unconditionally; otherwise the new bytes
				// inherit the previous operator's terminal-EOF ownership.
				f.eof = false
				f.observedDataEOF = false
				f.dataEOFOrigin = ""
				f.flushEOF = false
				if f.pendingErr == io.EOF {
					f.pendingErr = nil
					f.pendingDataEOF = false
				}
			}
			if flushErr != nil {
				return flushErr
			}
		}
	}
	if f.access == FileReadOnly || f.access == FileReadWrite {
		if f.reader == nil {
			return fmt.Errorf("object: file is not readable")
		}
		// A deferred non-EOF error belongs to the next Read, not to Flush.
		// Keep it pending until the caller observes it; probing the reader here
		// could consume bytes behind the error and silently lose them. A later
		// Flush can drain input after Read has delivered the deferred error.
		if f.pendingErr != nil && f.pendingErr != io.EOF {
			// The deferred host error predates this input drain. It blocks
			// Flush before any new bytes can be consumed, so the previous
			// UnreadByte history is no longer eligible even if its pushed-back
			// byte remains queued for delivery.
			f.canUnread = false
			if f.hasPending {
				f.pendingCanUnread = false
				f.pendingUnreadRevoked = true
			}
			return f.pendingErr
		}
		if f.pendingErr != io.EOF && !f.eof {
			// Discard already-prefetched bytes first, then drain the remaining
			// input. Keep wrapper state until every discard step succeeds.
			// The queued snapshot is meaningful only while the matching host-read
			// history is still current. Writes and other endpoint transitions
			// revoke canUnread even if an older snapshot survived.
			preserveQueuedPushbackUnread := f.hasPending && f.pendingCanUnread && f.canUnread
			if reader, ok := f.reader.(interface {
				Buffered() int
				Discard(int) (int, error)
			}); ok {
				buffered := reader.Buffered()
				if buffered < 0 {
					// An invalid host count makes the reader's current
					// position unknowable; do not retain stale unread history.
					f.canUnread = false
					f.pendingCanUnread = false
					if f.hasPending {
						f.pendingUnreadRevoked = true
					}
					return fmt.Errorf("object: reader reported invalid buffered count %d", buffered)
				}
				if buffered > 0 {
					discarded, err := reader.Discard(buffered)
					if discarded < 0 || discarded > buffered {
						// The host may have advanced despite reporting an
						// impossible count, so both host-read and queued-byte
						// unread snapshots are stale. Keep the byte queued, but
						// do not let its later delivery restore stale eligibility.
						f.canUnread = false
						f.pendingCanUnread = false
						if f.hasPending {
							f.pendingUnreadRevoked = true
						}
						countErr := fmt.Errorf("object: reader discarded invalid count %d for requested length %d", discarded, buffered)
						if err != nil {
							return errors.Join(countErr, err)
						}
						return countErr
					}
					if discarded > 0 {
						// Discard advances the same host input history from which
						// the last byte was read. The queued wrapper byte remains
						// deliverable, but its old host-read history is no longer
						// eligible for another UnreadByte.
						f.canUnread = false
						f.pendingCanUnread = false
						if f.hasPending { f.pendingUnreadRevoked = true }
					}
					if err != nil {
						return err
					}
					if discarded == 0 {
						// A positive short Discard is partial progress and can be
						// followed by a drain Read. Zero progress cannot establish
						// that the buffered prefix was consumed; stop here so the
						// caller can retry without consuming bytes behind it.
						return io.ErrUnexpectedEOF
					}
					if discarded < buffered && f.hasPending && preserveQueuedPushbackUnread {
						// When a still-unread-eligible wrapper byte is queued,
						// stop after partial host progress. The caller can consume
						// that byte before a later Flush advances the remaining
						// host input; do not read past the partial boundary.
						return io.ErrUnexpectedEOF
					}
					// A valid short Discard with progress is not an error when
					// no eligible wrapper pushback is waiting; continue draining
					// so data+non-EOF-error reads are preserved.
				}
			}
			// Preserve the pre-drain unread history only if the first host
			// read aborts with a non-EOF error while wrapper pushback remains
			// queued. Once any drain step succeeds, that history is stale.
			preservePushbackUnread := f.hasPending && f.canUnread
			drainAdvanced := false
			buffer := make([]byte, 32*1024)
			emptyReads := 0
			for {
				n, readErr := f.reader.Read(buffer)
				if n < 0 || n > len(buffer) {
					// An impossible count leaves host-reader progress
					// unknowable; invalidate any previously read byte.
					f.canUnread = false
					if f.hasPending {
						f.pendingCanUnread = false
						f.pendingUnreadRevoked = true
					}
					countErr := fmt.Errorf("object: reader returned invalid count %d for buffer length %d", n, len(buffer))
					if readErr != nil {
						return errors.Join(countErr, readErr)
					}
					return countErr
				}
				if n > 0 {
					emptyReads = 0
					// Only a successful drain step advances the logical input
					// history. If the host returns data with a non-EOF error,
					// Flush aborts and must preserve the queued pushback state
					// for a retry.
					if readErr == nil || readErr == io.EOF {
						f.canUnread = false
						if f.hasPending {
							f.pendingCanUnread = false
							f.pendingUnreadRevoked = true
						}
						drainAdvanced = true
					} else if !preservePushbackUnread || !f.hasPending {
						// Data returned with a non-EOF error still advances the
						// host reader. Preserve the prior unread eligibility only
						// when its pushed-back byte remains queued for delivery.
						f.canUnread = false
					}
				} else if !f.hasPending {
					// An empty host read supersedes the previous successful
					// read just as it does in File.Read.
					f.canUnread = false
				}
				if readErr == io.EOF {
					f.eof = true
					break
				}
				if readErr != nil {
					if readErr != io.EOF && !drainAdvanced && preservePushbackUnread && f.hasPending {
						f.canUnread = true
					}
					return readErr
				}
				if n == 0 {
					emptyReads++
					if emptyReads >= 100 {
						return io.ErrNoProgress
					}
				}
			}
		}
		// A successful input Flush has consumed the stream through EOF (or
		// inherited an already-observed EOF). Record that terminal state
		// explicitly even for shared readers whose writer-side Flush changed
		// the prior EOF state. The next Read uses the stable eof fast path.
		f.eof = true
		// Keep the terminal result explicit until the next Read observes it.
		// This distinguishes a completed input Flush from a data-bearing EOF
		// that is still deferred behind a byte eligible for UnreadByte.
		f.pendingErr = io.EOF
		f.pendingDataEOF = false
		// The EOF produced by flushfile belongs to the flush operation.
		// Later read operators must report it without claiming ownership
		// or closing the still-open file as if they had reached EOF directly.
		if f.dataEOFOrigin == "" {
			f.dataEOFOrigin = "flushfile"
		}
		f.flushEOF = true
		f.hasPending = false
		f.coalescePending = false
		f.canUnread = false
		f.pendingCanUnread = false
	}
	return nil
}

// HasCloser reports whether this file owns a host resource that can be closed.
// Token's terminal-EOF handling closes owned resources, while in-memory readers
// without a closer remain logically open after returning false.
func (f *File) HasCloser() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.closed && f.closer != nil
}

// HasDeferredDataEOF reports whether the underlying reader returned data and
// io.EOF together and that terminal error is still waiting to be delivered.
// A pushed-back byte does not clear this state: the deferred EOF remains
// pending behind that byte. It deliberately excludes EOF recorded by Flush,
// which discards input rather than deferring an EOF alongside a byte.
func (f *File) HasDeferredDataEOF() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.closed && f.pendingDataEOF && f.pendingErr == io.EOF
}

// MarkDataEOFOrigin records which stream operator received the final data
// byte together with io.EOF. The marker survives delivery of the deferred EOF
// so a later invocation of that same operator can finish its read lifecycle.
func (f *File) MarkDataEOFOrigin(operator string) {
	if f == nil || operator == "" {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed && f.pendingDataEOF && f.pendingErr == io.EOF && f.dataEOFOrigin == "" {
		f.dataEOFOrigin = operator
	}
}

// WasFlushedToEOF reports whether successful input Flush established the current EOF.
// This explicit state survives later EOF observers and is cleared when shared input is renewed.
func (f *File) WasFlushedToEOF() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.closed && f.flushEOF
}

// MarkEOFOrigin records an operator that intentionally observes EOF without
// closing the file (for example readline's CR lookahead).
func (f *File) MarkEOFOrigin(operator string) {
	if f == nil || operator == "" {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed && f.dataEOFOrigin == "" {
		f.dataEOFOrigin = operator
	}
}

// DataEOFOrigin reports the operator that first observed the terminal EOF
// in the current input epoch.
func (f *File) DataEOFOrigin() string {
	if f == nil {
		return ""
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return ""
	}
	return f.dataEOFOrigin
}

// MarkReadLineErrorRecovery marks the next file token as a literal name when
// readline aborts during CR lookahead. This prevents a partially consumed line
// boundary from turning the recovery token into an executable operator.
func (f *File) MarkReadLineErrorRecovery() {
	if f == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed {
		f.literalizeNextToken = true
	}
}

// ConsumeReadLineErrorRecovery reports and clears the pending readline recovery
// marker. It is consumed only when a subsequent token is successfully scanned.
func (f *File) ConsumeReadLineErrorRecovery() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed || !f.literalizeNextToken {
		return false
	}
	f.literalizeNextToken = false
	return true
}

// HasPendingByte reports whether a byte pushed back by UnreadByte is waiting
// to be consumed. String readers use this to preserve the upstream operator's
// ownership when they begin by consuming a readline/token pushback byte.
func (f *File) HasPendingByte() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.closed && f.hasPending
}

// Close flushes pending output before closing the underlying resource. The
// resource is closed even when flushing fails, and both errors are preserved.
func (f *File) Close() error {
	if f == nil {
		return fmt.Errorf("object: nil file")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	// PostScript closefile is a no-op for an already closed file.
	if f.closed {
		return nil
	}

	var flushErr error
	if f.access == FileWriteOnly || f.access == FileReadWrite {
		if flusher, ok := f.writer.(interface{ Flush() error }); ok {
			flushErr = flusher.Flush()
		}
	}

	// Close is terminal even when Flush or the underlying Close reports an
	// error. Still attempt the underlying close to avoid leaking the resource.
	f.closed = true
	var closeErr error
	if f.closer != nil {
		closeErr = f.closer.Close()
	}

	// A closed File no longer needs to retain host endpoints or buffered
	// wrapper state. Release them even when Flush or Close failed.
	f.reader = nil
	f.writer = nil
	f.closer = nil
	f.sharedIO = false
	f.eof = false
	f.pendingErr = nil
	f.pendingDataEOF = false
	f.observedDataEOF = false
	f.dataEOFOrigin = ""
	f.flushEOF = false
	f.pendingByte = 0
	f.hasPending = false
	f.coalescePending = false
	f.pendingCanUnread = false
	f.literalizeNextToken = false
	f.lastReadByte = 0
	f.canUnread = false

	if flushErr != nil && closeErr != nil {
		f.closeErr = errors.Join(flushErr, closeErr)
	} else if flushErr != nil {
		f.closeErr = flushErr
	} else {
		f.closeErr = closeErr
	}
	return f.closeErr
}
