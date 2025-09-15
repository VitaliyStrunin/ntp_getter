package main

import (
	"fmt"
	"os"
	"time"

	"ntp_getter/internal/ntpclient"
)

const defaultServer = "time.windows.com"

func main() {

	server := defaultServer

	if len(os.Args) > 1 {
		server = os.Args[1]
	} else {
		fmt.Printf("Используется сервер по умолчанию: %v\n", server)
	}

	currentTime, err := ntpclient.GetCurrentTime(server)
	if err != nil {
		_, printErr := fmt.Fprintln(os.Stderr, err)
		if printErr != nil {
			fmt.Printf("Не удалось вывести ошибку:%v\n", printErr)
		}
		os.Exit(1)
	}
	fmt.Printf("Текущее время: %s\n", currentTime.Format(time.RFC1123))
}
