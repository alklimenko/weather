package weather

import (
	"context"
	"fmt"
	"strings"

	"github.com/antchfx/htmlquery"
)

type nuipogodaWeather struct {
	dayLocXPath  string
	minTLocXPath string
	maxTLocXPath string
}

func NewNuipogoda() Weather {
	return &nuipogodaWeather{
		dayLocXPath:  "//div[@id='qf']/div[@class='rf' and @data-empty='false']/div[@class='qi']/div[@class='ri']/a",
		maxTLocXPath: "/div[@class='si']",
		minTLocXPath: "/div[@class='ti']",
	}
}

var citiesIdsNuipogoda = map[CityName]string{
	Chelyabinsk:     "chelyabinsk",
	Moscow:          "msk",
	Irkutsk:         "irkutsk",
	Vladivostok:     "vladivostok",
	SaintPetersburg: "spb",
}

func (g *nuipogodaWeather) getCityId(city CityName) (string, error) {
	return getCityId(city, citiesIdsNuipogoda)
}

func (g *nuipogodaWeather) getURL(city CityName) (string, error) {
	id, err := g.getCityId(city)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://%s.nuipogoda.ru/погода-на-месяц", id), nil
}

func (g *nuipogodaWeather) GetWeather(ctx context.Context, city CityName) (Data30, error) {
	url, err := g.getURL(city)
	if err != nil {
		return nil, err
	}

	page, err := GetPage(ctx, url)
	if err != nil {
		return nil, err
	}

	doc, err := htmlquery.Parse(strings.NewReader(page))
	if err != nil {
		return nil, err
	}

	links := htmlquery.Find(doc, g.dayLocXPath)
	res := make(Data30, 0, maxDays)
	for _, link := range links {
		if len(res) >= maxDays {
			break
		}

		maxt, err := intText(htmlquery.FindOne(link, g.maxTLocXPath))
		if err != nil {
			return nil, err
		}

		mint, err := intText(htmlquery.FindOne(link, g.minTLocXPath))
		if err != nil {
			return nil, err
		}

		res = append(res, Data{
			TMax: maxt,
			TMin: mint,
		})
	}

	if len(res) == 0 {
		return nil, fmt.Errorf("%w (%s)", ErrNoData, city)
	}

	return res, nil
}

func (g *nuipogodaWeather) GetProvider() string {
	return "Nuipogoda"
}
