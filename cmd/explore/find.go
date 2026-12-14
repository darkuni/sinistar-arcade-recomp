package main

import (
	"fmt"
	"os"
)

// dumpRAM writes $9800-$bfff, $d000-$dfff and the CMOS for research.
func dumpRAM(b interface{ Peek(uint16) byte }, name string) {
	buf := make([]byte, 0x10000)
	for a := 0x9000; a < 0xe000; a++ {
		buf[a] = b.Peek(uint16(a))
	}
	os.WriteFile(name, buf, 0o644)
	_ = fmt.Sprint
}
