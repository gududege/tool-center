package relayrun

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func newConsoleSink(t *testing.T) (*os.File, func() []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "console.txt")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	return file, func() []byte {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// Reading while the file is still open is fine; the writer is unbuffered.
		return data
	}
}

func writeConsole(t *testing.T, chunks ...[]byte) ([]byte, *os.File) {
	t.Helper()
	out, read := newConsoleSink(t)
	w := newConsoleTextWriter(out)
	for _, chunk := range chunks {
		if _, err := w.Write(chunk); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	w.Flush()
	return read(), out
}

func TestConsoleTextWriterUTF8(t *testing.T) {
	data, out := writeConsole(t, []byte("中文 output\n"))
	defer out.Close()
	if string(data) != "中文 output\n" {
		t.Errorf("console = %q", data)
	}
}

func TestConsoleTextWriterUTF8SplitRune(t *testing.T) {
	// 中 = E4 B8 AD, split across two reads.
	data, out := writeConsole(t, []byte{0xE4}, []byte{0xB8, 0xAD})
	defer out.Close()
	if string(data) != "中" {
		t.Errorf("console = %q, want 中", data)
	}
}

func TestAnalyzeUTF8(t *testing.T) {
	cases := []struct {
		name    string
		data    []byte
		valid   bool
		invalid bool
	}{
		{"ascii", []byte("hello"), true, false},
		{"utf8", []byte("中文"), true, false},
		{"incomplete", []byte{0xE4, 0xB8}, true, false},
		{"gbk", []byte{0xD6, 0xD0, 0xCE, 0xC4}, false, true},
		{"lone continuation", []byte{0x80}, false, true},
	}
	for _, tc := range cases {
		valid, invalid := analyzeUTF8(tc.data)
		if valid != tc.valid || invalid != tc.invalid {
			t.Errorf("%s: analyzeUTF8 = (%v,%v), want (%v,%v)", tc.name, valid, invalid, tc.valid, tc.invalid)
		}
	}
}

func TestIncompleteUTF8Tail(t *testing.T) {
	cases := []struct {
		data []byte
		want int
	}{
		{[]byte("abc"), 0},
		{[]byte{0xE4}, 1},
		{[]byte{0xE4, 0xB8}, 2},
		{[]byte{0xE4, 0xB8, 0xAD}, 0},
		// 0xD6 0xD0 are two UTF-8 lead bytes (a GBK character), so the trailing byte is unfinished.
		{[]byte{0xD6, 0xD0}, 1},
	}
	for _, tc := range cases {
		if got := incompleteUTF8Tail(tc.data); got != tc.want {
			t.Errorf("incompleteUTF8Tail(% x) = %d, want %d", tc.data, got, tc.want)
		}
	}
}

func TestConsoleTextWriterEmitsASCIIImmediately(t *testing.T) {
	out, read := newConsoleSink(t)
	w := newConsoleTextWriter(out)
	if _, err := w.Write([]byte("prompt> ")); err != nil {
		t.Fatal(err)
	}
	// No Flush yet: ASCII must already be visible.
	if got := read(); !bytes.Equal(got, []byte("prompt> ")) {
		t.Errorf("console = %q, want the ASCII prompt", got)
	}
	w.Flush()
	_ = out.Close()
}
