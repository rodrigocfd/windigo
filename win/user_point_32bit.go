//go:build windows && (386 || arm)

package win

// Serializes the POINT into syscall arguments.
//
// On 32-bit, a POINT passed by value occupies two words: X followed by Y.
// Packing both into a single uintptr (as done on 64-bit) truncates Y away.
func (p *POINT) syscallArgs() []uintptr {
	return []uintptr{uintptr(p.X), uintptr(p.Y)}
}
