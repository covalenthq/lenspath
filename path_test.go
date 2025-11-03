package lenspath_test

import (
	"reflect"
	"testing"

	"github.com/loganpowell/lenspath"
)

func TestWildcardGetterCollectsAllMatches(t *testing.T) {
	data := map[string]any{
		"items": []map[string]any{
			{"name": "first", "value": 1},
			{"name": "second", "value": 2},
			{"name": "third", "value": 3},
		},
	}

	lp := newLens(t, []string{"items", "*", "name"})

	got := collectValues(t, lp, data)
	want := []any{"first", "second", "third"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Getter returned %v, want %v", got, want)
	}
}

func TestWildcardGetterDeeplyNested(t *testing.T) {
	data := map[string]any{
		"delivery_items": []map[string]any{
			{
				"description": "Item 1",
				"quantity":    10,
				"details":     map[string]any{"hs_code": "123456", "origin": "Country A"},
			},
			{
				"description": "Item 2",
				"quantity":    20,
				"details":     map[string]any{"hs_code": "789012", "origin": "Country B"},
			},
		},
	}

	lp := newLens(t, []string{"delivery_items", "*", "details", "hs_code"})
	got := collectValues(t, lp, data)
	want := []any{"123456", "789012"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Getter returned %v, want %v", got, want)
	}
}

func TestWildcardSetterUpdatesEachMatch(t *testing.T) {
	data := map[string]any{
		"data": []map[string]any{
			{"value": "original1", "status": "pending"},
			{"value": "original2", "status": "pending"},
		},
	}

	lp := newLens(t, []string{"data", "*", "status"})

	if err := lp.Setter(data, func(any) any { return "completed" }); err != nil {
		t.Fatalf("Setter returned error: %v", err)
	}

	got := collectValues(t, lp, data)
	want := []any{"completed", "completed"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Setter produced %v, want %v", got, want)
	}
}

func TestWildcardGetterIncludesMissingKeys(t *testing.T) {
	data := map[string]any{
		"data": []map[string]any{
			{"value": "original1"},
			{"value": "original2", "status": "pending"},
		},
	}

	lp := newLens(t, []string{"data", "*", "status"})
	got := collectValues(t, lp, data)
	want := []any{nil, "pending"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Getter returned %v, want %v", got, want)
	}
}

func TestNumericIndexOnSliceReturnsError(t *testing.T) {
	data := map[string]any{
		"items": []string{"zero", "one", "two"},
	}

	// Test getting by numeric index
	lp := newLens(t, []string{"items", "1"})
	val, err := lp.Get(data)
	if err != nil {
		t.Fatalf("Get with numeric index failed: %v", err)
	}
	if val != "one" {
		t.Fatalf("Get returned %v, want %q", val, "one")
	}

	// Test setting by numeric index
	if err := lp.Set(data, "ONE"); err != nil {
		t.Fatalf("Set with numeric index failed: %v", err)
	}
	
	val, err = lp.Get(data)
	if err != nil {
		t.Fatalf("Get after Set failed: %v", err)
	}
	if val != "ONE" {
		t.Fatalf("After Set, Get returned %v, want %q", val, "ONE")
	}

	// Test index 0
	lp0 := newLens(t, []string{"items", "0"})
	val, err = lp0.Get(data)
	if err != nil {
		t.Fatalf("Get with index 0 failed: %v", err)
	}
	if val != "zero" {
		t.Fatalf("Get at index 0 returned %v, want %q", val, "zero")
	}
}

func newLens(t *testing.T, path []string) *lenspath.Lenspath {
	t.Helper()
	if len(path) == 0 {
		t.Fatalf("path must not be empty")
	}
	lp, err := lenspath.Create(path)
	if err != nil {
		t.Fatalf("Create(%v) returned error: %v", path, err)
	}
	return lp
}

func collectValues(t *testing.T, lp *lenspath.Lenspath, data any) []any {
	t.Helper()
	var results []any
	if err := lp.Getter(data, func(value any) any {
		results = append(results, value)
		return value
	}); err != nil {
		t.Fatalf("Getter returned error: %v", err)
	}
	return results
}