package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"weather/internal/db"
	"weather/internal/log"
	"weather/internal/weather"

	"github.com/alklimenko/cron"
	"github.com/alklimenko/cron/job"
)

func main() {
	ctx0, cancel1 := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel1()

	ctx, cancel2 := signal.NotifyContext(ctx0, os.Kill)
	defer cancel2()

	d := db.New()
	c := cron.New(ctx, &job.Config{}, log.DefaultLogger)

	cronTasks(ctx, c, d,
		weather.NewGismeteo(),
		weather.NewYandex(),
		weather.NewRambler(),
		weather.NewNuipogoda(),
	)

	c.Start()
	log.Info("🌤️Сбор статистики погоды запущен!")

forLoop:
	for {
		select {
		case <-ctx.Done():
			log.Info("💦Завершаем работу")
			break forLoop
		}
	}

	c.Stop()
	log.Info("⛈️Работа завершена")
}

func run(ctx context.Context, wp weather.Weather, db db.DB) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("☔️Паника в run (%s)", wp.GetProvider())
		}
	}()
	for _, city := range weather.Cities {
		data, err := wp.GetWeather(ctx, city)
		if err != nil {
			log.Errorf("⚡️Ошибка получения погоды для города %s провайдер погоды %s: %v", city, wp.GetProvider(), err)
			continue
		}
		err = db.Save(ctx, city, wp.GetProvider(), *data)
		if err != nil {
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
		if err := c.Add(fmt.Sprintf("%d 12 * * *", i), wp.GetProvider(), func() {
			run(ctx, wp, d)
		}); err != nil {
			log.Fatalf("⚡️Ошибка создания задания для провайдера %s: %v", wp.GetProvider(), err)
		}
	}
}
