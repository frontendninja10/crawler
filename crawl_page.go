package main

import (
	"fmt"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	if cfg.pagesLen() >= cfg.maxPages {
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error - crawlPage: couldn't parse URL '%s': %v\n", rawCurrentURL, err)
		return
	}
	
	if currentURL.Hostname() != cfg.baseURL.Hostname() {
		return
	}

	normalizedUrl, err := normalizeUrl(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error - normalizeURL: couldn't normalize URL '%s': %v", rawCurrentURL, err)
		return
	}

	isFirst := cfg.addPageVisit(normalizedUrl)
	if !isFirst {
		return
	}


	fmt.Printf("crawling '%s'\n", rawCurrentURL)

	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error - getHTML: couldn't get HTML from '%s': %v", rawCurrentURL, err)
		return
	}

	pageData := extractPageData(htmlBody, rawCurrentURL)
	cfg.setPageData(normalizedUrl, pageData)


	for _, nextURL := range pageData.OutgoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(nextURL)
	}
}