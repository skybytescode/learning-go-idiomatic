package main

import (
	"fmt"
	"unsafe"
)

// unsafe — use only when necessary for:
// 1. Converting external binary data
// 2. Zero-copy string/slice conversions
// 3. Precise memory layout control

func main() {
	// Sizes and alignment
	type Example struct {
		A bool    // 1 byte
		B int32   // 4 bytes (3 bytes padding after A)
		C float64 // 8 bytes
	}
	fmt.Printf("Example size: %d\n", unsafe.Sizeof(Example{}))
	fmt.Printf("A offset: %d\n", unsafe.Offsetof(Example{}.A))
	fmt.Printf("B offset: %d\n", unsafe.Offsetof(Example{}.B))
	fmt.Printf("C offset: %d\n", unsafe.Offsetof(Example{}.C))

	// Packed struct (field order matters for size)
	type Packed struct {
		A bool    // 1 byte
		B bool    // 1 byte
		C int16   // 2 bytes
		D int32   // 4 bytes
	}
	fmt.Printf("Packed size: %d\n", unsafe.Sizeof(Packed{}))

	// Convert float64 bits to uint64 (legal unsafe use)
	f := 3.14
	bits := *(*uint64)(unsafe.Pointer(&f))
	fmt.Printf("%.2f bits: 0x%x\n", f, bits)

	// Unsafe string to bytes (avoid allocation)
	// WARNING: the returned []byte must not be modified
	s := "hello"
	sp := unsafe.StringData(s)     // Go 1.20+
	fmt.Println(unsafe.Slice(sp, len(s))) // [104 101 108 108 111]

	// unsafe.SliceData / unsafe.String (Go 1.20+)
	b := []byte{72, 101, 108, 108, 111}
	str := unsafe.String(&b[0], len(b))
	fmt.Println(str) // Hello
}
