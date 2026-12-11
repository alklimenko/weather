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

func TestScratchMeteoprogDates2(t *testing.T) {
	p, err := GetPage(context.Background(), "https://www.meteoprog.com/ru/weather/Moscow/month/")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := htmlquery.Parse(strings.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	nodes := htmlquery.Find(doc, NewMeteoprog().(*meteoprogWeather).dayLocXPath)
	for i, n := range nodes {
		if i >= 6 {
			break
		}
		fmt.Printf("== node %d ==\n", i)
		lvl := 0
		for p := n; p != nil && lvl < 5; p = p.Parent {
			if p.Type != html.ElementNode {
				continue
			}
			txt := strings.Join(strings.Fields(htmlquery.InnerText(p)), " ")
			if len(txt) > 120 {
				txt = txt[:120]
			}
			fmt.Printf("  up%d <%s class=%q> %q\n", lvl, p.Data, htmlquery.SelectAttr(p, "class"), txt)
			lvl++
		}
	}
}
