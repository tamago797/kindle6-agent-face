package server

// Weather footer: today + tomorrow forecast at the bottom of the face.
// Source is Open-Meteo (free, no API key). The Kindle fetches it over
// Wi-Fi every 30 minutes; failures just leave the last forecast (or
// blank) and never block face updates.

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type weatherData struct {
	Daily struct {
		WeatherCode []int     `json:"weather_code"`
		TempMax     []float64 `json:"temperature_2m_max"`
		TempMin     []float64 `json:"temperature_2m_min"`
		RainProb    []int     `json:"precipitation_probability_max"`
	} `json:"daily"`
}

func weatherLabel(code int) string {
	switch {
	case code == 0:
		return "SUNNY"
	case code == 1:
		return "FAIR"
	case code == 2:
		return "P.CLOUDY"
	case code == 3:
		return "CLOUDY"
	case code == 45 || code == 48:
		return "FOG"
	case code >= 51 && code <= 57:
		return "DRIZZLE"
	case code >= 61 && code <= 67:
		return "RAIN"
	case code >= 71 && code <= 77:
		return "SNOW"
	case code >= 80 && code <= 82:
		return "SHOWERS"
	case code >= 95:
		return "STORM"
	default:
		return "WEATHER"
	}
}

func formatWeather(d weatherData) []string {
	labels := []string{"TODAY", "TOMORROW"}
	var lines []string
	for i := 0; i < 2 && i < len(d.Daily.WeatherCode); i++ {
		rain := 0
		if i < len(d.Daily.RainProb) {
			rain = d.Daily.RainProb[i]
		}
		lines = append(lines, fmt.Sprintf("%s %s %.0f-%.0fC %d%%",
			labels[i], weatherLabel(d.Daily.WeatherCode[i]),
			d.Daily.TempMin[i], d.Daily.TempMax[i], rain))
	}
	return lines
}

func (s *Server) fetchWeather() ([]string, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f"+
		"&daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max"+
		"&timezone=Asia%%2FTaipei&forecast_days=2", s.cfg.WeatherLat, s.cfg.WeatherLon)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var d weatherData
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return nil, err
	}
	lines := formatWeather(d)
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty forecast")
	}
	return lines, nil
}

func (s *Server) weatherLoop() {
	for {
		if lines, err := s.fetchWeather(); err != nil {
			log.Printf("weather fetch failed: %v", err)
		} else {
			s.mu.Lock()
			s.weather = lines
			s.mu.Unlock()
			log.Printf("weather: %v", lines)
			s.paint(false)
		}
		select {
		case <-s.done:
			return
		case <-time.After(30 * time.Minute):
		}
	}
}
