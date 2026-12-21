package crawler

import (
	"fmt"
	"net/http"
)

func printResponse(resp *http.Response) {
	fmt.Println("Status:", resp.Status)
	fmt.Println("Status Code:", resp.StatusCode)
	fmt.Println("Protocol:", resp.Proto)
	fmt.Println("Content Type:", resp.Header.Get("Content-Type"))
	fmt.Printf("Body Type: %T\n", resp.Body)
}

func Fetch(client *http.Client, url string) (string, error) {

	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	printResponse(resp)
	return resp.Request.URL.String(), nil
}
