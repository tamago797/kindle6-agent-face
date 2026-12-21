package server

import "testing"

func TestFormatWeather(t *testing.T) {
	var d weatherData
	d.Daily.WeatherCode = []int{3, 61}
	d.Daily.TempMax = []float64{20.0, 21.7}
	d.Daily.TempMin = []float64{13.2, 15.3}
	d.Daily.RainProb = []int{25, 80}
	lines := formatWeather(d)
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %v", lines)
	}
	if lines[0] != "TODAY CLOUDY 13-20C 25%" {
		t.Fatalf("today: %q", lines[0])
	}
	if lines[1] != "TOMORROW RAIN 15-22C 80%" {
		t.Fatalf("tomorrow: %q", lines[1])
	}
}
