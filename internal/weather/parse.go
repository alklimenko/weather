package weather

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

// intAttr читает целочисленное значение из атрибута узла.
func intAttr(n *html.Node, attr string) (int, error) {
	if n == nil {
		return 0, fmt.Errorf("%w: узел не найден", ErrNoData)
	}
	raw := htmlquery.SelectAttr(n, attr)
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%w: не удалось разобрать значение %q", ErrNoData, raw)
	}
	return v, nil
}

// intText читает целочисленное значение из текста узла.
func intText(n *html.Node) (int, error) {
	if n == nil {
		return 0, fmt.Errorf("%w: узел не найден", ErrNoData)
	}
	raw := strings.TrimSpace(htmlquery.InnerText(n))
	v, err := strconv.Atoi(NormNumber(raw))
	if err != nil {
		return 0, fmt.Errorf("%w: не удалось разобрать значение %q", ErrNoData, raw)
	}
	return v, nil
}
