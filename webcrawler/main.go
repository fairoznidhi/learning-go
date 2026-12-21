package main

import (
	"net/http"
	"time"
	"webcrawler/crawler"
)

func main() {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	crawler.Fetch(client, "xyz.com")
}
