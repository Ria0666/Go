//go:build !solution

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: urlfetch <url1> <url2> ...")
		os.Exit(1)
	}

	for _, url := range os.Args[1:] {
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			fmt.Printf("fetch: Get %s: unsupported protocol scheme \"\"\n", url)
			os.Exit(1)
		}

		resp, err := http.Get(url)
		if err != nil {
			fmt.Printf("fetch: Get %s: %v\n", url, err)
			os.Exit(1)
		}
		defer resp.Body.Close()

		fmt.Printf("Response for %s: %s\n", url, resp.Status)
		_, err = fmt.Printf("Content:\n")
		if err != nil {
			fmt.Println("Error printing content:", err)
			os.Exit(1)
		}

		_, err = io.Copy(os.Stdout, resp.Body)
		if err != nil {
			fmt.Println("Error copying response body:", err)
			os.Exit(1)
		}
	}
}
