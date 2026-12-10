package weather

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/antchfx/htmlquery"
)

type yandexWeather struct {
	dayLocXPath  string
	minTLocXPath string
	maxTLocXPath string
}

func NewYandex() Weather {
	return &yandexWeather{
		dayLocXPath:  "//div[contains(@class,'MonthCalendar_calendar__item__') and not(contains(@class,'mobileHidden'))]/div/div[contains(@class,'MonthCalendarDay_day__info__')]",
		maxTLocXPath: "//p/span[1]",
		minTLocXPath: "//p/span[2]",
	}
}

var citiesIdsYandex = map[CityName]string{
	Chelyabinsk:     "chelyabinsk",
	Moscow:          "moscow",
	Irkutsk:         "irkutsk",
	Vladivostok:     "vladivostok",
	SaintPetersburg: "saint-petersburg",
}

func (g *yandexWeather) getCityId(city CityName) (string, error) {
	return getCityId(city, citiesIdsYandex)
}

func (g *yandexWeather) getURL(city CityName) (string, error) {
	id, err := g.getCityId(city)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://yandex.ru/pogoda/ru/%s/month", id), nil
}

func (g *yandexWeather) GetWeather(ctx context.Context, city CityName) (*Data30, error) {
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
		maxtstr = NormNumber(maxtstr)
		maxt, err := strconv.Atoi(maxtstr)
		if err != nil {
			return nil, err
		}
		mintNode := htmlquery.FindOne(link, g.minTLocXPath)
		mintstr := htmlquery.InnerText(mintNode)
		mintstr = NormNumber(mintstr)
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

func (g *yandexWeather) GetProvider() string {
	return "Yandex"
}
