package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("Error creating file: %v", err)
	}

	writer := csv.NewWriter(file)
	if err = writer.Write([]string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"}); err != nil {
		return fmt.Errorf("Error writing header row")
	}

	for _, pagedata := range pages {
		writer.Write([]string{pagedata.URL, pagedata.H1, pagedata.FirstParagraph, strings.Join(pagedata.OutgoingLinks, ";"), strings.Join(pagedata.ImageURLs, ";")})
	}

	return nil
}