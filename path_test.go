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

func TestNumericIndexSetter(t *testing.T) {
	// Test 1: Simple array of strings
	data := map[string]any{
		"items": []string{"a", "b", "c"},
	}

	lp := newLens(t, []string{"items", "1"})
	if err := lp.Set(data, "MODIFIED"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	items := data["items"].([]string)
	if items[1] != "MODIFIED" {
		t.Fatalf("Expected items[1] to be %q, got %q", "MODIFIED", items[1])
	}
	if items[0] != "a" || items[2] != "c" {
		t.Fatalf("Other elements should be unchanged: %v", items)
	}

	// Test 2: Nested path with index (array of maps)
	data2 := map[string]any{
		"users": []map[string]any{
			{"name": "Alice", "age": 30},
			{"name": "Bob", "age": 25},
			{"name": "Charlie", "age": 35},
		},
	}

	lp2 := newLens(t, []string{"users", "1", "name"})
	if err := lp2.Set(data2, "Robert"); err != nil {
		t.Fatalf("Set nested failed: %v", err)
	}

	users := data2["users"].([]map[string]any)
	if users[1]["name"] != "Robert" {
		t.Fatalf("Expected users[1].name to be %q, got %v", "Robert", users[1]["name"])
	}
	if users[1]["age"] != 25 {
		t.Fatalf("Expected users[1].age to be unchanged (25), got %v", users[1]["age"])
	}

	// Test 3: Index with Setter callback
	data3 := map[string]any{
		"scores": []int{10, 20, 30, 40},
	}

	lp3 := newLens(t, []string{"scores", "2"})
	if err := lp3.Setter(data3, func(oldVal any) any {
		// Double the value
		return oldVal.(int) * 2
	}); err != nil {
		t.Fatalf("Setter callback failed: %v", err)
	}

	scores := data3["scores"].([]int)
	if scores[2] != 60 {
		t.Fatalf("Expected scores[2] to be 60 (30*2), got %d", scores[2])
	}

	// Test 4: Deep nesting with multiple indices
	data4 := map[string]any{
		"matrix": [][]string{
			{"a", "b"},
			{"c", "d"},
			{"e", "f"},
		},
	}

	lp4 := newLens(t, []string{"matrix", "1", "0"})
	val, err := lp4.Get(data4)
	if err != nil {
		t.Fatalf("Get deep index failed: %v", err)
	}
	if val != "c" {
		t.Fatalf("Expected %q, got %v", "c", val)
	}

	if err := lp4.Set(data4, "C"); err != nil {
		t.Fatalf("Set deep index failed: %v", err)
	}

	matrix := data4["matrix"].([][]string)
	if matrix[1][0] != "C" {
		t.Fatalf("Expected matrix[1][0] to be %q, got %q", "C", matrix[1][0])
	}
}

func TestNumericIndexOutOfBounds(t *testing.T) {
	data := map[string]any{
		"items": []string{"a", "b", "c"},
	}

	// Test negative index
	lpNeg := newLens(t, []string{"items", "-1"})
	if _, err := lpNeg.Get(data); err == nil {
		t.Fatalf("Expected error for negative index, got nil")
	}

	// Test index beyond array length
	lpLarge := newLens(t, []string{"items", "10"})
	if _, err := lpLarge.Get(data); err == nil {
		t.Fatalf("Expected error for out-of-bounds index, got nil")
	}
}

func TestArrayCreationViaIndexSet(t *testing.T) {
	// Test 1: Create array when setting to non-existent key with index
	data := map[string]any{
		"existing": "value",
	}

	lp := newLens(t, []string{"newArray", "2"})
	if err := lp.Set(data, "item at index 2"); err != nil {
		t.Fatalf("Set to create array failed: %v", err)
	}

	// Verify the array was created
	arr, ok := data["newArray"]
	if !ok {
		t.Fatalf("Expected 'newArray' key to be created")
	}

	arrSlice, ok := arr.([]any)
	if !ok {
		t.Fatalf("Expected 'newArray' to be []any, got %T", arr)
	}

	if len(arrSlice) != 3 {
		t.Fatalf("Expected array length 3, got %d", len(arrSlice))
	}

	if arrSlice[2] != "item at index 2" {
		t.Fatalf("Expected arrSlice[2] to be %q, got %v", "item at index 2", arrSlice[2])
	}

	// Test 2: Create nested path with array creation
	data2 := map[string]any{}

	lp2 := newLens(t, []string{"users", "1", "name"})
	if err := lp2.Set(data2, "Alice"); err != nil {
		t.Fatalf("Set nested with array creation failed: %v", err)
	}

	users, ok := data2["users"]
	if !ok {
		t.Fatalf("Expected 'users' key to be created")
	}

	usersSlice, ok := users.([]any)
	if !ok {
		t.Fatalf("Expected 'users' to be []any, got %T", users)
	}

	if len(usersSlice) != 2 {
		t.Fatalf("Expected users length 2, got %d", len(usersSlice))
	}

	// usersSlice[1] should be a map with "name": "Alice"
	userMap, ok := usersSlice[1].(map[string]any)
	if !ok {
		t.Fatalf("Expected usersSlice[1] to be map, got %T", usersSlice[1])
	}

	if userMap["name"] != "Alice" {
		t.Fatalf("Expected users[1].name to be %q, got %v", "Alice", userMap["name"])
	}

	// Test 3: Set multiple values in newly created array
	data3 := map[string]any{}

	lp3a := newLens(t, []string{"items", "0"})
	lp3b := newLens(t, []string{"items", "2"})

	if err := lp3a.Set(data3, "first"); err != nil {
		t.Fatalf("Set items[0] failed: %v", err)
	}

	if err := lp3b.Set(data3, "third"); err != nil {
		t.Fatalf("Set items[2] failed: %v", err)
	}

	items, ok := data3["items"].([]any)
	if !ok {
		t.Fatalf("Expected 'items' to be []any, got %T", data3["items"])
	}

	if items[0] != "first" {
		t.Fatalf("Expected items[0] to be %q, got %v", "first", items[0])
	}

	if items[2] != "third" {
		t.Fatalf("Expected items[2] to be %q, got %v", "third", items[2])
	}

	// items[1] should be nil (zero value)
	if items[1] != nil {
		t.Fatalf("Expected items[1] to be nil, got %v", items[1])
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