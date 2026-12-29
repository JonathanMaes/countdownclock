//go:build !pico_w

package web

import (
	"errors"
	"time"
)

func Connect() (string, error) {
	return "", errors.New("Wi-Fi connection is only supported on the Pico W")
}

func CheckInternet() bool {
	return false
}

func SyncTime() error {
	return errors.New("time synchronization is only supported on the Pico W")
}

func StreamJSON(string, int, string, time.Duration, JSONTokenHandler) error {
	return errors.New("HTTP requests are only supported on the Pico W")
}

func StreamHTTPSJSON(string, int, string, time.Duration, JSONTokenHandler) error {
	return errors.New("HTTPS requests are only supported on the Pico W")
}
