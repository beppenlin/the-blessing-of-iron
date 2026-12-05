package main

/*
#include "lz4hc.h"
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// The accepted UnityFS blocks use LZ4 HC level 9. Only blocks proved identical
// under this specific codec are assigned this encoding by the package builder.
func compressHC9(raw []byte, packedSize int) ([]byte, error) {
	if len(raw) == 0 || packedSize < 1 {
		return nil, fmt.Errorf("invalid HC9 block size")
	}
	packed := make([]byte, packedSize)
	size := C.LZ4_compress_HC((*C.char)(unsafe.Pointer(&raw[0])), (*C.char)(unsafe.Pointer(&packed[0])),
		C.int(len(raw)), C.int(packedSize), 9)
	if int(size) != packedSize {
		return nil, fmt.Errorf("HC9 produced %d bytes, expected %d", int(size), packedSize)
	}
	return packed, nil
}
