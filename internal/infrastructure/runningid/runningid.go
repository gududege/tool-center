// Package runningid generates the task identifier shared by the task and output logs.
//
// The format is task-<yyyyMMdd-HHmmssfff>-<NNN>, where the sequence number disambiguates runs
// started within the same millisecond and counts from 001.
package runningid

import (
	"fmt"
	"sync"
	"time"
)

// Layout is the local timestamp section of a running id (seconds, no separators); the
// millisecond part is appended separately because Go layouts only support fractional seconds
// after a decimal point.
const Layout = "20060102-150405"

// Generator produces unique running ids. It is safe for concurrent use.
type Generator struct {
	mu     sync.Mutex
	lastMs int64
	seq    int
}

// NewGenerator creates a generator.
func NewGenerator() *Generator {
	return &Generator{}
}

// Next returns the next running id for the given time.
func (g *Generator) Next(now time.Time) string {
	local := now.In(time.Local)
	ms := local.UnixMilli()

	g.mu.Lock()
	defer g.mu.Unlock()

	if ms != g.lastMs {
		g.lastMs = ms
		g.seq = 0
	}
	g.seq++
	if g.seq > 999 {
		// More than 999 runs in one millisecond: step the timestamp forward so the id keeps its
		// three-digit sequence instead of growing a fourth digit.
		g.lastMs = ms + 1
		g.seq = 1
		local = time.UnixMilli(g.lastMs).In(time.Local)
	}
	return fmt.Sprintf("task-%s%03d-%03d", local.Format(Layout), local.Nanosecond()/int(time.Millisecond), g.seq)
}

// NextNow returns the next running id for the current time.
func (g *Generator) NextNow() string {
	return g.Next(time.Now())
}
