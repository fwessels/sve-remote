package main

import (
	"fmt"
	"testing"
)

func TestExec(t *testing.T) {
	const input = `
	z1 = | 10 0f 0e 0d | 0c 0b 0a 09 | 08 07 06 05 | 04 03 02 01 |
	p1 =    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0  
	p2 =    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0  
	p3 =    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  0  
	p4 =    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  1  
`

	asm := `
	compact z2.s, p1, z1.s
	compact z3.s, p2, z1.s
	compact z4.s, p3, z1.s
	compact z5.s, p4, z1.s
	`

	z, p := parseInput(input)
	fmt.Print(exec(asm, z, p))
}

func BenchmarkExec(b *testing.B) {

	const input = `
	z1 = | 10 0f 0e 0d | 0c 0b 0a 09 | 08 07 06 05 | 04 03 02 01 |
	p1 =    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0  
	p2 =    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0  
	p3 =    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  0  
	p4 =    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  1  
`

	asm := `
	compact z2.s, p1, z1.s
	compact z3.s, p2, z1.s
	compact z4.s, p3, z1.s
	compact z5.s, p4, z1.s
	`

	z, p := parseInput(input)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		exec(asm, z, p)
	}
}

// func TestSplitBody(t *testing.T) {

// 	const body = `	z1 = | 10 0f 0e 0d | 1c 2b 3a 49 | 08 07 06 05 | 04 03 02 01 |
// 	p1 =    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0
// 	p2 =    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  1    ·  ·  ·  0
// 	p3 =    ·  ·  ·  1    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  0
// 	p4 =    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  0    ·  ·  ·  1

// ---

// 	compact z2.s, p1, z1.s
// 	compact z3.s, p2, z1.s
// 	compact z4.s, p3, z1.s
// 	compact z5.s, p4, z1.s
// `

// 	init, asm := splitBody(body)
// 	fmt.Println("===============")
// 	fmt.Print(init)
// 	fmt.Println("===============")
// 	fmt.Print(asm)
// 	fmt.Println("===============")

// }

