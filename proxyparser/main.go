package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
)

func main() {
	file, err := os.Open("proxies.txt")
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	outFile, err := os.Create("out.txt")
	if err != nil {
		log.Fatalf("Failed to create file: %v", err)
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	scanner := bufio.NewScanner(file)

	uniqueProxies := make(map[string]struct{})
	for scanner.Scan() {
		url := scanner.Text()
		resp, err := http.Get(url)
		if err != nil {
			log.Fatalf("Failed to make request: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatalf("Failed to read response body: %v", err)
		}

		re := regexp.MustCompile(`\d+\.\d+\.\d+\.\d+:\d+`)

		proxies := re.FindAllString(string(body), -1)

		fmt.Print("Proxies:\n")
		for _, proxy := range proxies {
			if _, ok := uniqueProxies[proxy]; !ok {
				uniqueProxies[proxy] = struct{}{}
				fmt.Fprintf(writer, "%s\n", proxy)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	writer.Flush()
}
