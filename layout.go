package command

import (
	"fmt"
	"strings"
)

// rowBytes is the number of input bytes that one row shows.
const rowBytes = 16

// offset is a position in the input.
type offset int

// layout is one form of a row.
type layout struct {
	columns func(data []byte) string
	offset  string
}

// words shows two-byte words.
func words() layout { return layout{offset: "%07x", columns: wordColumns} }

// canonical shows single bytes with their characters.
func canonical() layout { return layout{offset: "%08x", columns: byteColumns} }

// format returns the row of data, which starts at the offset at.
func (l layout) format(at offset, data []byte) []byte {
	return append(fmt.Appendf(nil, l.offset, at), l.columns(data)...)
}

// wordColumns shows data as words with the low byte first, and pads the row to
// its full width. A last single byte is the low byte of its word.
func wordColumns(data []byte) string {
	var row strings.Builder
	for i := 0; i < len(data); i += 2 {
		var high byte
		if i+1 < len(data) {
			high = data[i+1]
		}
		_, _ = fmt.Fprintf(&row, " %02x%02x", high, data[i])
	}
	const width = rowBytes / 2 * len(" 0000")
	return fmt.Sprintf("%-*s", width, row.String())
}

// byteColumns shows data as two groups of 8 bytes, padded to their full width,
// and then as characters.
func byteColumns(data []byte) string {
	const group = rowBytes / 2
	first := data[:min(group, len(data))]
	second := data[len(first):]
	return fmt.Sprintf("  %-*s  %-*s  |%s|", width(group), hex(first), width(group), hex(second), printable(data))
}

// hex shows bytes with a space between them.
func hex(data []byte) string { return fmt.Sprintf("% x", data) }

// width is the number of characters that hex uses for count bytes.
func width(count offset) int { return int(count)*len("00 ") - 1 }

// printable returns the characters of data, with a dot for each byte that is
// not printable ASCII.
func printable(data []byte) string {
	shown := make([]byte, len(data))
	for i, b := range data {
		shown[i] = b
		if b < ' ' || b > '~' {
			shown[i] = '.'
		}
	}
	return string(shown)
}
