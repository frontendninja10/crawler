package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")

	client := &http.Client{}

	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %v", err)
	}

	defer res.Body.Close()

	if res.StatusCode > 399 {
		return "", fmt.Errorf("unexpected error")
	}

	if !strings.Contains(res.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("unexpected error")
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	return string(data), nil
}