package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

func getJSON(ctx context.Context, address string, out any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	// The local desktop proxy may be stopped while the network is available.
	if errors.Is(err, syscall.ECONNREFUSED) {
		proxy, _ := http.ProxyFromEnvironment(req)
		if proxy != nil && (proxy.Hostname() == "127.0.0.1" || proxy.Hostname() == "localhost") {
			client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
			res, err = client.Do(req)
		}
	}
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out)
}

type conditions struct {
	Temperature *float64 `json:"temperature_2m"`
	Code        *int     `json:"weather_code"`
	Day         int      `json:"is_day"`
	Humidity    int      `json:"relative_humidity_2m"`
	Wind        float64  `json:"wind_speed_10m"`
	Time        string   `json:"time"`
}

func forecast(city, language string) (map[string]any, error) {
	city = strings.TrimSpace(city)
	if city == "" || len([]rune(city)) > 32 {
		return nil, errors.New("请输入城市名称")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var locations struct {
		Results []struct {
			Name                string
			Latitude, Longitude float64
		}
	}
	if err := getJSON(ctx, "https://geocoding-api.open-meteo.com/v1/search?count=1&language="+url.QueryEscape(language)+"&name="+url.QueryEscape(city), &locations); err != nil {
		return nil, err
	}
	if len(locations.Results) == 0 {
		return nil, errors.New("未找到城市，请尝试拼音")
	}
	place := locations.Results[0]
	address := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&timezone=auto&forecast_days=1&daily=sunrise,sunset&current=temperature_2m,weather_code,is_day,relative_humidity_2m,wind_speed_10m", place.Latitude, place.Longitude)
	var data struct {
		Timezone string
		Current  conditions
		Daily    struct{ Sunrise, Sunset []string }
	}
	if err := getJSON(ctx, address, &data); err != nil {
		return nil, err
	}
	if data.Current.Temperature == nil || data.Current.Code == nil {
		return nil, errors.New("天气数据不完整")
	}
	result := map[string]any{"city": place.Name, "current": data.Current, "timezone": data.Timezone}
	if len(data.Daily.Sunrise) > 0 && len(data.Daily.Sunset) > 0 {
		result["sunrise"] = data.Daily.Sunrise[0]
		result["sunset"] = data.Daily.Sunset[0]
	}
	return result, nil
}
