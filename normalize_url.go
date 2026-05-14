package main

import (
	"net/url"
	"fmt"
	"strings"
)

func normalizeURL(URL string) (string, error) {
	u, err := url.Parse(URL)
	if err != nil {
		return "", err
	}
	normal := fmt.Sprintf("%s%s", u.Host, u.Path)
	normal = strings.ToLower(normal)
	normal = strings.TrimSuffix(normal, "/")
	return normal, nil
}
