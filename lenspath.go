// Package lenspath provides a lens-based approach to accessing and modifying nested data structures.
// It supports maps, slices, arrays, and structs with a path-based API.
package lenspath

import (
	"fmt"
	"reflect"
	"strconv"
)

// Lens represents a single path segment in a lenspath.
// It can be a map key (string), array index (numeric string like "0", "1"), or wildcard ("*").
type Lens = string

// LeafCallback is a function called when a leaf node is reached during traversal.
// For getters, it receives the leaf value and the return value is ignored.
// For setters, it receives the current value and returns the new value to set.
type LeafCallback = func(any) any

// Lenspath represents a path through nested data structures.
// It supports traversing and modifying maps, slices, arrays, and structs.
//
// Path segments can be:
//   - Map keys: any string
//   - Array indices: numeric strings like "0", "1", "2"
//   - Wildcards: "*" to operate on all array elements
//   - Struct fields: field names (case-sensitive)
type Lenspath struct {
	lens         []Lens
	lastArrayPos int  // last position of array (*) lens in lenspath
	assumeNil    bool // if lenspath cannot be resolved, assume nil. If false, return error on unresolved lenspath while traversing structures
}

// TraversalDetails contains the context for a traversal operation.
type TraversalDetails struct {
	callback LeafCallback
	settable bool
}

// Create constructs a new Lenspath from the given path segments.
// Returns an error if the lens slice is empty.
//
// Examples:
//
//	lp, _ := Create([]string{"users", "0", "name"})        // Access users[0].name
//	lp, _ := Create([]string{"items", "*", "price"})       // Access all item prices
//	lp, _ := Create([]string{"config", "database", "host"}) // Access nested map
func Create(lens []Lens) (*Lenspath, error) {
	if len(lens) == 0 {
		return nil, &EmptyLensPathErr{}
	}
	lastArrPos := -1
	for i, lensv := range lens {
		if lensv == "*" {
			lastArrPos = i
		}
	}
	assumeNil := true // default to assume nil
	return &Lenspath{lens, lastArrPos, assumeNil}, nil
}

// Get retrieves the value at the path specified by this Lenspath.
// Returns an error if the path contains wildcards (use Getter instead) or if the path cannot be resolved.
//
// Examples:
//
//	data := map[string]any{"user": map[string]any{"name": "Alice"}}
//	lp, _ := Create([]string{"user", "name"})
//	val, _ := lp.Get(data)  // Returns "Alice"
func (lp *Lenspath) Get(data any) (any, error) {
	if lp.isArrBased() {
		return nil, NewInvalidLensPathErr(-1, PathContainsArrErr)
	}
	var rdata any
	_, err := lp.recurse(data, 0, &TraversalDetails{callback: func(data any) any {
		rdata = data
		return nil
	}, settable: false})
	return rdata, err
}

// Getter traverses the path and calls the callback function for each leaf value found.
// This method must be used when the path contains wildcards ("*").
// The callback receives each matching value and the return value is ignored.
//
// Examples:
//
//	data := map[string]any{"items": []map[string]any{{"name": "A"}, {"name": "B"}}}
//	lp, _ := Create([]string{"items", "*", "name"})
//	var names []any
//	lp.Getter(data, func(val any) any {
//	    names = append(names, val)
//	    return val
//	})
//	// names now contains ["A", "B"]
func (lp *Lenspath) Getter(data any, callback LeafCallback) error {
	_, err := lp.recurse(data, 0, &TraversalDetails{callback: callback, settable: false})
	return err
}

