package quake

import "unicode"

// IsDot identifies the special dot glyphs that KTX renders as bullets.
func IsDot(r rune) bool {
	switch r {
	case 5, 14, 15, 28, 133, 142, 143, 156:
		return true
	}
	return false
}

// Glyph follows ezQuake's Con_CreateReadableChars and FunToSort.
// Bit 7 selects the colored alphabet. A negative result skips an icon.
func Glyph(r rune) rune {
	switch {
	case r > 255:
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	case r >= 128 && r <= 131:
		return rune("(=)+"[r-128])
	case IsDot(r):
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
