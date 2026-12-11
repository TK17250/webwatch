package main

import (
	"fmt"
	"net/http"
	// "os"
	"time"

	"flag"
	// "bufio"
	// "strings"
)

func main() {
	var url string
	flag.StringVar(&url, "u", "http://example.com", "Check with URL")
	flag.StringVar(&url, "url", "http://example.com", "Check with URL")

	// if len(os.Args) > 0 { 
	// 	url = os.Args[1]
	// }
	// var year, month, day = now.Date()

	flag.Parse()

	fmt.Println("==================== Webwatch ====================")
	for {
		var now = time.Now()

		var response, err = http.Get(url)
		if err != nil { fmt.Println("Can't fetch body in url.") }	
		// body, err := io.ReadAll(response.Body)
		defer response.Body.Close()

		fmt.Printf("[%d-%02d-%02d | %02d:%02d:%02d] ", now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second())
		fmt.Printf("%s Status: %s\n", url, response.Status)
		
		// fmt.Println(string(body))

		time.Sleep(5000 * time.Millisecond)
	}
}
