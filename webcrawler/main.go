package main

import (
	"fmt"
	"net/http"
	"time"
	"webcrawler/crawler"
)

func main() {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	html, err := crawler.Fetch(client, "https://www.bbc.com/news")
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = crawler.ExtractLinks(html)
	if err != nil {
		fmt.Println(err)
		return
	}
}
