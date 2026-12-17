package main

import (
	"container/list"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"bufio"
	"flag"
	"strings"
)

func checkURL(url string, wg *sync.WaitGroup) {
	defer wg.Done()

	var now = time.Now()
	var response, err = http.Get(url)
	if err != nil { 
		fmt.Printf("Error fetch body in url %s.\n", url)
		return
	}
	defer response.Body.Close()

	fmt.Printf("[%d-%02d-%02d | %02d:%02d:%02d] ", now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second())
	fmt.Printf("%s Status: %s\n", url, response.Status)

}

func main() {
	var url, urlFile string
	var urls = list.New()
	flag.StringVar(&url, "u", "", "Check with URL")
	flag.StringVar(&url, "url", "", "Check with URL")
	
	flag.StringVar(&urlFile, "f", "", "Check with File")
	flag.StringVar(&urlFile, "file", "", "Check with File")

	flag.Parse()

	if urlFile != "" {
		file, err := os.Open(urlFile)
		if err != nil { 
			fmt.Printf("Error read file from %s.\n", urlFile) 
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if (line != "") {
				urls.PushBack(line);
			}
		}

	} else if url != "" {
		urls.PushBack(url)
	} else {
		fmt.Println("Please provide a URL with (-u) or a file (-f)")
		return
	}
	
	fmt.Println("==================== Webwatch ====================")
	for {
		var wg sync.WaitGroup

		for i := urls.Front(); i != nil; i = i.Next()  {
			url := i.Value.(string)
				
			wg.Add(1)
			go checkURL(url, &wg)
		}

		wg.Wait()
		// fmt.Println(string(body))

		time.Sleep(5000 * time.Millisecond)
	}
}
