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

type Data30 [30]Data

type Weather interface {
	GetWeather(ctx context.Context, City CityName) (*Data30, error)
	GetProvider() string
}

var (
	ErrCityNotFound = errors.New("города нет в справочнике")
	ErrGetPage      = errors.New("ошибка получения страницы")
	timeout         = time.Second * 10
)

func getCityId(city CityName, sitiesIds map[CityName]string) (string, error) {
	id, ok := sitiesIds[city]
	if !ok {
		return "", ErrCityNotFound
	}
	return id, nil
}

func GetPage(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")
	req.Close = true

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", fmt.Errorf("ошибка запроса страницы: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: %s (код %d)", ErrGetPage, url, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения страницы: %v", err)
	}

	return string(body), nil
}

func NormNumber(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "°", ""), "−", "-")
}
