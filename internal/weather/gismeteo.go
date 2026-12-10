package weather

import (
	"context"
	"fmt"
	"strconv"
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

func (g *gismeteoWeather) GetWeather(ctx context.Context, city CityName) (*Data30, error) {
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
		maxtstr := htmlquery.SelectAttr(maxtNode, "value")
		maxt, err := strconv.Atoi(maxtstr)
		if err != nil {
			return nil, err
		}

		mintNode := htmlquery.FindOne(link, g.minTLocXPath)
		mintstr := htmlquery.SelectAttr(mintNode, "value")
		mint, err := strconv.Atoi(mintstr)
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

func (g *gismeteoWeather) GetProvider() string {
	return "Gismeteo"
}
