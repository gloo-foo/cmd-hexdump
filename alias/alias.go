package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-hexdump"
)

// Option is one setting of [Hexdump].
type Option = command.Option

// Hexdump re-exports the constructor.
func Hexdump(options ...Option) gloo.Command[[]byte, []byte] { return command.Hexdump(options...) }

// -C flag: canonical hex+ASCII display
const Canonical = command.HexdumpCanonical

// default: not canonical
const NoCanonical = command.HexdumpNoCanonical
