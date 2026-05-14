package main

import (
	"encoding/json"
	"sort"
	"os"
)

func writeJSONReport(pages map[string]PageData, filename string) error {
	keys := make([]string, 0, len(pages))
	for k := range pages {
		keys = append(keys, k)
	}

	sort.Strings(keys)
	data := []PageData{}
	for _, k := range keys {
		page := PageData{}
		page.URL = pages[k].URL
		page.Heading = pages[k].Heading
		page.FirstParagraph = pages[k].FirstParagraph
		page.OutgoingLinks = pages[k].OutgoingLinks
		page.ImageURLs = pages[k].ImageURLs

		data = append(data, page)
	}

	json, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filename, json, 0644)
	if err != nil {
		return err
	}
	return nil
}
