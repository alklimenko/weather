package weather

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type CityName string

const (
	Chelyabinsk     CityName = "Челябинск"
	Moscow          CityName = "Москва"
	Irkutsk         CityName = "Иркутск"
	SaintPetersburg CityName = "Санкт-Петербург"
	Vladivostok     CityName = "Владивосток"
)

var Cities = []CityName{Chelyabinsk, Moscow, Irkutsk, SaintPetersburg, Vladivostok}

type Data struct {
	TMin int
	TMax int
}

// Data30 — прогноз, начиная с сегодняшнего дня. Длина может быть меньше 30,
// если провайдер отдаёт меньше дней (например, в конце месяца).
type Data30 []Data

// maxDays — максимальное количество дней, которое хранится в БД
// (колонки min0..max29).
const maxDays = 30

type Weather interface {
	GetWeather(ctx context.Context, City CityName) (Data30, error)
	GetProvider() string
}

var (
	ErrCityNotFound = errors.New("города нет в справочнике")
	ErrGetPage      = errors.New("ошибка получения страницы")
	ErrNoData       = errors.New("провайдер не вернул данные о погоде")
)

const (
	timeout      = time.Second * 10
	maxBodyBytes = 8 << 20 // 8 МиБ
)

// retryDelays — паузы перед повторными попытками получить страницу.
var retryDelays = []time.Duration{
	10 * time.Second,
	20 * time.Second,
	30 * time.Second,
}

var httpClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        20,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     30 * time.Second,
	},
}

// moscowLocation — часовой пояс, в котором трактуются календарные даты.
// При неудаче загрузки зоны используется UTC.
var moscowLocation = func() *time.Location {
	if loc, err := time.LoadLocation("Europe/Moscow"); err == nil {
		return loc
	}
	return time.UTC
}()

// todayUTC возвращает полночь по московской календарной дате в формате UTC.
// Такой же формат ключа дня используется в пакете db.
func todayUTC() time.Time {
	now := time.Now().In(moscowLocation)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func getCityId(city CityName, citiesIds map[CityName]string) (string, error) {
	id, ok := citiesIds[city]
	if !ok {
		return "", ErrCityNotFound
	}
	return id, nil
}

func GetPage(ctx context.Context, url string) (string, error) {
	page, err := getPageOnce(ctx, url)
	for i := 0; err != nil && i < len(retryDelays); i++ {
		timer := time.NewTimer(retryDelays[i])
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", err
		case <-timer.C:
		}
		page, err = getPageOnce(ctx, url)
	}
	if err != nil {
		return "", err
	}
	return page, nil
}

func getPageOnce(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ошибка запроса страницы %q: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: %s (код %d)", ErrGetPage, url, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return "", fmt.Errorf("ошибка чтения страницы %q: %w", url, err)
	}
	if int64(len(body)) > maxBodyBytes {
		return "", fmt.Errorf("страница %q превышает лимит %d байт", url, maxBodyBytes)
	}

	return string(body), nil
}

func NormNumber(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "°", ""), "−", "-")
}
