package weather

import (
	"context"
	"fmt"
	"strconv"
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

func (g *nuipogodaWeather) GetWeather(ctx context.Context, city CityName) (*Data30, error) {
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

	var res Data30
	links := htmlquery.Find(doc, g.dayLocXPath)
	for i, link := range links {
		if i > 29 {
			break
		}

		maxtNode := htmlquery.FindOne(link, g.maxTLocXPath)
		maxtstr := htmlquery.InnerText(maxtNode)
		maxt, err := strconv.Atoi(NormNumber(maxtstr))
		if err != nil {
			return nil, err
		}

		mintNode := htmlquery.FindOne(link, g.minTLocXPath)
		mintstr := htmlquery.InnerText(mintNode)
		mint, err := strconv.Atoi(NormNumber(mintstr))
		if err != nil {
			return nil, err
		}

		res[i] = Data{
			TMax: maxt,
			TMin: mint,
		}
	}

	return &res, nil
}

func (g *nuipogodaWeather) GetProvider() string {
	return "Nuipogoda"
}
