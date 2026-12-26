package hub

import (
	"strings"
	"unicode"
)

// Raw server info and KTX reports encode each Quake font byte as one
// Unicode code point. Decode before removing controls, which include digits.
func decodeQuakeText(s string) string {
	return strings.TrimSpace(strings.Map(quakeGlyph, s))
}

func isQuakeDot(r rune) bool {
	switch r {
	case 5, 14, 15, 28, 133, 142, 143, 156:
		return true
	}
	return false
}

// Follow ezQuake's Con_CreateReadableChars and the special glyphs identified
// by FunToSort. Bit 7 selects the colored copy of the printable alphabet.
func quakeGlyph(r rune) rune {
	switch {
	case r > 255:
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	case r >= 128 && r <= 131:
		return rune("(=)+"[r-128])
	case isQuakeDot(r):
		return '.'
	}

	c := r & 0x7f
	switch {
	case c >= 32 && c <= 126:
		return c
	case c >= 16 && c <= 27:
		return rune("[]0123456789"[c-16])
	case c >= 29 && c <= 31:
		return rune("<->"[c-29])
	case r == 141:
		return '>'
	}

	// Drop icons such as the 0x87 marker KTX adds at match start.
	return -1
}
