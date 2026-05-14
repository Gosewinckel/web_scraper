package main

import (
	"net/http"
	"io"
	"time"
	"fmt"
	"strings"
)

func getHTML(rawURL string) (string, error) {
	client := & http.Client {
		Timeout: 10 * time.Second,
	}
	
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		fmt.Println("error creating http request: ", err)
		return "", err
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("error making http request", err)
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		fmt.Println("http error code:", resp.StatusCode)
		return "", fmt.Errorf("http status:", resp.StatusCode)
	}

	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("Content-Type is not text/html")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error reading response body", err)
		return "", err
	}
	
	return string(body), nil
}
