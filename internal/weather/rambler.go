package weather

import (
	"context"
	"encoding/json"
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
	IsPrevDate       bool `json:"is_prev_date"`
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

func (g *ramblerWeather) GetWeather(ctx context.Context, city CityName) (Data30, error) {
	url, err := g.getURL(city)
	if err != nil {
		return nil, err
	}

	page, err := GetPage(ctx, url)
	if err != nil {
		return nil, err
	}

	var w ramblerWeatherData
	if err := json.Unmarshal([]byte(page), &w); err != nil {
		return nil, fmt.Errorf("ошибка разбора ответа Rambler: %w", err)
	}

	slices.SortFunc(w.RangeWeather, func(a, b rangeWeatherItem) int {
		return a.Date.Time().Compare(b.Date.Time())
	})

	res := make(Data30, 0, maxDays)
	for _, v := range w.RangeWeather {
		if len(res) >= maxDays {
			break
		}
		// is_prev_date помечает прошедшие дни — пропускаем их.
		if v.IsPrevDate {
			continue
		}
		res = append(res, Data{
			TMin: v.NightTemperature,
			TMax: v.DayTemperature,
		})
	}

	if len(res) == 0 {
		return nil, fmt.Errorf("%w (%s)", ErrNoData, city)
	}

	return res, nil
}

func (g *ramblerWeather) GetProvider() string {
	return "Rambler"
}
