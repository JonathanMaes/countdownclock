package util

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestIterJSONListIndexes(t *testing.T) {
	decoder := json.NewDecoder(strings.NewReader(`[{"id":1},{"id":2}]`))
	var ids []any
	for el, err := range IterJSON(decoder) {
		if err != nil {
			t.Fatal(err)
		}
		if len(el.Path) == 2 && el.Path[1] == "id" {
			ids = append(ids, el.Path[0])
		}
	}
	if len(ids) != 2 || ids[0] != 0 || ids[1] != 1 {
		t.Fatalf("unexpected list indexes: %v", ids)
	}
}

func TestIterJSONPrimitiveListIndexes(t *testing.T) {
	decoder := json.NewDecoder(strings.NewReader(`{"data":{"items":[{"metadata":{"tags":["tag1","category1"]}}]}}`))
	found := map[string]bool{}
	for el, err := range IterJSON(decoder) {
		if err != nil {
			t.Fatal(err)
		}
		if len(el.Path) == 6 &&
			el.Path[0] == "data" && el.Path[1] == "items" &&
			el.Path[2] == 0 && el.Path[3] == "metadata" &&
			el.Path[4] == "tags" {
			found[el.Value.(string)+fmt.Sprintf("%d", el.Path[5])] = true
		}
	}
	if !found["tag10"] || !found["category11"] {
		t.Fatalf("primitive list values were not enumerated: %v", found)
	}
}
