package lenspath

import (
	"fmt"
	"reflect"
	"strconv"
)

type Lens = string

type LeafCallback = func(any) any // called when a leaf (of the lenspath) is reached; return value is set to the leaf (in case of setter)

type Lenspath struct {
	lens         []Lens
	lastArrayPos int  // last position of array (*) lens in lenspath
	assumeNil    bool // if lenspath cannot be resolved, assume nil. If false, return error on unresolved lenspath while traversing structures
}

type TraversalDetails struct {
	callback LeafCallback
	settable bool
}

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

func (lp *Lenspath) Getter(data any, callback LeafCallback) error {
	_, err := lp.recurse(data, 0, &TraversalDetails{callback: callback, settable: false})
	return err
}

func (lp *Lenspath) Set(data any, value any) error {
	if lp.isArrBased() {
		return NewInvalidLensPathErr(-1, PathContainsArrErr)
	}
	_, err := lp.recurse(data, 0, &TraversalDetails{callback: func(data any) any {
		return value
	}, settable: true})
	return err
}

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
			return nil, nil
		}

		val = details.callback(nil)
	} else {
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
