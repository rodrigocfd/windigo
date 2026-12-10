//go:build windows

package win

import (
	"testing"
	"unsafe"
)

// Guards the ABI of POINT passed by value to Win32: one word on 64-bit
// (X low, Y high), two words on 32-bit (X, then Y).
func TestPointSyscallArgs(t *testing.T) {
	pt := POINT{X: -5, Y: 258}
	args := pt.syscallArgs()

	if unsafe.Sizeof(uintptr(0)) == 8 {
		if len(args) != 1 {
			t.Fatalf("64-bit: expected 1 word, got %d", len(args))
		}
		if uint32(args[0]) != uint32(pt.X) || uint32(args[0]>>32) != uint32(pt.Y) {
			t.Fatalf("64-bit: got 0x%X, want X low / Y high", uint64(args[0]))
		}
	} else {
		if len(args) != 2 {
			t.Fatalf("32-bit: expected 2 words, got %d", len(args))
		}
		if int32(args[0]) != pt.X || int32(args[1]) != pt.Y {
			t.Fatalf("32-bit: got %v, want [X Y]", args)
		}
	}
}
