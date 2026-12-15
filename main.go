package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"weather/internal/db"
	"weather/internal/log"
	"weather/internal/weather"

	"github.com/alklimenko/cron"
	"github.com/alklimenko/cron/job"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, os.Kill)
	defer stop()

	d := db.New()
	defer func() {
		if err := d.Close(); err != nil {
			log.Errorf("🚫 Ошибка закрытия БД: %v", err)
		}
	}()

	c := cron.New(ctx, &job.Config{}, log.DefaultLogger)

	cronTasks(ctx, c, d,
		weather.NewGismeteo(),
		weather.NewYandex(),
		weather.NewRambler(),
		weather.NewNuipogoda(),
		weather.NewMeteoprog(),
	)

	c.Start()
	log.Info("🌤️Сбор статистики погоды запущен!")

	<-ctx.Done()
	log.Info("💦Завершаем работу")

	c.Stop()
	c.Wait()
	log.Info("⛈️Работа завершена")
}

func run(ctx context.Context, wp weather.Weather, db db.DB) {
	defer func() {
		if r := recover(); r != nil {
			// Паника в одном провайдере не должна ронять весь сервер.
			log.Errorf("☔️Паника в run (%s): %v\n%s", wp.GetProvider(), r, debug.Stack())
		}
	}()
	for _, city := range weather.Cities {
		data, err := wp.GetWeather(ctx, city)
		if err != nil {
			log.Errorf("⚡️Ошибка получения погоды для города %s провайдер погоды %s: %v", city, wp.GetProvider(), err)
			continue
		}
		if err := db.Save(ctx, city, wp.GetProvider(), data); err != nil {
			log.Errorf("⚡Ошибка сохранения погоды для города %s провайдер погоды %s: %v", city, wp.GetProvider(), err)
			continue
		}
		log.Infof("☀️Погода для города %s провайдер %s сохранена", city, wp.GetProvider())
	}
}

func cronTasks(ctx context.Context, c cron.Cron, d db.DB, wps ...weather.Weather) {
	if len(wps) < 1 || len(wps) > 60 {
		log.Fatalf("⚡️Неверное количество провайдеров: %d", len(wps))
	}
	for i, wp := range wps {
		if err := c.Add(fmt.Sprintf("%d 5,12 * * *", i), wp.GetProvider(), func() {
			run(ctx, wp, d)
		}); err != nil {
			log.Fatalf("⚡️Ошибка создания задания для провайдера %s: %v", wp.GetProvider(), err)
		}
	}

	// Первичный сбор запускаем в фоне, чтобы не блокировать старт сервера.
	go func() {
		for _, wp := range wps {
			select {
			case <-ctx.Done():
				return
			default:
			}
			run(ctx, wp, d)
		}
		log.Info("⛅️Первичный сбор завершен!")
	}()
}
