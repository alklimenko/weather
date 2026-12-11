//go:build ignore

package weather

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
)

func TestScratchDaySelector(t *testing.T) {
	ctx := context.Background()

	check := func(name, selector string, attr string) {
		p, err := GetPage(ctx, map[string]string{
			"Yandex":    "https://yandex.ru/pogoda/ru/moscow/month",
			"Nuipogoda": "https://msk.nuipogoda.ru/погода-на-месяц",
			"Meteoprog": "https://www.meteoprog.com/ru/weather/Moscow/month/",
			"Gismeteo":  "https://www.gismeteo.ru/weather-moscow-4368/month/",
		}[name])
		if err != nil {
			fmt.Println(name, "GET ERR:", err)
			return
		}
		doc, err := htmlquery.Parse(strings.NewReader(p))
		if err != nil {
			fmt.Println(name, "PARSE ERR:", err)
			return
		}
		nodes := htmlquery.Find(doc, selector)
		fmt.Printf("== %s: %d nodes ==\n", name, len(nodes))
		for i, n := range nodes {
			if i >= 12 {
				break
			}
			info := htmlquery.SelectAttr(n, attr)
			if info == "" {
				info = strings.TrimSpace(htmlquery.InnerText(n))
			}
			if len(info) > 80 {
				info = info[:80]
			}
			fmt.Printf("  %2d: %s\n", i, info)
		}
	}

	check("Yandex", NewYandex().(*yandexWeather).dayLocXPath, "aria-label")
	check("Nuipogoda", NewNuipogoda().(*nuipogodaWeather).dayLocXPath, "href")
	check("Meteoprog", NewMeteoprog().(*meteoprogWeather).dayLocXPath, "")
	check("Gismeteo", NewGismeteo().(*gismeteoWeather).dayLocXPath, "")
}
