package weather

import (
	"context"
	"fmt"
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

func (g *yandexWeather) GetWeather(ctx context.Context, city CityName) (Data30, error) {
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

func (g *yandexWeather) GetProvider() string {
	return "Yandex"
}
