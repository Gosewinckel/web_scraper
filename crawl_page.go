package main

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
)

type config struct {
	pages map[string]PageData
	baseURL *url.URL
	mu *sync.Mutex
	concurrencyControl chan struct{}
	wg *sync.WaitGroup
	maxPages int
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	fmt.Println("crawling:", rawCurrentURL)
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	} 
	cfg.mu.Unlock()

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Println("error parsing current URL")
	}

	// check that both URLs have the same domain
	if !strings.Contains(cfg.baseURL.Host, currentURL.Host) {
		return
	}

	normalisedURL, err := normalizeURL(currentURL.String())
	if err != nil {
		fmt.Println("issue normalising URL:", err)
		return
	}

	visited := cfg.addPageVisit(normalisedURL)
	if visited {
		return
	}

	// get webpage html
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Println("error getting HTML from URL:", err)
		return
	}

	pageData := extractPageData(html, rawCurrentURL)
	cfg.setPageData(normalisedURL, pageData)
	
	urls, err := getURLsFromHTML(html, currentURL)
	if err != nil {
		fmt.Println("couldn't get URLS from HTML:", err)
		return
	}

	for _, url := range urls {
		cfg.wg.Add(1)
		go cfg.crawlPage(url)
	}
}

func (cfg *config) addPageVisit(normalisedURL string) bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	_, exists := cfg.pages[normalisedURL]
	if exists {
		return true
	} else {
		return false
	}
}

func (cfg *config) setPageData(normalisedURL string, data PageData) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	cfg.pages[normalisedURL] = data
}
