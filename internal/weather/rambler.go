package weather

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"time"
)

type ramblerWeather struct {
}

func NewRambler() Weather {
	return &ramblerWeather{}
}

var citiesIdsRambler = map[CityName]string{
	Chelyabinsk:     "v-chelyabinske",
	Moscow:          "v-moskve",
	Irkutsk:         "v-irkutske",
	Vladivostok:     "vo-vladivostoke",
	SaintPetersburg: "v-sankt-peterburge",
}

type Date time.Time

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)

	// Дата приходит в формате "2006-01-02"
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return err
	}

	*d = Date(t)
	return nil
}

func (d *Date) Time() time.Time {
	return time.Time(*d)
}

type rangeWeatherItem struct {
	NightTemperature int  `json:"night_temperature"`
	DayTemperature   int  `json:"day_temperature"`
	Date             Date `json:"date"`
}

type ramblerWeatherData struct {
	RangeWeather []rangeWeatherItem `json:"range_weather"`
}

func (g *ramblerWeather) getCityId(city CityName) (string, error) {
	return getCityId(city, citiesIdsRambler)
}

func (g *ramblerWeather) getURL(city CityName) (string, error) {
	id, err := g.getCityId(city)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://weather.rambler.ru/api/v3/month/?url_path=%s", id), nil
}

func (g *ramblerWeather) GetWeather(ctx context.Context, city CityName) (*Data30, error) {
	url, err := g.getURL(city)
	if err != nil {
		return nil, err
	}

	page, err := GetPage(ctx, url)
	if err != nil {
		return nil, err
	}

	w := ramblerWeatherData{}
	err = json.Unmarshal([]byte(page), &w)
	if err != nil {
		return nil, err
	}

	slices.SortFunc(w.RangeWeather, func(a, b rangeWeatherItem) int {
		if a.Date.Time().Before(b.Date.Time()) {
			return -1
		}
		if a.Date.Time().After(b.Date.Time()) {
			return 1
		}
		return 0
	})

	now := time.Now()
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	idx := 0
	for i, item := range w.RangeWeather {
		if n.Before(item.Date.Time()) {
			break
		}
		idx = i
	}

	w.RangeWeather = w.RangeWeather[idx:]

	var res Data30
	for i, v := range w.RangeWeather {
		if i >= len(res) {
			break
		}
		res[i].TMin = v.NightTemperature
		res[i].TMax = v.DayTemperature
	}
	return &res, nil
}

func (g *ramblerWeather) GetProvider() string {
	return "Rambler"
}
