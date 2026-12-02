package runningid

import (
	"strings"
	"testing"
	"time"
)

func TestNextFormatAndSequence(t *testing.T) {
	now := time.Date(2026, 12, 1, 13, 14, 15, 123000000, time.Local)
	gen := NewGenerator()

	first := gen.Next(now)
	second := gen.Next(now)
	third := gen.Next(now)

	if first != "task-20261201-131415123-001" {
		t.Errorf("first = %q", first)
	}
	if second != "task-20261201-131415123-002" {
		t.Errorf("second = %q", second)
	}
	if third != "task-20261201-131415123-003" {
		t.Errorf("third = %q", third)
	}
}

func TestNextResetsPerMillisecond(t *testing.T) {
	gen := NewGenerator()
	now := time.Date(2026, 12, 1, 13, 14, 15, 123000000, time.Local)

	_ = gen.Next(now)
	next := gen.Next(now.Add(time.Millisecond))
	if next != "task-20261201-131415124-001" {
		t.Errorf("next = %q, want the sequence reset for the new millisecond", next)
	}
}

func TestNextOverflowKeepsThreeDigits(t *testing.T) {
	gen := NewGenerator()
	now := time.Date(2026, 12, 1, 13, 14, 15, 123000000, time.Local)
	for i := 0; i < 999; i++ {
		_ = gen.Next(now)
	}
	overflow := gen.Next(now)
	if !strings.HasSuffix(overflow, "-001") {
		t.Errorf("overflow id = %q, want sequence 001 after the millisecond stepped forward", overflow)
	}
	if strings.Contains(overflow, "131415123") {
		t.Errorf("overflow id = %q, the timestamp should have moved to the next millisecond", overflow)
	}
}
