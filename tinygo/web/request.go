package web

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// JSONTokenHandler parses a JSON response directly from its streaming decoder.
// Use Decoder.Token to process the response incrementally, or Decode to process
// one bounded item at a time.
type JSONTokenHandler func(*json.Decoder) error

func decodeJSONResponse(response *http.Response, handle JSONTokenHandler) error {
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("HTTP request failed: %s", response.Status)
	}
	if err := handle(json.NewDecoder(response.Body)); err != nil {
		return fmt.Errorf("parse JSON response: %w", err)
	}
	return nil
}