// Set sets the value at the path specified by this Lenspath.
// Returns an error if the path contains wildcards (use Setter instead).
// If intermediate structures don't exist, they will be created automatically:
//   - If the next segment is numeric, creates a slice
//   - If the next segment is a key, creates a map
//
// Examples:
//
//	data := map[string]any{}
//	lp, _ := Create([]string{"user", "name"})
//	lp.Set(data, "Alice")  // data is now {"user": {"name": "Alice"}}
//
//	data2 := map[string]any{}
//	lp2, _ := Create([]string{"items", "0"})
//	lp2.Set(data2, "first")  // data2 is now {"items": ["first"]}
func (lp *Lenspath) Set(data any, value any) error {
	if lp.isArrBased() {
		return NewInvalidLensPathErr(-1, PathContainsArrErr)
	}
	_, err := lp.recurse(data, 0, &TraversalDetails{callback: func(data any) any {
		return value
	}, settable: true})
	return err
}

// Setter traverses the path and calls the callback function to determine the new value for each leaf.
// This method must be used when the path contains wildcards ("*").
// The callback receives the current value and returns the new value to set.
//
// Examples:
//
//	data := map[string]any{"items": []map[string]any{{"price": 10}, {"price": 20}}}
//	lp, _ := Create([]string{"items", "*", "price"})
//	lp.Setter(data, func(val any) any {
//	    return val.(int) * 2  // Double all prices
//	})
//	// All prices are now doubled
func (lp *Lenspath) Setter(data any, callback LeafCallback) error {
	_, err := lp.recurse(data, 0, &TraversalDetails{callback: callback, settable: true})
	return err
}

func (lp *Lenspath) recurse(data any, view int, details *TraversalDetails) (any, error) {
	if view == lp.len() {
		return details.callback(data), nil
	} else if data == nil {
		return nil, nil
	}

	kind := reflect.TypeOf(data).Kind()

	switch kind {
	case reflect.Map:
		return lp.traverseMap(data, view, details)

	case reflect.Slice, reflect.Array:
		if lp.path(view) == "*" {
			return lp.traverseSlice(data, view, details)
		}
		// Try to parse as numeric index
		if idx, err := strconv.Atoi(lp.path(view)); err == nil {
			return lp.traverseSliceIndex(data, view, idx, details)
		}
		return nil, NewInvalidLensPathErr(view, ArrayExpectedErr)

	case reflect.Struct:
		nestv := reflect.ValueOf(data).FieldByName(lp.path(view))
		if !nestv.IsValid() || nestv.IsZero() {
			if lp.atLeaf(view) {
				return details.callback(nil), nil
			}
			return nil, nil
		}
		return lp.recurse(nestv.Interface(), view+1, details)

	case reflect.Ptr:
		ptr := reflect.ValueOf(data)
		if ptr.IsNil() {
			return nil, nil
		}
		return lp.recurse(ptr.Elem().Interface(), view, details)

	default:
		return nil, fmt.Errorf("unhandled case: %T", data)
	}
}

func (lp *Lenspath) traverseSlice(value any, view int, details *TraversalDetails) (any, error) {
	// return []any if the array is not homogeneous (some lens gets return nil for example
	// or the map entries have different types for same keys)
	// else if array is homogeneous, return []<type> (e.g. []string)

	arr := reflect.ValueOf(value)
	if arr.Len() == 0 {
		return lp.recurse(nil, view+1, details)
	}

	for j := 0; j < arr.Len(); j++ {
		newVal, err := lp.recurse(arr.Index(j).Interface(), view+1, details)
		if err != nil {
			return nil, err
		}

		if details.settable && lp.atLeaf(view) && arr.Index(j).CanSet() {
			if newVal == nil {
				arr.Index(j).Set(reflect.Zero(arr.Index(j).Type()))
			} else {
				arr.Index(j).Set(reflect.ValueOf(newVal))
			}
		}
	}

	return nil, nil
}

