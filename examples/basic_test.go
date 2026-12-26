package hexdump_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-hexdump"
)

func ExampleHexdump_basic() {
	// echo "Hello, worlds!!" | hexdump
	output, _ := testable.Test(command.Hexdump(), "Hello, worlds!!\n")
	fmt.Print(output)
	// Output:
	// 0000000 6548 6c6c 2c6f 7720 726f 646c 2173 0a21
	// 0000010
}

func ExampleHexdump_canonical() {
	// echo "Hello" | hexdump -C
	output, _ := testable.Test(command.Hexdump(command.HexdumpCanonical), "Hello\n")
	fmt.Print(output)
	// Output:
	// 00000000  48 65 6c 6c 6f 0a                                 |Hello.|
	// 00000006
}
