package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
	"strconv"
)

func main() {
	cli := os.Args

	// find URL
	if len(cli) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	} 
	URL := cli[1]
	
	maxConcNum := 1
	var err error
	if len(cli) > 2 {
		arg := cli[2]
		maxConcNum, err = strconv.Atoi(arg)
		if err != nil {
			os.Exit(1)
		}
	}

	maxPages := 10
	if len(cli) > 3 {
		maxPages, err = strconv.Atoi(cli[3])
		if err != nil {
			os.Exit(1)
		}
	}

	fmt.Println("starting crawl of:", URL)


	baseURL, err := url.Parse(URL)
	if err != nil {
		fmt.Println("couldn't parse baseURL")
		os.Exit(1)
	}

	cc := make(chan struct{}, maxConcNum)

	cfg := config {
		pages: map[string]PageData{},
		baseURL: baseURL,
		mu: &sync.Mutex{},
		concurrencyControl: cc,
		wg: &sync.WaitGroup{},
		maxPages: maxPages,
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(URL)
	cfg.wg.Wait()


	if err := writeJSONReport(cfg.pages, "report.json"); err != nil {
		fmt.Printf("Error - writeJSONReport: %v\n", err)
	}
}
