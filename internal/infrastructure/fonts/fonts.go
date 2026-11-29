// Package fonts enumerates the font families installed on this machine.
//
// The implementation does not rely on platform APIs and does not use cgo: it scans
// system font directories and parses the `name` table (family name) and `post` table
// (isFixedPitch flag) of SFNT font files (TrueType / OpenType / TTC) directly, so
// Windows / macOS / Linux share the same logic.
// For fonts with a missing post table or an unreliable flag, a family-name-based
// monospace heuristic is used as a fallback.
package fonts

import (
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"
)

// FontInfo describes a font family.
type FontInfo struct {
	Family    string
	Monospace bool
}

const (
	// Upper bound for a single font file (guards against abnormal offset/length fields)
	maxFontFileSize int64 = 256 << 20
	// Upper bound for the name table
	maxNameTable = 1 << 20
	// Maximum number of faces parsed per TTC (boundary protection)
	maxFacesPerFile = 512
	// Maximum number of tables parsed per SFNT
	maxTablesPerFace = 512
)

// monoNamePattern is a family-name heuristic: a fallback when the post table is missing
// or isFixedPitch is not set.
// It only matches common monospace naming words, to avoid misclassifying proportional fonts
// like "Encode Sans" as monospace (\b ensures code appears as a standalone word).
var monoNamePattern = regexp.MustCompile(
	`(?i)(\bmono\b|monospace|consol|courier|\bfixed\b|terminal|typewriter|\bcode\b|menlo|monaco|inconsolata|iosevka|\bhack\b)`,
)

// ListSystemFonts scans system font directories and returns a de-duplicated list of fonts
// sorted by family name.
// Files that cannot be parsed are skipped; nonexistent directories are ignored.
func ListSystemFonts() []FontInfo {
	seen := make(map[string]FontInfo) // key: lower(family)
	for _, dir := range fontDirs() {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			if !isFontFile(path) {
				return nil
			}
			for _, fi := range readFontFile(path) {
				key := strings.ToLower(strings.TrimSpace(fi.Family))
				if key == "" {
					continue
				}
				// Keep only one entry for fonts with the same name (including multiple faces in a TTC); mark monospace if any face is monospace.
				if prev, ok := seen[key]; !ok || (!prev.Monospace && fi.Monospace) {
					seen[key] = FontInfo{Family: fi.Family, Monospace: fi.Monospace}
				}
			}
			return nil
		})
	}

	out := make([]FontInfo, 0, len(seen))
	for _, fi := range seen {
		out = append(out, fi)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Family) < strings.ToLower(out[j].Family)
	})
	return out
}

func isFontFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ttf", ".otf", ".ttc", ".otc":
		return true
	default:
		return false
	}
}

func readFontFile(path string) []FontInfo {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil || st.Size() < 12 || st.Size() > maxFontFileSize {
		return nil
	}
	return parseFont(f, st.Size())
}

// parseFont parses a font file (possibly a TTC collection) and returns family info for each face in it.
func parseFont(r io.ReaderAt, size int64) []FontInfo {
	var hdr [12]byte
	if _, err := r.ReadAt(hdr[:], 0); err != nil {
		return nil
	}

	offsets := []int64{0}
	if string(hdr[0:4]) == "ttcf" {
		n := int64(binary.BigEndian.Uint32(hdr[8:12]))
		if n <= 0 || n > maxFacesPerFile {
			return nil
		}
		buf := make([]byte, n*4)
		if _, err := r.ReadAt(buf, 12); err != nil {
			return nil
		}
		offsets = offsets[:0]
		for i := int64(0); i < n; i++ {
			offsets = append(offsets, int64(binary.BigEndian.Uint32(buf[i*4:])))
		}
	}

	out := make([]FontInfo, 0, len(offsets))
	for _, off := range offsets {
		if fi, ok := parseFace(r, off, size); ok {
			out = append(out, fi)
		}
	}
	return out
}

