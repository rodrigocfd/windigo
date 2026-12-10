//go:build windows && (amd64 || arm64)

package win

import (
	"github.com/rodrigocfd/windigo/internal/utl"
)

// Serializes the POINT into syscall arguments.
//
// On 64-bit, a POINT passed by value occupies a single word, with X in the
// low 32 bits and Y in the high 32 bits.
func (p *POINT) syscallArgs() []uintptr {
	return []uintptr{uintptr(utl.Make64(uint32(p.X), uint32(p.Y)))}
}
