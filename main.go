package main

import (
	"container/list"
	"os"

	"fmt"
	"net/http"

	// "os"
	"time"

	"flag"
	// "bufio"
	// "strings"
)

func main() {
	var url, urlFile string
	var urls = list.New()
	flag.StringVar(&url, "u", "", "Check with URL")
	flag.StringVar(&url, "url", "", "Check with URL")
	
	flag.StringVar(&urlFile, "f", "", "Check with File")
	flag.StringVar(&urlFile, "file", "", "Check with File")

	flag.Parse()

	if urlFile != "" {
		// file, err := os.ReadFile(urlFile)
		// if err != nil { 
		// 	fmt.Println("Can't read file from %s", urlFile) 
		// 	return
		// }


	} else if url != "" {
		urls.PushBack(url)
	} else {
		fmt.Println("Please provide a URL with (-u) or a file (-f)")
		return
	}
	
	fmt.Println("==================== Webwatch ====================")
	for {
		var now = time.Now()

		if urls.Len() == 1 {
			var response, err = http.Get(url)
			if err != nil { fmt.Println("Can't fetch body in url.") }	
			// body, err := io.ReadAll(response.Body)
			defer response.Body.Close()

			fmt.Printf("[%d-%02d-%02d | %02d:%02d:%02d] ", now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second())
			fmt.Printf("%s Status: %s\n", url, response.Status)
		}
		// fmt.Println(string(body))

		time.Sleep(5000 * time.Millisecond)
	}
}
