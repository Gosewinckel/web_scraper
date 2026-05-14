package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name string
		inputHTML string
		expected string
	}{
		{
			name: "first example",
			inputHTML: "<html><body><h1>Test Title</h1></body></html>",
			expected: "Test Title",
		},
		{
			name: "h2",
			inputHTML: "<html><body><h2>Test 2 Title</h2></body></html>",
			expected: "Test 2 Title",
		},
		{
			name: "empty test",
			inputHTML: "",
			expected: "",
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name string
		inputHTML string
		expected string
	}{
		{
			name: "first test",
			inputHTML: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<p>Main paragraph.</p>
				</main>
			</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name: "no main body",
			inputHTML: "<html><p>Main para</p></html>",
			expected: "Main para",
		},
		{
			name: "empty test",
			inputHTML: "",
			expected: "",
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("test %v - '%s' FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name string
		inputURL string
		inputBody string
		expected []string
	}{
		{
			name: "hasURL",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`,
			expected: []string{"https://crawler-test.com"},
		},
		{
			name: "relative URL",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body><a href="/path"><span>Boot.dev</span></a></body></html>`,
			expected: []string{"https://crawler-test.com/path"},
		},
		{
			name: "relative and absolute URLs",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a><a href="/path"></a></body></html>`,
			expected: []string{"https://crawler-test.com", "https://crawler-test.com/path"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("could not parse input url: %v", tc.inputURL)
				return
			}

			actual, err := getURLsFromHTML(tc.inputBody, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("expected: %v got: %v", tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name string
		inputURL string
		inputBody string
		expected []string
	}{
		{
			name: "logo test",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body><img src="/logo.png" alt="Logo"></body></html>`,
			expected: []string{"https://crawler-test.com/logo.png"},
		},
		{
			name: "eggs benny test",
			inputURL: "https://crawler-test.com",
			inputBody:`<html><body><img src="/logo.png" alt="Logo"><img src="/eggsbenny.img" alt="eggs"></body></html>`,
			expected: []string{"https://crawler-test.com/logo.png", "https://crawler-test.com/eggsbenny.img"},
		},
		{
			name: "nothing",
			inputURL: "https://crawler-test.com",
			inputBody: "",
			expected: []string{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t * testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("could not read test url")
				return
			}

			images, err := getImagesFromHTML(tc.inputBody, baseURL)
			if err != nil {
				t.Errorf("unexpected error")
				return
			}

			if !reflect.DeepEqual(images, tc.expected) {
				t.Errorf("expected: %v got: %v", tc.expected, images)
				return
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name string
		inputURL string
		inputBody string
		expected PageData
	}{
		{
			name: "everything test",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body>
					<h1>Test Title</h1>
					<p>This is the first paragraph.</p>
					<a href="/link1">Link 1</a>
					<img src="/image1.jpg" alt="Image 1">
				</body></html>`,
				expected: PageData{
					URL:             "https://crawler-test.com",
					Heading:         "Test Title",
					FirstParagraph: "This is the first paragraph.",
					OutgoingLinks:  []string{"https://crawler-test.com/link1"},
					ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.inputBody, tc.inputURL)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("expected: %v, got: %v", tc.expected, actual)
			}
		})
	}
}
