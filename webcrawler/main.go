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
	_, err := crawler.Fetch(client, "https://www.bbc.com/news")
	if err != nil {
		fmt.Println(err)
	}
}
