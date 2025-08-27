package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"github.com/Binject/debug/pe"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: ./main NtOpenProcess")
		os.Exit(0)
	}

	hash := sha256.Sum256([]byte(os.Args[1]))
	function_hash := hex.EncodeToString(hash[:])

	fmt.Printf("%s\n", function_hash)
}

func FunctionFromHash(hash string) (uint16, error) {
	ntdll := string([]byte{'C', ':', '\\', '\\', 'W', 'i', 'n', 'd', 'o', 'w', 's', '\\', 'S', 'y', 's', 't', 'e', 'm', '3', '2', '\\', 'n', 't', 'd', 'l', 'l', '.', 'd', 'l', 'l'})

	pe_file, err := pe.Open(ntdll)
	if err != nil {
		return 0, err
	}
	defer pe_file.Close()

	exports, err := pe_file.Exports()
	if err != nil {
		return 0, err
	}

	for _, exp := range exports {
		h := sha256.Sum256([]byte(exp.Name))
		func_to_hash := hex.EncodeToString(h[:])

		if hash == func_to_hash {
			offset := RvaToOffset(pe_file, exp.VirtualAddress)
			bBytes, err := pe_file.Bytes()
			if err != nil {
				return 0, err
			}

			buff := bBytes[offset : offset+10]
			sysId := binary.LittleEndian.Uint16(buff[4:8])

			return sysId, nil
		}
	}

	return 0, errors.New("Function not found!")
}

func RvaToOffset(pefile *pe.File, rva uint32) uint32 {
	for _, hdr := range pefile.Sections {
		baseoffset := uint64(rva)
		if baseoffset > uint64(hdr.VirtualAddress) &&
			baseoffset < uint64(hdr.VirtualAddress+hdr.VirtualSize) {
			return rva - hdr.VirtualAddress + hdr.Offset
		}
	}

	return rva
}
