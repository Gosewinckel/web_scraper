package main

import (
	"strings"
	"fmt"
	"net/url"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL string 				`json:"url"`
	Heading string			`json:"heading"`
	FirstParagraph string	`json:"first_paragraph"`
	OutgoingLinks []string	`json:"outgoing_links"`
	ImageURLs []string		`json:"image_urls"`
}

func getHeadingFromHTML(html string) string {
	body := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		fmt.Println("html not read properly")
		return ""
	}

	heading := doc.Find("h1")
	
	if heading.Length() == 0 {
		heading = doc.Find("h2")
	}

	if heading.Length() > 0 {
		return heading.First().Text()
	} else {
		return ""
	}
}

func getFirstParagraphFromHTML(html string) string {
	body := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		fmt.Println("didn't read html properly")
		return ""
	}

	para := doc.Find("main")
	if para.Length() > 0 {
		para = para.First().Find("p")
	}

	if para.Length() == 0 {
		para = doc.Find("p")
	}

	if para.Length() > 0 {
		return para.First().Text()
	} else {
		return ""
	}
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	body := strings.NewReader(htmlBody)
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		fmt.Println("error reading HTML")
		return nil, err
	}
	
	urls := []string{}
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		val, exists := s.Attr("href")
		if !exists {
			s.Remove()
			return
		}
		url, err := url.Parse(val)
		if err != nil {
			fmt.Println("error parsing URL")
			return 
		}
		if !url.IsAbs() {
			url = baseURL.ResolveReference(url)
		}
		urls = append(urls, url.String())
	})
	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	body := strings.NewReader(htmlBody)
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		fmt.Println("error reading HTML")
		return nil, err
	}

	images := []string{}
	doc.Find("img[src]").Each(func(i int, s *goquery.Selection) {
		val, exists := s.Attr("src")
		if !exists {
			s.Remove()
		}
		image, err := url.Parse(val)
		if err != nil {
			fmt.Println("error parsing URL")
			return
		}
		if !image.IsAbs() {
			image = baseURL.ResolveReference(image)
		}
		images = append(images, image.String())
	})
	return images, nil
}

func extractPageData(html string, pageURL string) PageData {
	page := PageData{}
	page.URL = pageURL
	page.FirstParagraph = getFirstParagraphFromHTML(html)
	page.Heading = getHeadingFromHTML(html)

	u, err := url.Parse(pageURL)
	if err != nil {
		fmt.Println("could not parse URL")
		return PageData{}
	}
	links, err := getURLsFromHTML(html, u)
	if err != nil {
		fmt.Println("Unexpected error getting URLs")
		return PageData{}
	}
	page.OutgoingLinks = links

	images, err := getImagesFromHTML(html, u)
	if err != nil {
		fmt.Println("Unexpected error getting images from HTML")
		return PageData{}
	}
	page.ImageURLs = images
	return page
}
