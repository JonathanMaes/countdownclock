package util

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

func UnixNow() int64 {
	return time.Now().UTC().Unix()
}

func UnixToISO8601(unix int64) string {
	t := time.Unix(unix, 0).UTC()
	return fmt.Sprintf("%d-%02d-%02dT%02d:%02d:%02dZ",
		t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
}

func ISO8601ToUnix(iso string) (int64, error) {
	if len(iso) != 20 || iso[19] != 'Z' {
		return 0, errors.New("must receive ISO8601 time in UTC")
	}
	year, err1 := strconv.Atoi(iso[0:4])
	month, err2 := strconv.Atoi(iso[5:7])
	day, err3 := strconv.Atoi(iso[8:10])
	hour, err4 := strconv.Atoi(iso[11:13])
	minute, err5 := strconv.Atoi(iso[14:16])
	second, err6 := strconv.Atoi(iso[17:19])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil || err6 != nil {
		return 0, errors.New("invalid format for ISO8601 timestamp")
	}
	t := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	return t.Unix(), nil
}
