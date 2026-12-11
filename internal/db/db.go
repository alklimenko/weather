package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"weather/internal/log"
	"weather/internal/weather"

	_ "github.com/mattn/go-sqlite3"
)

const forecastDays = 30

var timeout = time.Second * 5

type DB interface {
	Save(ctx context.Context, city weather.CityName, provider string, data weather.Data30) error
	Close() error
}

const defaultDBPath = "./data.db"

// dbPath возвращает путь к файлу БД. По умолчанию — относительно текущего
// каталога, но его можно переопределить переменной окружения WEATHER_DB.
func dbPath() string {
	if p := os.Getenv("WEATHER_DB"); p != "" {
		return p
	}
	return defaultDBPath
}

type db struct {
	db  *sql.DB
	loc *time.Location
}

func New() DB {
	d := db{}
	var err error
	d.db, err = sql.Open("sqlite3", dbPath())
	if err != nil {
		log.Fatalf("🚫 Ошибка подключения к БД: %v", err)
	}
	d.loc, err = time.LoadLocation("Europe/Moscow")
	if err != nil {
		log.Fatalf("🚫 Ошибка получения временной зоны: %v", err)
	}
	if _, err := d.db.Exec(forecastSchema()); err != nil {
		log.Fatalf("🚫 Ошибка создания таблицы прогнозов: %v", err)
	}
	return &d
}

func (d *db) Save(ctx context.Context, city weather.CityName, provider string, data weather.Data30) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Ключ дня — полночь UTC от локальной (московской) календарной даты.
	// Такой формат совместим с уже сохранёнными в БД значениями.
	now := time.Now().In(d.loc)
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Каждый элемент data — прогноз на день day+offset.
	// Сохраняем его в строку этого дня в колонки min<offset>/max<offset>,
	// не трогая остальные колонки, заполненные другими запусками.
	// Провайдер может вернуть меньше 30 дней — сохраняем только реальные дни,
	// чтобы не затирать будущие прогнозы нулями.
	for offset, v := range data {
		if offset >= forecastDays {
			break
		}
		target := day.AddDate(0, 0, offset).Unix()
		query := fmt.Sprintf(
			`INSERT INTO forecast (day, provider, city, min%d, max%d) VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(day, provider, city) DO UPDATE SET min%d = excluded.min%d, max%d = excluded.max%d`,
			offset, offset, offset, offset, offset, offset,
		)
		if _, err := tx.ExecContext(ctx, query, target, provider, city, v.TMin, v.TMax); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// Close закрывает соединение с базой данных.
func (d *db) Close() error {
	if d.db == nil {
		return nil
	}
	return d.db.Close()
}

// forecastSchema создаёт таблицу, в которой хранится прогноз на каждый день
// в разрезе того, за сколько дней он был сделан:
// min0/max0 — прогноз, сделанный в тот же день,
// min1/max1 — сделанный за день до него и т.д.
func forecastSchema() string {
	var sb strings.Builder
	sb.WriteString(`CREATE TABLE IF NOT EXISTS forecast (
		day INTEGER NOT NULL,
		provider TEXT NOT NULL,
		city TEXT NOT NULL`)
	for i := range forecastDays {
		fmt.Fprintf(&sb, ",\n\t\tmin%d INTEGER,\n\t\tmax%d INTEGER", i, i)
	}
	sb.WriteString(",\n\t\tPRIMARY KEY (day, provider, city)\n\t)")
	return sb.String()
}
