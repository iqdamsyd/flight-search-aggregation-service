package utils

import (
	"fmt"
)

func ConvertMinutesToDuration(durationInMinutes int) string {
	h := durationInMinutes / 60
	m := durationInMinutes % 60

	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}

	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}

	return fmt.Sprintf("%dh %dm", h, m)
}

func ConvertHoursToDuration(durationInHours float64) string {
	return ConvertMinutesToDuration(int(durationInHours * 60))
}

func ConvertDurationToMinutes(duration string) int {
	var h, m int

	fmt.Sscanf(duration, "%dh %dm", &h, &m)

	return h*60 + m
}
