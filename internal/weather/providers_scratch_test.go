//go:build ignore

package weather

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestScratchProvidersLive(t *testing.T) {
	providers := []Weather{
		NewGismeteo(),
		NewYandex(),
		NewRambler(),
		NewNuipogoda(),
		NewMeteoprog(),
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, p := range providers {
		for _, c := range Cities {
			wg.Add(1)
			go func(p Weather, c CityName) {
				defer wg.Done()
				defer func() {
					if r := recover(); r != nil {
						mu.Lock()
						fmt.Printf("%-10s %-16s PANIC: %v\n", p.GetProvider(), c, r)
						mu.Unlock()
					}
				}()
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				d, err := p.GetWeather(ctx, c)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					fmt.Printf("%-10s %-16s ERR: %v\n", p.GetProvider(), c, err)
					return
				}
				nonZero, identical := 0, true
				for i, v := range d {
					if v.TMin != 0 || v.TMax != 0 {
						nonZero++
					}
					if v != d[0] {
						identical = false
					}
					if i > 4 {
						break
					}
				}
				fmt.Printf("%-10s %-16s first5=%v nonzero(start)=%d identical=%v\n", p.GetProvider(), c, [5]Data{(*d)[0], (*d)[1], (*d)[2], (*d)[3], (*d)[4]}, nonZero, identical)
			}(p, c)
		}
	}
	wg.Wait()
}
