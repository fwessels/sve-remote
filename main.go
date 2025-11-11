package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	sve_as "github.com/fwessels/sve-as"
)

// TODO
// - [ ] REST API for external access
//   - [ ] input: source assembly
//   - [ ] input: hexdump (opcodes + args)
// - [ ]
//
// DONE
// - [x] diff input and output registers

// Define a function signature matching our generated assembly function
type FuncType func()

func call(asm string, z [][4]uint32, p [][16]bool) string {

	code := make([]uint32, 0, 100)

	for _, line := range strings.Split(asm, "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		// fmt.Println(line)
		if oc, oc2, err := sve_as.Assemble(line); err == nil {
			code = append(code, oc)
			if oc2 != 0 {
				code = append(code, oc2)
			}
		} else {
			fmt.Printf("*** err: %v\n", err)
		}
	}

	const scratch = 1024

	// Allocate executable memory
	protect := syscall.PROT_READ | syscall.PROT_WRITE | syscall.PROT_EXEC
	flags := syscall.MAP_ANON | syscall.MAP_PRIVATE
	mem, err := syscall.Mmap(-1, 0, scratch+scratch /* len(code)*4*/, protect, flags)
	if err != nil {
		panic(err)
	}

	base := mem[0x400:]

	// Copy machine code into allocated memory
	for i := range code {
		binary.LittleEndian.PutUint32(base[i*4:], code[i])
	}

	//	fmt.Print(hex.Dump(mem[0x400:0x430]))

	putZ := func(r int) {
		for i := range z[r] {
			binary.LittleEndian.PutUint32(mem[16*r+4*i:], z[r][i])
		}
	}
	putPred := func(r int) {
		var v uint16
		for i, b := range p[r] {
			if b {
				v |= 1 << i
			}
		}
		binary.LittleEndian.PutUint16(mem[512+2*r:], v)
	}
	printVector := func(vector []byte) string {
		rev := func(s string) string {
			return fmt.Sprintf("%s %s %s %s", s[9:11], s[6:8], s[3:5], s[0:2])
		}

		h := hex.Dump(vector)
		return "| " + rev(h[47:58]) + " | " + rev(h[35:46]) + " | " + rev(h[22:33]) + " | " + rev(h[10:21]) + " |"
	}

	for i := range z {
		putZ(i)
	}
	for i := range p {
		putPred(i)
	}

	orig := make([]byte, 32*16)
	copy(orig, mem[:len(orig)])

	{
		// Convert the memory address to a function pointer
		ptr := unsafe.Pointer(&base)

		// Not doing this can cause exceptions during GC sweep
		_ = fmt.Sprintf("%x\n", ptr)

		{
			execFunc := *(*FuncType)(unsafe.Pointer(&ptr))

			// Call the dynamically generated function
			execFunc()
		}
	}

	out := strings.Builder{}

	for r := 0; r < 32; r++ {
		if !bytes.Equal(mem[r*16:(r+1)*16], orig[r*16:(r+1)*16]) {
			out.WriteString(fmt.Sprintf("z%d = ", r) + printVector(mem[r*16:(r+1)*16]) + "\n")
		}
	}

	// Cleanup (unmap the memory)
	if err = syscall.Munmap(mem); err != nil {
		panic(err)
	}

	return out.String()
}

func exec(asm string, z [][4]uint32, p [][16]bool) string {

	loadZ, storeZ := strings.Builder{}, strings.Builder{}
	for r := 0; r < 32; r++ {
		ret := ""
		if r < 31 {
			ret = "\n"
		}
		loadZ.WriteString(fmt.Sprintf("	ldr z%d, [x2, #%d, MUL VL]%s", r, r, ret))
		storeZ.WriteString(fmt.Sprintf("	str z%d, [x2, #%d, MUL VL]%s", r, r, ret))
	}

	loadP, storeP := strings.Builder{}, strings.Builder{}
	for r := 0; r < 16; r++ {
		ret := ""
		if r < 15 {
			ret = "\n"
		}
		loadP.WriteString(fmt.Sprintf("	ldr p%d, [x3, #%d, MUL VL]%s", r, r, ret))
		storeP.WriteString(fmt.Sprintf("	str p%d, [x3, #%d, MUL VL]%s", r, r, ret))
	}

	sve := `
	adr x2, #-1024
	adr x3, #-516
` + loadZ.String() + `
` + loadP.String() + `
` + asm + `
` + storeZ.String() + `
` + storeP.String() + `
	ret
`

	return call(sve, z, p)
}

func parseInput(input string) (z [][4]uint32, p [][16]bool) {
	z, p = make([][4]uint32, 32), make([][16]bool, 16)

	parseVector := func(vector string) (z [4]uint32) {
		flds := strings.Split(strings.TrimSpace(vector), "|")
		if len(flds) == 4+2 {
			flds = flds[1:5] // drop empty start and end
			for i := range flds {
				val := strings.ReplaceAll(flds[len(flds)-1-i], " ", "")
				if uv, err := strconv.ParseUint(val, 16, 64); err == nil {
					z[i] = uint32(uv)
				}
			}
		} else {
			panic("unexpected number of fields")
		}
		return
	}

	parsePred := func(pred string) (p [16]bool) {
		flds := strings.Fields(pred)
		for i := range flds {
			p[i] = flds[len(flds)-1-i] == "1"
		}
		return
	}

	for _, line := range strings.Split(input, "\n") {
		line := strings.TrimSpace(line)
		if assign := strings.Split(line, " = "); len(assign) >= 2 {
			if strings.HasPrefix(assign[0], "p") {
				if preg, err := strconv.Atoi(assign[0][1:]); err == nil {
					p[preg] = parsePred(assign[1])
					// fmt.Printf("p%d = %v\n", preg, p[preg])
				}
			} else if strings.HasPrefix(assign[0], "z") {
				if zreg, err := strconv.Atoi(assign[0][1:]); err == nil {
					z[zreg] = parseVector(assign[1])
					// fmt.Printf("z%d = %v\n", zreg, z[zreg])
				}
			}
		}
	}
	return
}

func hoofd() {

	const input = `
z1 = | 10 0f 0e 0d | 0c 0b 0a 09 | 08 07 06 05 | 04 03 02 01 |
p1 =    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0  
`

	z, p := parseInput(input)
	asm := `
	compact z2.s, p1, z1.s
	// sel z3.s, p1, z1.s, z2.s
	// add z4.s, z1.s, z2.s
	// mul z5.s, p1/m, z1.s, z2.s
	// sub z6.s, z1.s, z2.s
`

	fmt.Print(exec(asm, z, p))
}

func main() {

	// hoofd()

	server()
}

