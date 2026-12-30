package util

import "testing"

func TestISO8601ToUnix(t *testing.T) {
	iso := "2026-12-30T20:42:01Z"
	unix, err := ISO8601ToUnix(iso)
	expect := int64(1798663321)
	if unix != expect || err != nil {
		t.Fatalf("ISO8601-to-Unix conversion incorrect: have %d, want %d", unix, expect)
	}
}

func TestUnixToISO8601(t *testing.T) {
	unix := int64(1798663321)
	iso := UnixToISO8601(unix)
	expect := "2026-12-30T20:42:01Z"
	if iso != expect {
		t.Fatalf("Unix-to-ISO8601 conversion incorrect: have %s, want %s", iso, expect)
	}
}
