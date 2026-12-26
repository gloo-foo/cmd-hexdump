package command_test

import (
	"context"
	"testing"
	"time"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-hexdump"
)

func TestHexdump(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "H1 rows across lines", options: []command.Option{command.HexdumpCanonical}, input: "hello\nworld, this is a test\n", want: "00000000  68 65 6c 6c 6f 0a 77 6f  72 6c 64 2c 20 74 68 69  |hello.world, thi|\n00000010  73 20 69 73 20 61 20 74  65 73 74 0a              |s is a test.|\n0000001c\n"},
		{name: "H1 an empty line", options: []command.Option{command.HexdumpCanonical}, input: "\n", want: "00000000  0a                                                |.|\n00000001\n"},
		{name: "H2 words", input: "hello\nworld, this is a test\n", want: "0000000 6568 6c6c 0a6f 6f77 6c72 2c64 7420 6968\n0000010 2073 7369 6120 7420 7365 0a74          \n000001c\n"},
		{name: "H2 an odd number of bytes", input: "ab\n", want: "0000000 6261 000a                              \n0000003\n"},
		{name: "H2 a full row of words", input: "0123456789abcde\n", want: "0000000 3130 3332 3534 3736 3938 6261 6463 0a65\n0000010\n"},
		{name: "H2 a full row of bytes", options: []command.Option{command.HexdumpCanonical}, input: "0123456789abcde\n", want: "00000000  30 31 32 33 34 35 36 37  38 39 61 62 63 64 65 0a  |0123456789abcde.|\n00000010\n"},
		{name: "H2 one group of bytes", options: []command.Option{command.HexdumpCanonical}, input: "0123456\n", want: "00000000  30 31 32 33 34 35 36 0a                           |0123456.|\n00000008\n"},
		{name: "H2 more than one group", options: []command.Option{command.HexdumpCanonical}, input: "01234567\n", want: "00000000  30 31 32 33 34 35 36 37  0a                       |01234567.|\n00000009\n"},
		{name: "H2 characters", options: []command.Option{command.HexdumpCanonical}, input: " ~\x7f\x1fé\n", want: "00000000  20 7e 7f 1f c3 a9 0a                              | ~.....|\n00000007\n"},
		{name: "H2 the default", options: []command.Option{command.HexdumpCanonical, command.HexdumpNoCanonical}, input: "ab\n", want: "0000000 6261 000a                              \n0000003\n"},
		{name: "H3 repeated rows", options: []command.Option{command.HexdumpCanonical}, input: "\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\n", want: "00000000  00 00 00 00 00 00 00 00  00 00 00 00 00 00 00 00  |................|\n*\n00000030  00 00 00 00 00 00 00 00  00 00 00 00 00 00 00 0a  |................|\n00000040\n"},
		{name: "H3 the last row of a repeat", options: []command.Option{command.HexdumpCanonical}, input: "\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\n", want: "00000000  00 00 00 00 00 00 00 00  00 00 00 00 00 00 00 00  |................|\n*\n00000030  00 00 00 00 00 00 00 00  0a                       |.........|\n00000039\n"},
		{name: "H3 repeated words", input: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab\n", want: "0000000 6161 6161 6161 6161 6161 6161 6161 6161\n*\n0000030 0a62                                   \n0000032\n"},
		{name: "H3 two repeats", options: []command.Option{command.HexdumpCanonical}, input: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\n", want: "00000000  61 61 61 61 61 61 61 61  61 61 61 61 61 61 61 61  |aaaaaaaaaaaaaaaa|\n*\n00000030  62 62 62 62 62 62 62 62  62 62 62 62 62 62 62 62  |bbbbbbbbbbbbbbbb|\n*\n00000060  0a                                                |.|\n00000061\n"},
		{name: "H3 one repeat", options: []command.Option{command.HexdumpCanonical}, input: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n", want: "00000000  61 61 61 61 61 61 61 61  61 61 61 61 61 61 61 61  |aaaaaaaaaaaaaaaa|\n*\n00000020  0a                                                |.|\n00000021\n"},
		{name: "H4 no bytes", options: []command.Option{command.HexdumpCanonical}, input: ""},
		{name: "H4 no words", input: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Hexdump(tt.options...), tt.input)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestHexdumpOutputsEachRowAsItArrives(t *testing.T) {
	const want = "00000000  30 31 32 33 34 35 36 37  38 39 61 62 63 64 65 0a  |0123456789abcde.|"
	if got := firstLine(t, command.Hexdump(command.HexdumpCanonical), "0123456789abcde"); got != want {
		t.Errorf("H5: got %q, want %q", got, want)
	}
}

// firstLine returns the first output line for an input that stays open after line.
func firstLine(t *testing.T, cmd gloo.Command[[]byte, []byte], line string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	open := gloo.Generate(ctx, func(ctx context.Context, send func([]byte) bool, _ func(error)) {
		send([]byte(line))
		<-ctx.Done()
	})
	lines, err := gloo.Collect(ctx, patterns.Take[[]byte](1).Execute(ctx, cmd.Execute(ctx, open)))
	if err != nil || len(lines) != 1 {
		t.Fatalf("got %q, %v, want one line before the input ends", lines, err)
	}
	return string(lines[0])
}
