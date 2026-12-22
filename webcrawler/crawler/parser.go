package crawler

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

func ExtractLinks(htmlContent string) ([]string, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("error parsing HTML: %w", err)
	}
	fmt.Printf("%#v\n", doc)
	fmt.Printf("%#v\n", doc.FirstChild)
	fmt.Printf("%#v\n", doc.FirstChild.NextSibling)

	return nil, nil
}
