//go:build ignore

package weather

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
)

func TestScratchGismeteoDates(t *testing.T) {
	p, err := GetPage(context.Background(), "https://www.gismeteo.ru/weather-moscow-4368/month/")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := htmlquery.Parse(strings.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	nodes := htmlquery.Find(doc, NewGismeteo().(*gismeteoWeather).dayLocXPath)
	fmt.Printf("nodes: %d\n", len(nodes))
	for i, n := range nodes {
		if i >= 8 {
			break
		}
		txt := strings.Join(strings.Fields(htmlquery.InnerText(n.Parent.Parent)), " ")
		if len(txt) > 100 {
			txt = txt[:100]
		}
		fmt.Printf("%2d: class=%q text=%q\n", i, htmlquery.SelectAttr(n.Parent.Parent, "class"), txt)
	}
}
