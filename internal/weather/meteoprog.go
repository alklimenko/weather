package weather

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/antchfx/htmlquery"
)

type meteoprogWeather struct {
	dayLocXPath  string
	minTLocXPath string
	maxTLocXPath string
}

func NewMeteoprog() Weather {
	return &meteoprogWeather{
		dayLocXPath:  "//div[contains(@class,'py-2')]/div/div",
		maxTLocXPath: "/span[1]",
		minTLocXPath: "/span[2]",
	}
}

var citiesIdsMeteoprog = map[CityName]string{
	Chelyabinsk:     "Cheljabinsk",
	Moscow:          "Moscow",
	Irkutsk:         "Irkutsk",
	Vladivostok:     "Vladivostok",
	SaintPetersburg: "Stpetersburg",
}

func (g *meteoprogWeather) getCityId(city CityName) (string, error) {
	return getCityId(city, citiesIdsMeteoprog)
}

func (g *meteoprogWeather) getURL(city CityName) (string, error) {
	id, err := g.getCityId(city)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://www.meteoprog.com/ru/weather/%s/month/", id), nil
}

func (g *meteoprogWeather) GetWeather(ctx context.Context, city CityName) (*Data30, error) {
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

	t := time.Now().Weekday() - 1
	if t < 0 {
		t = 6
	}
	links = links[t:]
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

func (g *meteoprogWeather) GetProvider() string {
	return "MeteoProg"
}
