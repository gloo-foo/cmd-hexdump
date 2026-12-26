// Package command provides hexdump, which shows its input as hexadecimal numbers.
package command

import (
	"bytes"
	"fmt"
	"slices"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Hexdump shows its input as rows of 16 bytes, as hexdump(1) does.
//
//   - H1: The input is one run of bytes, where each line counts its newline. A
//     row starts with the offset of its first byte in that run.
//   - H2: A row shows its bytes as two-byte words with the low byte first. With
//     HexdumpCanonical, a row shows single bytes and then their characters. A
//     character that is not printable ASCII shows as a dot.
//   - H3: Full rows that equal the row before them show as one row "*".
//   - H4: The last row is the length of the input. An empty input has no output.
//   - H5: Each row is output as soon as its input arrived.
func Hexdump(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{layout: words()}, options...)
	return patterns.Scan(func() (func([]byte) ([][]byte, error), func() ([][]byte, error)) {
		d := dump{layout: s.layout}
		var input []byte
		step := func(line []byte) (rows [][]byte, _ error) {
			input = append(append(input, line...), '\n')
			for len(input) >= rowBytes {
				var shown [][]byte
				d, shown = d.row(input[:rowBytes])
				rows, input = append(rows, shown...), input[rowBytes:]
			}
			return rows, nil
		}
		end := func() ([][]byte, error) { return d.end(input), nil }
		return step, end
	})
}

// dump is the state of a run between two rows. It is a value: row returns the
// next one.
type dump struct {
	layout   layout
	previous []byte
	offset   offset
	isRepeat bool
}

// row shows the 16 bytes of data, or nothing when a "*" already stands for them.
func (d dump) row(data []byte) (dump, [][]byte) {
	next := dump{layout: d.layout, previous: slices.Clip(data), offset: d.offset + rowBytes}
	if !bytes.Equal(data, d.previous) {
		return next, [][]byte{d.layout.format(d.offset, data)}
	}
	next.isRepeat = true
	if d.isRepeat {
		return next, nil
	}
	return next, [][]byte{[]byte("*")}
}

// end shows the bytes after the last full row, and the length of the input.
func (d dump) end(data []byte) [][]byte {
	var rows [][]byte
	if len(data) > 0 {
		rows = append(rows, d.layout.format(d.offset, data))
	}
	length := d.offset + offset(len(data))
	if length == 0 {
		return nil
	}
	return append(rows, fmt.Appendf(nil, d.layout.offset, length))
}
