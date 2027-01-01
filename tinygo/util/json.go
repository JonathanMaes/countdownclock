package util

import (
	"encoding/json"
	"errors"
	"io"
	"iter"
)

type JSONelement struct {
	Path  []any
	Value any
}

// Iterate over items in a JSON file. Returns structs with Path and Value properties.
// Use as:
//
//	for el, err := range IterJSON(decoder) {
//	    if err != nil {
//	        panic("error while parsing JSON")
//	    } else {
//	        println(el.Path, el.Value)
//	    }
//	}
//
// For an example JSON like
//
//	[{"id":1},{"id":2}]
//
// this will print
//
//	[0 id] 1
//	[1 id] 2
func IterJSON(decoder *json.Decoder) iter.Seq2[JSONelement, error] {
	return func(yield func(JSONelement, error) bool) {
		decoder.UseNumber()
		var path []any
		type container struct {
			kind      rune
			expectKey bool
		}
		var containers []container

		for {
			token, err := decoder.Token()
			if err == io.EOF {
				break
			} else if err != nil {
				if !yield(JSONelement{}, err) {
					return
				}
				return
			}

			switch token := token.(type) {
			case json.Delim: // [ ] { or }
				switch rune(token) {
				case '[': // Start array: new path level & container
					path = append(path, 0)
					containers = append(containers, container{kind: '['})
				case '{': // Start object: new path level & container, start expecting a key
					path = append(path, "")
					containers = append(containers, container{kind: '{', expectKey: true})
				case ']', '}': // End array/object: pop path&container
					if len(path) == 0 || len(containers) == 0 {
						if !yield(JSONelement{}, errors.New("invalid JSON: unmatched closing bracket")) {
							return
						}
					}
					path = path[:len(path)-1]
					containers = containers[:len(containers)-1]
					// If still in container afterwards:
					// []: increment index
					// {}: start expecting a key
					if len(containers) > 0 && containers[len(containers)-1].kind == '[' {
						index := path[len(path)-1].(int)
						path[len(path)-1] = index + 1
					} else if len(containers) > 0 && containers[len(containers)-1].kind == '{' {
						containers[len(containers)-1].expectKey = true
					}
				}
			case string, json.Number, bool, nil: // Object values or array elements, except string which can be an object key
				if len(containers) == 0 { // Can not exist on its own
					if !yield(JSONelement{path, token}, errors.New("invalid JSON key: must be in an object")) {
						return
					}
				} else if containers[len(containers)-1].kind == '[' { // Array element: yield this and increment index
					if !yield(JSONelement{path, token}, nil) {
						return
					}
					index := path[len(path)-1].(int)
					path[len(path)-1] = index + 1
				} else if containers[len(containers)-1].expectKey { // Object key: must be string: if so, set it as index
					_, ok := token.(string)
					if !ok && !yield(JSONelement{path, token}, errors.New("invalid JSON key: must be string")) {
						return
					}
					path[len(path)-1] = token
					containers[len(containers)-1].expectKey = false
				} else { // Object value: yield this and start expecting a key next
					if !yield(JSONelement{path, token}, nil) {
						return
					}
					containers[len(containers)-1].expectKey = true
				}
			default: // Token is not array, object, string, number, bool or null
				if !yield(JSONelement{path, token}, errors.New("unsupported JSON token type")) {
					return
				}
			}
		}
	}
}
