//go:build ignore

package weather

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

func TestScratchYandexDates3(t *testing.T) {
	p, err := GetPage(context.Background(), "https://yandex.ru/pogoda/ru/moscow/month")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := htmlquery.Parse(strings.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	nodes := htmlquery.Find(doc, NewYandex().(*yandexWeather).dayLocXPath)
	fmt.Printf("nodes: %d\n", len(nodes))
	for i, n := range nodes {
		var label, href string
		for s := n.PrevSibling; s != nil; s = s.PrevSibling {
			if s.Type == html.ElementNode && s.Data == "a" {
				for _, a := range s.Attr {
					switch a.Key {
					case "aria-label":
						label = a.Val
					case "href":
						href = a.Val
					}
				}
				break
			}
		}
		fmt.Printf("%2d: label=%-14q href=%q\n", i, label, href)
	}
}
