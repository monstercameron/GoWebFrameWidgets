// Package query provides small form-query escaping helpers shared by the
// browser workbench and widgets without linking net/url into the Wasm client.
package query

// Escape percent-encodes one UTF-8 query key or value. It follows the
// application/x-www-form-urlencoded unreserved set while encoding spaces as
// %20, matching the workbench's stable URL format.
func Escape(s string) string {
	const hex = "0123456789ABCDEF"
	buf := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~':
			buf = append(buf, c)
		default:
			buf = append(buf, '%', hex[c>>4], hex[c&15])
		}
	}
	return string(buf)
}

// Unescape decodes a query key or value, including the conventional '+' for
// space. It returns false for incomplete or non-hexadecimal percent escapes.
func Unescape(s string) (string, bool) {
	buf := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '+':
			buf = append(buf, ' ')
		case '%':
			if i+2 >= len(s) {
				return "", false
			}
			hi, okHi := queryHex(s[i+1])
			lo, okLo := queryHex(s[i+2])
			if !okHi || !okLo {
				return "", false
			}
			buf = append(buf, hi<<4|lo)
			i += 2
		default:
			buf = append(buf, c)
		}
	}
	return string(buf), true
}

func queryHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}
