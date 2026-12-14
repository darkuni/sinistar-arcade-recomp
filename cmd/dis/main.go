// Command dis disassembles the main program: dis <roms> start end
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/sinistar-arcade-recomp/internal/assets"
	"github.com/darkuni/sinistar-arcade-recomp/internal/m6809"
)

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	s, _ := strconv.ParseUint(os.Args[2], 16, 16)
	e, _ := strconv.ParseUint(os.Args[3], 16, 16)
	rd := func(a uint16) byte { return r.Main[a] }
	for pc := uint16(s); pc < uint16(e); {
		t, n := m6809.Disasm(rd, pc)
		fmt.Printf("%04x  %s\n", pc, t)
		pc += uint16(n)
	}
}
