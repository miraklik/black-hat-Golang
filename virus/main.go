package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
)

func main() {
	println("Welcome to New Version")
	print("Enter your name: ")
	var name string
	fmt.Scanln(&name)
	fmt.Println("Welcome " + name)
	fmt.Println("Wait a few minutes")

	create_images()
}

func create_images() {
	for true {
		url := "https://images.steamusercontent.com/ugc/52453354080448818/543783B601D5A853E3F50907B9722A314DFD92B6/?imw=512&amp;imh=320&amp;ima=fit&amp;impolicy=Letterbox&amp;imcolor=%23000000&amp;letterbox=true"

		resp, err := http.Get(url)
		if err != nil {
			log.Fatalf("Error requesting %s: %v", url, err)
		}
		defer resp.Body.Close()

		name := rand.Int()
		file, err := os.Create(strconv.Itoa(name) + ".png")
		if err != nil {
			log.Fatalf("Failed to create file: %v", err)
		}
		defer file.Close()

		_, err = io.Copy(file, resp.Body)
		if err != nil {
			log.Fatalf("Failed to write to file: %v", err)
		}
	}
}
