package fonts

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

// buildTestFont constructs a minimal SFNT font containing only the name / post tables.
func buildTestFont(t *testing.T, family string, isFixedPitch uint32) []byte {
	t.Helper()

	units := utf16.Encode([]rune(family))
	name := make([]byte, 6+12+len(units)*2)
	binary.BigEndian.PutUint16(name[0:2], 0)  // format
	binary.BigEndian.PutUint16(name[2:4], 1)  // count
	binary.BigEndian.PutUint16(name[4:6], 18) // stringOffset

	rec := name[6:18]
	binary.BigEndian.PutUint16(rec[0:2], 3)     // platformID: Windows
	binary.BigEndian.PutUint16(rec[2:4], 1)     // encodingID: Unicode BMP
	binary.BigEndian.PutUint16(rec[4:6], 0x409) // languageID: en-US
	binary.BigEndian.PutUint16(rec[6:8], 16)    // nameID: typographic family
	binary.BigEndian.PutUint16(rec[8:10], uint16(len(units)*2))
	binary.BigEndian.PutUint16(rec[10:12], 0)
	for i, u := range units {
		binary.BigEndian.PutUint16(name[18+i*2:], u)
	}

	post := make([]byte, 16)
	binary.BigEndian.PutUint32(post[0:4], 0x00020000) // version 2.0
	binary.BigEndian.PutUint32(post[12:16], isFixedPitch)

	const numTables = 2
	headerLen := 12 + numTables*16
	nameOff := headerLen
	postOff := nameOff + len(name)

	out := make([]byte, postOff+len(post))
	binary.BigEndian.PutUint32(out[0:4], 0x00010000)
	binary.BigEndian.PutUint16(out[4:6], numTables)

	rec1 := out[12:28]
	copy(rec1[0:4], "name")
	binary.BigEndian.PutUint32(rec1[8:12], uint32(nameOff))
	binary.BigEndian.PutUint32(rec1[12:16], uint32(len(name)))

	rec2 := out[28:44]
	copy(rec2[0:4], "post")
	binary.BigEndian.PutUint32(rec2[8:12], uint32(postOff))
	binary.BigEndian.PutUint32(rec2[12:16], uint32(len(post)))

	copy(out[nameOff:], name)
	copy(out[postOff:], post)
	return out
}

func TestParseFontFamilyAndMonospace(t *testing.T) {
	tests := []struct {
		family       string
		isFixedPitch uint32
		wantMono     bool
	}{
		{"Test Mono", 1, true},
		{"Consolas", 1, true},
		// Fall back to the family name when the post table flag is not set
		{"Cascadia Code", 0, true},
		{"JetBrains Mono", 0, true},
		// "code" in Encode Sans must not be misclassified as monospace
		{"Encode Sans", 0, false},
		{"Microsoft YaHei UI", 0, false},
	}

	for _, tt := range tests {
		data := buildTestFont(t, tt.family, tt.isFixedPitch)
		got := parseFont(bytes.NewReader(data), int64(len(data)))
		if len(got) != 1 {
			t.Fatalf("%s: got %d faces, want 1", tt.family, len(got))
		}
		if got[0].Family != tt.family {
			t.Errorf("%s: family = %q, want %q", tt.family, got[0].Family, tt.family)
		}
		if got[0].Monospace != tt.wantMono {
			t.Errorf("%s: monospace = %v, want %v", tt.family, got[0].Monospace, tt.wantMono)
		}
	}
}

func TestParseFontCollection(t *testing.T) {
	face := buildTestFont(t, "TTC Mono", 1)

	// ttcf header + one face offset
	out := make([]byte, 12+4+len(face))
	copy(out[0:4], "ttcf")
	binary.BigEndian.PutUint32(out[4:8], 0x00010000)
	binary.BigEndian.PutUint32(out[8:12], 1) // numFonts
	binary.BigEndian.PutUint32(out[12:16], 16)
	copy(out[16:], face)

	// Table offsets within a TTC are relative to the file start; add the face start to the local offsets in the test font.
	for i := 0; i < 2; i++ {
		rec := out[16+12+i*16 : 16+12+(i+1)*16]
		off := binary.BigEndian.Uint32(rec[8:12]) + 16
		binary.BigEndian.PutUint32(rec[8:12], off)
	}

	got := parseFont(bytes.NewReader(out), int64(len(out)))
	if len(got) != 1 || got[0].Family != "TTC Mono" || !got[0].Monospace {
		t.Fatalf("unexpected parse result: %+v", got)
	}
}

// Actually scans the system font directories (environments without fonts are skipped automatically); used as a smoke test of the enumeration results.
func TestListSystemFonts(t *testing.T) {
	list := ListSystemFonts()
	t.Logf("found %d font families", len(list))
	if len(list) == 0 {
		t.Skip("no fonts found in the standard font directories")
	}

	mono, sans := 0, 0
	var monoFamilies []string
	for _, f := range list {
		if f.Monospace {
			mono++
			monoFamilies = append(monoFamilies, f.Family)
		} else {
			sans++
		}
	}
	t.Logf("monospace: %d, proportional: %d", mono, sans)
	t.Logf("monospace families: %v", monoFamilies)
	if mono == 0 || sans == 0 {
		t.Errorf("expected both monospace and proportional fonts, got mono=%d sans=%d", mono, sans)
	}
}
