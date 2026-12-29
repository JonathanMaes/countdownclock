package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDecodeJSONResponseStreamsItems(t *testing.T) {
	response := &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(`[{"id":1},{"id":2}]`)),
	}

	var ids []int
	err := decodeJSONResponse(response, func(decoder *json.Decoder) error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		if delim, ok := token.(json.Delim); !ok || delim != '[' {
			t.Fatalf("opening token = %v, want '['", token)
		}
		for decoder.More() {
			var item struct {
				ID int `json:"id"`
			}
			if err := decoder.Decode(&item); err != nil {
				return err
			}
			ids = append(ids, item.ID)
		}
		_, err = decoder.Token()
		return err
	})
	if err != nil {
		t.Fatalf("decodeJSONResponse() error = %v", err)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Fatalf("decoded IDs = %v, want [1 2]", ids)
	}
}

func TestDecodeJSONResponseRejectsHTTPError(t *testing.T) {
	response := &http.Response{
		StatusCode: http.StatusInternalServerError,
		Status:     "500 Internal Server Error",
		Body:       io.NopCloser(strings.NewReader(`{}`)),
	}
	called := false
	err := decodeJSONResponse(response, func(*json.Decoder) error {
		called = true
		return nil
	})
	if err == nil {
		t.Fatal("decodeJSONResponse() succeeded for HTTP 500")
	}
	if called {
		t.Fatal("JSON handler called for HTTP 500")
	}
}

func TestDecodeJSONResponseReturnsHandlerError(t *testing.T) {
	response := &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(`{}`)),
	}
	wantErr := errors.New("stop parsing")
	err := decodeJSONResponse(response, func(*json.Decoder) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("decodeJSONResponse() error = %v, want %v", err, wantErr)
	}
}
