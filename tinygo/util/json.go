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
		type container struct {
			kind      rune
			expectKey bool
		}
		var path [16]any
		pathLen := 0
		var containers [16]container
		containerLen := 0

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
					if pathLen >= len(path) || containerLen >= len(containers) {
						if !yield(JSONelement{}, errors.New("JSON nesting exceeds 16 levels")) {
							return
						}
						return
					}
					path[pathLen] = 0
					pathLen++
					containers[containerLen] = container{kind: '['}
					containerLen++
				case '{': // Start object: new path level & container, start expecting a key
					if pathLen >= len(path) || containerLen >= len(containers) {
						if !yield(JSONelement{}, errors.New("JSON nesting exceeds 16 levels")) {
							return
						}
						return
					}
					path[pathLen] = ""
					pathLen++
					containers[containerLen] = container{kind: '{', expectKey: true}
					containerLen++
				case ']', '}': // End array/object: pop path&container
					if pathLen == 0 || containerLen == 0 {
						if !yield(JSONelement{}, errors.New("invalid JSON: unmatched closing bracket")) {
							return
						}
						return
					}
					pathLen--
					containerLen--
					// If still in container afterwards:
					// []: increment index
					// {}: start expecting a key
					if containerLen > 0 && containers[containerLen-1].kind == '[' {
						index := path[pathLen-1].(int)
						path[pathLen-1] = index + 1
					} else if containerLen > 0 && containers[containerLen-1].kind == '{' {
						containers[containerLen-1].expectKey = true
					}
				}
			case string, json.Number, bool, nil: // Object values or array elements, except string which can be an object key
				if containerLen == 0 { // Can not exist on its own
					if !yield(JSONelement{path[:pathLen], token}, errors.New("invalid JSON key: must be in an object")) {
						return
					}
				} else if containers[containerLen-1].kind == '[' { // Array element: yield this and increment index
					if !yield(JSONelement{path[:pathLen], token}, nil) {
						return
					}
					index := path[pathLen-1].(int)
					path[pathLen-1] = index + 1
				} else if containers[containerLen-1].expectKey { // Object key: must be string: if so, set it as index
					_, ok := token.(string)
					if !ok && !yield(JSONelement{path[:pathLen], token}, errors.New("invalid JSON key: must be string")) {
						return
					}
					path[pathLen-1] = token
					containers[containerLen-1].expectKey = false
				} else { // Object value: yield this and start expecting a key next
					if !yield(JSONelement{path[:pathLen], token}, nil) {
						return
					}
					containers[containerLen-1].expectKey = true
				}
			default: // Token is not array, object, string, number, bool or null
				if !yield(JSONelement{path[:pathLen], token}, errors.New("unsupported JSON token type")) {
					return
				}
			}
		}
	}
}
