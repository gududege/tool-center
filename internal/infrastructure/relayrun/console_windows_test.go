//go:build windows

package relayrun

import (
	"bytes"
	"testing"

	"golang.org/x/sys/windows"
)

func TestTranscodeWithCodePageGBK(t *testing.T) {
	got := transcodeWithCodePage([]byte{0xD6, 0xD0, 0xCE, 0xC4}, 936)
	if !bytes.Equal(got, []byte("中文")) {
		t.Errorf("transcode = % x, want UTF-8 中文", got)
	}
}

func TestConsoleTextWriterLegacyGBK(t *testing.T) {
	if windows.GetACP() != 936 {
		t.Skip("system ANSI code page is not GBK")
	}
	data, out := writeConsole(t, []byte{0xD6, 0xD0, 0xCE, 0xC4})
	defer out.Close()
	if string(data) != "中文" {
		t.Errorf("console = % x, want UTF-8 中文", data)
	}
}

func TestConsoleTextWriterLegacySplitLead(t *testing.T) {
	if windows.GetACP() != 936 {
		t.Skip("system ANSI code page is not GBK")
	}
	// 文 = CE C4 is split between two reads; the lead byte must not be decoded alone.
	data, out := writeConsole(t, []byte{0xD6, 0xD0, 0xCE}, []byte{0xC4})
	defer out.Close()
	if string(data) != "中文" {
		t.Errorf("console = % x, want UTF-8 中文", data)
	}
}
