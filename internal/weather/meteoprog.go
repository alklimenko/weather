package weather

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/antchfx/htmlquery"
)

type meteoprogWeather struct {
	dayLocXPath string
}

func NewMeteoprog() Weather {
	return &meteoprogWeather{
		// Ячейки календаря месяца: у каждой есть атрибут title с min..max.
		dayLocXPath: "//div[contains(@class,'flex flex-col items-center py-2 rounded-lg') and @title]",
	}
}

var citiesIdsMeteoprog = map[CityName]string{
	Chelyabinsk:     "Cheljabinsk",
	Moscow:          "Moscow",
	Irkutsk:         "Irkutsk",
	Vladivostok:     "Vladivostok",
	SaintPetersburg: "Stpetersburg",
}

var meteoprogMonths = map[string]time.Month{
	"янв": time.January,
	"фев": time.February,
	"мар": time.March,
	"апр": time.April,
	"май": time.May,
	"июн": time.June,
	"июл": time.July,
	"авг": time.August,
	"сен": time.September,
	"окт": time.October,
	"ноя": time.November,
	"дек": time.December,
}

var (
	meteoprogDateRe = regexp.MustCompile(`(\d{1,2})\s+(янв|фев|мар|апр|май|июн|июл|авг|сен|окт|ноя|дек)`)
	meteoprogTempRe = regexp.MustCompile(`-?\d+`)
)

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

func (g *meteoprogWeather) GetWeather(ctx context.Context, city CityName) (Data30, error) {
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

	today := todayUTC()
	cells := htmlquery.Find(doc, g.dayLocXPath)
	res := make(Data30, 0, maxDays)
	for _, cell := range cells {
		if len(res) >= maxDays {
			break
		}

		date, ok := parseMeteoprogDate(htmlquery.InnerText(cell), today)
		if !ok || date.Before(today) {
			continue
		}

		tmin, tmax, ok := parseMeteoprogTemps(htmlquery.SelectAttr(cell, "title"))
		if !ok {
			return nil, fmt.Errorf("%w: не удалось разобрать температуру (%s)", ErrNoData, city)
		}

		res = append(res, Data{
			TMax: tmax,
			TMin: tmin,
		})
	}

	if len(res) == 0 {
		return nil, fmt.Errorf("%w (%s)", ErrNoData, city)
	}

	return res, nil
}

func (g *meteoprogWeather) GetProvider() string {
	return "MeteoProg"
}

// parseMeteoprogDate восстанавливает дату из текста ячейки вида «7 дек.».
// Год подбирается так, чтобы дата попадала в диапазон вокруг today, поэтому
// переход декабря в январь обрабатывается корректно.
func parseMeteoprogDate(text string, today time.Time) (time.Time, bool) {
	m := meteoprogDateRe.FindStringSubmatch(strings.ToLower(text))
	if m == nil {
		return time.Time{}, false
	}

	day, err := strconv.Atoi(m[1])
	if err != nil {
		return time.Time{}, false
	}
	month, ok := meteoprogMonths[m[2]]
	if !ok {
		return time.Time{}, false
	}

	date := time.Date(today.Year(), month, day, 0, 0, 0, 0, time.UTC)
	lower := today.AddDate(0, 0, -31)
	for date.Before(lower) {
		date = date.AddDate(1, 0, 0)
	}
	upper := today.AddDate(0, 0, 370)
	for date.After(upper) {
		date = date.AddDate(-1, 0, 0)
	}
	return date, true
}

// parseMeteoprogTemps разбирает строку title вида «-3°C..-1°C, пасмурно».
func parseMeteoprogTemps(title string) (tmin, tmax int, ok bool) {
	part := title
	if i := strings.IndexByte(part, ','); i >= 0 {
		part = part[:i]
	}

	nums := meteoprogTempRe.FindAllString(part, 2)
	if len(nums) < 2 {
		return 0, 0, false
	}

	a, err := strconv.Atoi(nums[0])
	if err != nil {
		return 0, 0, false
	}
	b, err := strconv.Atoi(nums[1])
	if err != nil {
		return 0, 0, false
	}
	if a > b {
		a, b = b, a
	}
	return a, b, true
}
