package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		log.Fatal("no website provided")
	}

	rawBaseURL := os.Args[1]

	maxCon := os.Args[2]
	
	maxPagesRaw := os.Args[3]

	maxPages, err := strconv.Atoi(maxPagesRaw)
	if err != nil {
		fmt.Printf("Error: Argument must be an integer")
		os.Exit(1)
	}


	maxConcurrency, err := strconv.Atoi(maxCon)
	if err != nil {
		fmt.Printf("Error: Argument must be an integer")
		os.Exit(1)
	}

	cfg, err := configure(rawBaseURL, maxConcurrency, maxPages)
	if err != nil {
		fmt.Printf("Error - configure: %v", err)
		return
	}

	fmt.Printf("starting crawl of: %s...\n", args[0])


	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()

	writeCSVReport(cfg.pages, "report.csv")
}
