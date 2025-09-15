package ntpclient

import (
	"fmt"
	"time"

	"github.com/beevik/ntp"
)

func GetCurrentTime(server string) (time.Time, error) {
	currentTime, err := ntp.Time(server)
	if err != nil {
		return time.Time{}, fmt.Errorf("ошибка получения времени через %v: %v", server, err)

	}
	return currentTime, nil
}
