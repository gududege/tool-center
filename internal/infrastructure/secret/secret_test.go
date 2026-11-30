package secret

import (
	"strings"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	sealed := Seal("s3cret-value")
	if sealed == "s3cret-value" {
		t.Fatal("Seal returned the plain text")
	}
	if !strings.HasPrefix(sealed, encodingPrefix) {
		t.Fatalf("Seal result %q does not start with %q", sealed, encodingPrefix)
	}
	if got := Open(sealed); got != "s3cret-value" {
		t.Fatalf("Open(Seal(value)) = %q, want the original value", got)
	}
}

func TestSealEmptyAndIdempotent(t *testing.T) {
	if got := Seal(""); got != "" {
		t.Errorf("Seal(\"\") = %q, want empty", got)
	}
	once := Seal("value")
	if twice := Seal(once); twice != once {
		t.Errorf("Seal(Seal(value)) changed an already sealed value")
	}
}

func TestOpenPlainTextPassThrough(t *testing.T) {
	if got := Open("legacy-plain-text"); got != "legacy-plain-text" {
		t.Errorf("Open(plain) = %q, want the value unchanged", got)
	}
}

func TestOpenCorruptedValue(t *testing.T) {
	for _, value := range []string{"enc:v1:not-base64!!", "enc:v1:", "enc:v1:AAAA"} {
		if got := Open(value); got != "" {
			t.Errorf("Open(%q) = %q, want empty", value, got)
		}
	}
}
