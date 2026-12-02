package relayrun

import (
	"os"
	"sync"
	"time"
	"unicode/utf8"
)

// consoleTextWriter normalizes the child's output for the terminal window. Modern CLIs write
// UTF-8, legacy Windows tools write the system ANSI code page (GBK on Chinese systems); the console
// must receive one consistent encoding. The raw log files are written separately and keep the
// original bytes.
//
// The encoding is detected per stream and then kept: ASCII is forwarded immediately, non-ASCII is
// buffered until either an invalid UTF-8 sequence proves a legacy stream or enough valid UTF-8 has
// accumulated; a short idle timeout resolves interactive prompts that do not produce more output.
type consoleTextWriter struct {
	out *os.File

	mu     sync.Mutex
	mode   int
	buf    []byte
	timer  *time.Timer
	closed bool
}

const (
	consoleModeUnknown = iota
	consoleModeUTF8
	consoleModeLegacy
)

const (
	// consoleDecideBytes is how many buffered non-ASCII bytes are enough to commit to UTF-8.
	consoleDecideBytes = 8
	// consoleDecideIdle resolves a short buffered prompt (no newline, no follow-up output).
	consoleDecideIdle = 80 * time.Millisecond
)

func newConsoleTextWriter(out *os.File) *consoleTextWriter {
	return &consoleTextWriter{out: out}
}

func (w *consoleTextWriter) Write(p []byte) (int, error) {
	if w.out == nil || len(p) == 0 {
		return len(p), nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		// Defensive: io.Copy ends before Flush, so this is only a safety net.
		w.emitChunk(p)
		return len(p), nil
	}
	w.buf = append(w.buf, p...)
	w.process(false)
	return len(p), nil
}

// Flush emits whatever is still buffered; it is called once when the stream ends.
func (w *consoleTextWriter) Flush() {
	if w.out == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	w.process(true)
}

func (w *consoleTextWriter) process(final bool) {
	if len(w.buf) == 0 {
		return
	}

	if w.mode == consoleModeUnknown {
		// ASCII means the same thing in every supported encoding, so show it without waiting.
		if idx := firstNonASCII(w.buf); idx > 0 {
			writeConsoleBytes(w.out, w.buf[:idx])
			w.buf = w.buf[idx:]
			if len(w.buf) == 0 {
				return
			}
		}
		valid, invalid := analyzeUTF8(w.buf)
		switch {
		case invalid:
			w.mode = consoleModeLegacy
		case valid && (final || len(w.buf) >= consoleDecideBytes):
			w.mode = consoleModeUTF8
		default:
			w.scheduleIdle()
			return
		}
		if w.timer != nil {
			w.timer.Stop()
			w.timer = nil
		}
	}

	if w.mode == consoleModeUTF8 {
		w.emitUTF8(final)
		return
	}
	w.emitLegacy(final)
}

func (w *consoleTextWriter) emitUTF8(final bool) {
	data := w.buf
	if !final {
		if cut := incompleteUTF8Tail(data); cut > 0 {
			writeConsoleBytes(w.out, data[:len(data)-cut])
			w.buf = append([]byte{}, data[len(data)-cut:]...)
			return
		}
	}
	if utf8.Valid(data) {
		writeConsoleBytes(w.out, data)
		w.buf = nil
		return
	}
	// The stream started UTF-8-valid but is not; handle the remainder as legacy.
	w.mode = consoleModeLegacy
	w.emitLegacy(final)
}

func (w *consoleTextWriter) emitLegacy(final bool) {
	data := w.buf
	prefix := len(data)
	if !final {
		prefix = legacyCompletePrefix(data)
	}
	if prefix > 0 {
		writeConsoleBytes(w.out, transcodeLegacy(data[:prefix]))
	}
	if prefix < len(data) {
		w.buf = append([]byte{}, data[prefix:]...)
		return
	}
	w.buf = nil
}

// emitChunk is the defensive path used when data arrives after Flush.
func (w *consoleTextWriter) emitChunk(data []byte) {
	if utf8.Valid(data) {
		writeConsoleBytes(w.out, data)
		return
	}
	writeConsoleBytes(w.out, transcodeLegacy(data))
}

func (w *consoleTextWriter) scheduleIdle() {
	if w.timer != nil {
		return
	}
	w.timer = time.AfterFunc(consoleDecideIdle, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.closed || w.mode != consoleModeUnknown {
			return
		}
		w.timer = nil
		if valid, invalid := analyzeUTF8(w.buf); valid && !invalid {
			w.mode = consoleModeUTF8
			w.emitUTF8(false)
			return
		}
		w.mode = consoleModeLegacy
		w.emitLegacy(false)
	})
}

// analyzeUTF8 reports whether data is valid UTF-8 and whether it contains an invalid sequence
// (an unfinished trailing sequence is not evidence of legacy encoding).
func analyzeUTF8(data []byte) (valid bool, invalid bool) {
	cut := incompleteUTF8Tail(data)
	if utf8.Valid(data[:len(data)-cut]) {
		return true, false
	}
	return false, true
}

// firstNonASCII returns the index of the first byte >= 0x80.
func firstNonASCII(data []byte) int {
	for i, b := range data {
		if b >= 0x80 {
			return i
		}
	}
	return len(data)
}

// incompleteUTF8Tail returns how many trailing bytes belong to an unfinished UTF-8 sequence.
func incompleteUTF8Tail(data []byte) int {
	for i := 1; i <= 3 && i <= len(data); i++ {
		b := data[len(data)-i]
		if b < 0x80 {
			return 0
		}
		if b >= 0xC0 {
			need := 0
			switch {
			case b < 0xE0:
				need = 2
			case b < 0xF0:
				need = 3
			default:
				need = 4
			}
			if i < need {
				return i
			}
			return 0
		}
		// 0x80–0xBF: continuation byte, keep scanning for the leading byte.
	}
	return 0
}

// legacyCompletePrefix returns the number of leading bytes that form complete legacy characters.
// For GBK (the common Chinese ANSI code page) a trailing lead byte without its trail is held back.
func legacyCompletePrefix(data []byte) int {
	if platformConsoleCodePage() != 936 {
		return len(data)
	}
	i := 0
	for i < len(data) {
		if data[i] < 0x80 {
			i++
			continue
		}
		if i+1 < len(data) {
			i += 2
			continue
		}
		return i // dangling lead byte
	}
	return i
}
