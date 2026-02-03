package main

import (
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getH1FromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}

	header := doc.Find("h1").Text()
	return header
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}

	var firstParagraph string

	mainTag := doc.Find("main").Text()
	if mainTag != "" {
		firstParagraph = doc.Find("main").Find("p").First().Text()
		return firstParagraph
	}

	firstParagraph = doc.Find("p").First().Text()
	return firstParagraph
}