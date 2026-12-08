package main

/*
typedef const char cchar_t;
*/
import "C"
import (
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// goString copies a C string to a Go string, which is serialized as UTF-8.
// Nagios data may also hold ISO-8859-1 (Latin-1) text, e.g. from hand-edited
// config files or plugin output of legacy devices. Valid UTF-8 sequences are
// kept as is, each byte that is not part of one is decoded as Windows-1252.
// That is Latin-1 apart from 0x80-0x9F, where Latin-1 has control characters
// and Windows-1252 has curly quotes, dashes and the euro sign. Otherwise such
// bytes would end up as U+FFFD in JSON.
func goString(p *C.cchar_t) string {
	s := C.GoString(p)
	if utf8.ValidString(s) {
		return s
	}
	return cp1252Fallback(s)
}

func cp1252Fallback(s string) string {
	b := make([]byte, 0, len(s)+len(s)/2)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			if r = charmap.Windows1252.DecodeByte(s[i]); r == utf8.RuneError {
				r = rune(s[i]) // 0x81, 0x8D, 0x8F, 0x90 and 0x9D are not defined
			}
		}
		b = utf8.AppendRune(b, r)
		i += size
	}
	return string(b)
}
