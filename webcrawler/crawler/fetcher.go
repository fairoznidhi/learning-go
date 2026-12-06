package crawler

import "net/http"

func Fetch(client *http.Client, url string) (string, error) {

	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
}