func (lp *Lenspath) traverseSliceIndex(value any, view int, index int, details *TraversalDetails) (any, error) {
	arr := reflect.ValueOf(value)
	
	// Check bounds
	if index < 0 || index >= arr.Len() {
		return nil, fmt.Errorf("lenspath: index %d out of bounds for array of length %d", index, arr.Len())
	}

	elem := arr.Index(index)
	
	if lp.atLeaf(view) {
		// We're at the leaf - get or set the value
		if details.settable {
			newVal := details.callback(elem.Interface())
			if elem.CanSet() {
				if newVal == nil {
					elem.Set(reflect.Zero(elem.Type()))
				} else {
					elem.Set(reflect.ValueOf(newVal))
				}
			}
			return newVal, nil
		}
		return details.callback(elem.Interface()), nil
	}
	
	// If the element is nil and we're setting, we need to create the intermediate structure
	if elem.Interface() == nil && details.settable {
		// Check what the next path segment is
		if view+1 < lp.len() {
			nextPath := lp.path(view + 1)
			var newVal any
			
			// Check if next segment is an index (create array) or key (create map)
			if _, parseErr := strconv.Atoi(nextPath); parseErr == nil {
				// Next is an index, create an array
				// We'll determine size when we recurse
				newVal = make([]any, 0) // Start with empty, will grow in recursion
			} else {
				// Next is a key, create a map
				newVal = make(map[string]any)
			}
			
			elem.Set(reflect.ValueOf(newVal))
			return lp.recurse(newVal, view+1, details)
		}
	}
	
	// Continue recursing
	return lp.recurse(elem.Interface(), view+1, details)
}

func (lp *Lenspath) traverseMap(value any, view int, details *TraversalDetails) (any, error) {
	key := reflect.ValueOf((lp.lens[view]))
	keyv := reflect.ValueOf(value).MapIndex(key)
	var val any
	var err error

	if !keyv.IsValid() || keyv.IsZero() {
		if !lp.atLeaf(view) {
			// Check if the next path segment is a numeric index
			// If so, we need to create an array/slice
			if view+1 < lp.len() {
				if idx, parseErr := strconv.Atoi(lp.path(view + 1)); parseErr == nil && details.settable {
					// Next segment is a numeric index, create a slice
					// We'll create a slice large enough to hold the index
					newSlice := make([]any, idx+1)
					_, err = lp.recurse(newSlice, view+1, details)
					if err != nil {
						return nil, err
					}
					// Set the newly created slice in the map
					reflect.ValueOf(value).SetMapIndex(key, reflect.ValueOf(newSlice))
					return nil, nil
				} else if details.settable {
					// Next segment is a map key, create a nested map
					newMap := make(map[string]any)
					_, err = lp.recurse(newMap, view+1, details)
					if err != nil {
						return nil, err
					}
					// Set the newly created map in the parent map
					reflect.ValueOf(value).SetMapIndex(key, reflect.ValueOf(newMap))
					return nil, nil
				}
			}
			return nil, nil
		}

		val = details.callback(nil)
	} else {
		// If the existing value is a slice and we're setting with an index,
		// we may need to grow the slice
		if view+1 < lp.len() {
			if idx, parseErr := strconv.Atoi(lp.path(view + 1)); parseErr == nil && details.settable {
				existingVal := keyv.Interface()
				if slice, ok := existingVal.([]any); ok {
					if idx >= len(slice) {
						// Grow the slice
						newSlice := make([]any, idx+1)
						copy(newSlice, slice)
						_, err = lp.recurse(newSlice, view+1, details)
						if err != nil {
							return nil, err
						}
						reflect.ValueOf(value).SetMapIndex(key, reflect.ValueOf(newSlice))
						return nil, nil
					}
				}
			}
		}
		
		val, err = lp.recurse(keyv.Interface(), view+1, details)
	}

	if err != nil {
		return nil, err
	}

	if details.settable && lp.atLeaf(view) {
		reflect.ValueOf(value).SetMapIndex(key, reflect.ValueOf(val))
	}

	return nil, nil
}

func (lp *Lenspath) len() int {
	return len(lp.lens)
}

func (lp *Lenspath) path(view int) string {
	return string(lp.lens[view])
}

func (lp *Lenspath) atLeaf(view int) bool {
	return view >= lp.len()-1
}

func (lp *Lenspath) isArrBased() bool {
	for _, lensv := range lp.lens {
		if lensv == "*" {
			return true
		}
	}
	return false
}
