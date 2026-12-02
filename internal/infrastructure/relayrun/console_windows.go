//go:build windows

package relayrun

import (
	"os"
	"os/exec"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
	"golang.org/x/sys/windows"
)

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleCtrlHandler = kernel32.NewProc("SetConsoleCtrlHandler")
	procSetConsoleTitleW      = kernel32.NewProc("SetConsoleTitleW")
	procGetConsoleMode        = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode        = kernel32.NewProc("SetConsoleMode")
	procFlushConsoleInput     = kernel32.NewProc("FlushConsoleInputBuffer")
	procWriteConsoleW         = kernel32.NewProc("WriteConsoleW")
)

const (
	cpUTF8                          = 65001
	enableVirtualTerminalProcessing = 0x0004
	enableProcessedInput            = 0x0001
	enableLineInput                 = 0x0002
	enableEchoInput                 = 0x0004
	// Console control events.
	ctrlCEvent     = 0
	ctrlBreakEvent = 1
	ctrlCloseEvent = 2
	ctrlLogoff     = 5
	ctrlShutdown   = 6
)

// consoleStreams opens the real console handles. os/exec connects nil standard streams to NUL,
// so the relay cannot rely on os.Stdin/os.Stdout when it is started by the application.
func consoleStreams() (*os.File, *os.File, *os.File, bool, func()) {
	var opened []*os.File
	in := os.Stdin
	if file, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
		in = file
		opened = append(opened, file)
	}
	out, errOut := os.Stdout, os.Stderr
	attached := false
	if file, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		out, errOut = file, file
		attached = true
		opened = append(opened, file)
	}
	return in, out, errOut, attached, func() {
		for _, file := range opened {
			_ = file.Close()
		}
	}
}

// initConsole enables ANSI escape processing so the child's colors and cursor control survive the
// relay's copy to the console.
func (r *runner) initConsole(console *os.File) {
	if console == nil {
		return
	}
	var mode uint32
	if ok, _, _ := procGetConsoleMode.Call(console.Fd(), uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return
	}
	_, _, _ = procSetConsoleMode.Call(console.Fd(), uintptr(mode|enableVirtualTerminalProcessing))
	// The console mirror writes UTF-8 bytes; the code page must say so.
	_ = windows.SetConsoleOutputCP(cpUTF8)
}

// platformConsoleCodePage returns the ANSI code page ("legacy" output encoding) of this system.
func platformConsoleCodePage() uint32 {
	return windows.GetACP()
}

// transcodeLegacy converts system-ANSI bytes (e.g. GBK) to UTF-8. It returns the input unchanged
// when the conversion is not possible so the caller still shows something.
func transcodeLegacy(data []byte) []byte {
	return transcodeWithCodePage(data, platformConsoleCodePage())
}

func transcodeWithCodePage(data []byte, codePage uint32) []byte {
	if len(data) == 0 || codePage == 0 || codePage == cpUTF8 {
		return data
	}
	size, err := windows.MultiByteToWideChar(codePage, 0, &data[0], int32(len(data)), nil, 0)
	if err != nil || size <= 0 {
		return data
	}
	wide := make([]uint16, size)
	if _, err := windows.MultiByteToWideChar(codePage, 0, &data[0], int32(len(data)), &wide[0], size); err != nil {
		return data
	}
	return []byte(string(utf16.Decode(wide)))
}

// writeConsoleBytes writes already-UTF-8 text to the console. The console output code page is kept
// at UTF-8; if it was changed (for example by the child program) and cannot be restored, the text
// goes through WriteConsoleW, which is independent of the code page.
func writeConsoleBytes(out *os.File, data []byte) {
	if out == nil || len(data) == 0 {
		return
	}
	var mode uint32
	if ok, _, _ := procGetConsoleMode.Call(out.Fd(), uintptr(unsafe.Pointer(&mode))); ok == 0 {
		_, _ = out.Write(data)
		return
	}
	if cp, err := windows.GetConsoleOutputCP(); err != nil || cp != cpUTF8 {
		_ = windows.SetConsoleOutputCP(cpUTF8)
	}
	if cp, err := windows.GetConsoleOutputCP(); err == nil && cp == cpUTF8 {
		_, _ = out.Write(data)
		return
	}
	runes := utf16.Encode([]rune(string(data)))
	if len(runes) > 0 {
		var written uint32
		ok, _, _ := procWriteConsoleW.Call(
			out.Fd(),
			uintptr(unsafe.Pointer(&runes[0])),
			uintptr(len(runes)),
			uintptr(unsafe.Pointer(&written)),
			0,
		)
		if ok != 0 {
			return
		}
	}
	_, _ = out.Write(data)
}

func (r *runner) setTitle(title string) {
	if title == "" {
		return
	}
	ptr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	_, _, _ = procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(ptr)))
}

// installSignals keeps the relay alive on Ctrl+C (the child receives its own copy from the same
// console) and records how a disappearing window ended the run.
func (r *runner) installSignals(childPID int) {
	_ = childPID // the child shares this console's process group
	callback := syscall.NewCallback(func(event uint32) uintptr {
		// After the result is written the relay is only waiting for Enter; any console event
		// (Ctrl+C, close, logoff) may terminate it with the default handler.
		if r.done.Load() {
			return 0
		}
		switch event {
		case ctrlCEvent, ctrlBreakEvent:
			r.interrupted.Store(true)
			return 1
		case ctrlCloseEvent, ctrlLogoff, ctrlShutdown:
			r.closed.Store(true)
			r.writeResult(relayproto.ReasonClosed, -1, "")
			return 0
		}
		return 0
	})
	_, _, _ = procSetConsoleCtrlHandler.Call(callback, 1)
}

// consoleWrite writes text to the console with the Unicode API: writing UTF-8 bytes to a console
// whose code page is not UTF-8 (the common case on Chinese Windows) renders mojibake.
func consoleWrite(out *os.File, text string) {
	if out == nil {
		return
	}
	var mode uint32
	if ok, _, _ := procGetConsoleMode.Call(out.Fd(), uintptr(unsafe.Pointer(&mode))); ok != 0 {
		utf16, err := syscall.UTF16FromString(text)
		if err == nil && len(utf16) > 0 {
			var written uint32
			okWrite, _, _ := procWriteConsoleW.Call(
				out.Fd(),
				uintptr(unsafe.Pointer(&utf16[0])),
				uintptr(len(utf16)-1),
				uintptr(unsafe.Pointer(&written)),
				0,
			)
			if okWrite != 0 {
				return
			}
		}
	}
	_, _ = out.WriteString(text)
}

// prepareConsoleHold restores line input and flushes type-ahead so the "Press Enter" prompt waits
// for a fresh key press instead of immediately consuming a pending one.
func prepareConsoleHold(console *os.File) {
	if console == nil {
		return
	}
	handle := console.Fd()
	_, _, _ = procFlushConsoleInput.Call(handle)
	var mode uint32
	if ok, _, _ := procGetConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return
	}
	mode |= enableProcessedInput | enableLineInput | enableEchoInput
	_, _, _ = procSetConsoleMode.Call(handle, uintptr(mode))
}

func configureChild(cmd *exec.Cmd) {}
