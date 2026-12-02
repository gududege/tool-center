// Command relaybuild cross-compiles the terminal relay for one target and writes the zstd payload
// embedded into the application (see the generate:relay task). Keeping this in Go avoids relying on
// a zstd CLI and works from cmd, PowerShell, sh and CI on every host.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/klauspost/compress/zstd"
)

func main() {
	goos := flag.String("goos", runtime.GOOS, "target GOOS")
	goarch := flag.String("goarch", runtime.GOARCH, "target GOARCH")
	out := flag.String("out", "", "output .zst path")
	flag.Parse()
	if *out == "" {
		fatalf("missing -out")
	}

	tmpDir, err := os.MkdirTemp("", "tool-center-relay-build-")
	if err != nil {
		fatalf("create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	binary := filepath.Join(tmpDir, "tool-center-relay")
	if *goos == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", binary, "./tool/relay")
	build.Env = append(os.Environ(), "GOOS="+*goos, "GOARCH="+*goarch, "CGO_ENABLED=0")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fatalf("build relay for %s/%s: %v", *goos, *goarch, err)
	}

	raw, err := os.ReadFile(binary)
	if err != nil {
		fatalf("read relay binary: %v", err)
	}
	encoder, err := zstd.NewWriter(nil,
		zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(12)),
		zstd.WithEncoderConcurrency(1),
	)
	if err != nil {
		fatalf("create zstd writer: %v", err)
	}
	defer encoder.Close()
	payload := encoder.EncodeAll(raw, nil)

	if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
		fatalf("create output directory: %v", err)
	}
	tmp := *out + ".tmp"
	if err := os.WriteFile(tmp, payload, 0644); err != nil {
		fatalf("write payload: %v", err)
	}
	if err := os.Rename(tmp, *out); err != nil {
		fatalf("install payload: %v", err)
	}
	fmt.Printf("embedded relay %s/%s: %d bytes raw, %d bytes zstd -> %s\n", *goos, *goarch, len(raw), len(payload), *out)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