// parseFace parses the name / post tables of a single SFNT face.
func parseFace(r io.ReaderAt, off, size int64) (FontInfo, bool) {
	if off < 0 || off+12 > size {
		return FontInfo{}, false
	}
	var hdr [12]byte
	if _, err := r.ReadAt(hdr[:], off); err != nil {
		return FontInfo{}, false
	}
	numTables := int64(binary.BigEndian.Uint16(hdr[4:6]))
	if numTables == 0 || numTables > maxTablesPerFace {
		return FontInfo{}, false
	}

	recs := make([]byte, numTables*16)
	if _, err := r.ReadAt(recs, off+12); err != nil {
		return FontInfo{}, false
	}

	var nameOff, nameLen, postOff, postLen int64
	for i := int64(0); i < numTables; i++ {
		rec := recs[i*16 : (i+1)*16]
		toff := int64(binary.BigEndian.Uint32(rec[8:12]))
		tlen := int64(binary.BigEndian.Uint32(rec[12:16]))
		if toff < 0 || tlen <= 0 || toff > size || tlen > size || toff+tlen > size {
			continue
		}
		switch string(rec[0:4]) {
		case "name":
			nameOff, nameLen = toff, tlen
		case "post":
			postOff, postLen = toff, tlen
		}
	}

	if nameOff == 0 || nameLen < 6 || nameLen > maxNameTable {
		return FontInfo{}, false
	}
	nameData := make([]byte, nameLen)
	if _, err := r.ReadAt(nameData, nameOff); err != nil {
		return FontInfo{}, false
	}
	family, ok := parseNameTable(nameData)
	if !ok {
		return FontInfo{}, false
	}
	family = strings.TrimSpace(strings.Trim(family, "\x00"))
	if family == "" || strings.HasPrefix(family, "@") {
		// "@..." on Windows is a vertical-writing alias, not a separate family.
		return FontInfo{}, false
	}

	mono := false
	if postOff > 0 && postLen >= 16 {
		var post [16]byte
		if _, err := r.ReadAt(post[:], postOff); err == nil {
			version := binary.BigEndian.Uint32(post[0:4])
			// isFixedPitch is at offset 12 in all post versions (1.0/2.0/2.5/3.0/4.0).
			if version >= 0x00010000 && version <= 0x00040000 {
				mono = binary.BigEndian.Uint32(post[12:16]) != 0
			}
		}
	}
	if !mono {
		mono = isMonoFamilyName(family)
	}

	return FontInfo{Family: family, Monospace: mono}, true
}

// parseNameTable picks the most suitable family name from the name table.
// Prefer the typographic family (nameID 16), then the legacy family (nameID 1);
// within the same nameID prefer Windows English (3/1/0x409), then Unicode, then Mac.
func parseNameTable(data []byte) (string, bool) {
	count := int(binary.BigEndian.Uint16(data[2:4]))
	stringOffset := int(binary.BigEndian.Uint16(data[4:6]))
	if count <= 0 || count > 4096 || stringOffset < 0 {
		return "", false
	}
	if 6+count*12 > len(data) {
		return "", false
	}

	bestScore := -1
	bestName := ""
	for i := 0; i < count; i++ {
		rec := data[6+i*12 : 6+(i+1)*12]
		platform := int(binary.BigEndian.Uint16(rec[0:2]))
		language := int(binary.BigEndian.Uint16(rec[4:6]))
		nameID := int(binary.BigEndian.Uint16(rec[6:8]))
		length := int(binary.BigEndian.Uint16(rec[8:10]))
		offset := int(binary.BigEndian.Uint16(rec[10:12]))

		if nameID != 1 && nameID != 16 {
			continue
		}
		start := stringOffset + offset
		if start < 0 || length <= 0 || start+length > len(data) {
			continue
		}
		name := decodeFontName(platform, data[start:start+length])
		if name == "" {
			continue
		}

		score := 0
		if nameID == 16 {
			score += 100
		}
		switch {
		case platform == 3 && language == 0x409:
			score += 20
		case platform == 3:
			score += 16
		case platform == 0:
			score += 12
		case platform == 1 && language == 0:
			score += 8
		case platform == 1:
			score += 4
		}
		if score > bestScore {
			bestScore = score
			bestName = name
		}
	}
	return bestName, bestName != ""
}

// decodeFontName decodes a name record: platform 0/3 is UTF-16BE, everything else is Latin-1.
func decodeFontName(platform int, raw []byte) string {
	if platform == 0 || platform == 3 {
		if len(raw)%2 != 0 {
			raw = raw[:len(raw)-1]
		}
		units := make([]uint16, 0, len(raw)/2)
		for i := 0; i+1 < len(raw); i += 2 {
			units = append(units, binary.BigEndian.Uint16(raw[i:i+2]))
		}
		return strings.TrimSpace(string(utf16.Decode(units)))
	}
	runes := make([]rune, 0, len(raw))
	for _, b := range raw {
		runes = append(runes, rune(b))
	}
	return strings.TrimSpace(string(runes))
}

func isMonoFamilyName(family string) bool {
	return monoNamePattern.MatchString(family)
}
