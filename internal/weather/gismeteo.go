package weather

import (
	"context"
	"fmt"
	"strings"

	"github.com/antchfx/htmlquery"
)

type gismeteoWeather struct {
	dayLocXPath  string
	minTLocXPath string
	maxTLocXPath string
}

func NewGismeteo() Weather {
	return &gismeteoWeather{
		dayLocXPath:  "//*[contains(@class,'row-item-month-date') and not(contains(@class,'is-past'))]/div[@class='temp']",
		minTLocXPath: "//div[@class='mint']/temperature-value",
		maxTLocXPath: "//div[@class='maxt']/temperature-value",
	}
}

var citiesIdsGismeteo = map[CityName]string{
	Chelyabinsk:     "weather-chelyabinsk-4565",
	Moscow:          "weather-moscow-4368",
	Irkutsk:         "weather-irkutsk-4787",
	Vladivostok:     "weather-vladivostok-4877",
	SaintPetersburg: "weather-sankt-peterburg-4079",
}

func (g *gismeteoWeather) getCityId(city CityName) (string, error) {
	return getCityId(city, citiesIdsGismeteo)
}

func (g *gismeteoWeather) getURL(city CityName) (string, error) {
	id, err := g.getCityId(city)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://www.gismeteo.ru/%s/month/", id), nil
}

func (g *gismeteoWeather) GetWeather(ctx context.Context, city CityName) (Data30, error) {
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

		maxt, err := intAttr(htmlquery.FindOne(link, g.maxTLocXPath), "value")
		if err != nil {
			return nil, err
		}

		mint, err := intAttr(htmlquery.FindOne(link, g.minTLocXPath), "value")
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

func (g *gismeteoWeather) GetProvider() string {
	return "Gismeteo"
}
