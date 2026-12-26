package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Hexdump]. The option is [HexdumpCanonical].
type Option = gloo.Option[Settings]

// hexdumpCanonicalFlag selects between the two forms of a row (-C).
type hexdumpCanonicalFlag bool

const (
	// HexdumpCanonical shows single bytes and their characters (-C).
	HexdumpCanonical hexdumpCanonicalFlag = true
	// HexdumpNoCanonical is the default: show two-byte words.
	HexdumpNoCanonical hexdumpCanonicalFlag = false
)

// Settings is what the options of one [Hexdump] call select.
type Settings struct{ layout layout }

// Configure selects the form of a row.
func (v hexdumpCanonicalFlag) Configure(Settings) Settings {
	if v {
		return Settings{layout: canonical()}
	}
	return Settings{layout: words()}
}
