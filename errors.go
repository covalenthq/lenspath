package lenspath

import "fmt"

// EmptyLensPathErr is returned when attempting to create a Lenspath with an empty lens slice.
type EmptyLensPathErr struct{}

func (e *EmptyLensPathErr) Error() string {
	return "lenspath: must have at least one lens"
}

// InvalidLensPathErr is returned when a path cannot be traversed due to type mismatches
// or structural issues in the data.
type InvalidLensPathErr struct {
	index   int
	errType InvalidLensPathErrType
}

// InvalidLensPathErrType describes the kind of path traversal error.
type InvalidLensPathErrType string

const (
	// ArrayExpectedErr indicates a non-wildcard, non-numeric segment was used on an array/slice
	ArrayExpectedErr InvalidLensPathErrType = "expected array (*)"
	// LensPathStoppedErr indicates the path ended prematurely in the data structure
	LensPathStoppedErr = "could not navigate further, end of structure reached"
	// CannotSetFieldErr indicates a struct field cannot be modified
	CannotSetFieldErr = "cannot set field"
	// PathContainsArrErr indicates Get/Set was called on a path with wildcards (use Getter/Setter)
	PathContainsArrErr = "path contains *; use Getter/Setter() instead"
	// PathDoesntContainsArrErr indicates the path doesn't contain wildcards when expected
	PathDoesntContainsArrErr = "path does not contain *; use Get() instead"
)

// NewInvalidLensPathErr creates a new InvalidLensPathErr with the given context.
func NewInvalidLensPathErr(index int, errType InvalidLensPathErrType) *InvalidLensPathErr {
	return &InvalidLensPathErr{index, errType}
}

func (e *InvalidLensPathErr) Error() string {
	return fmt.Sprintf("lenspath: %s; lens index: %d", e.errType, e.index)
}

// Is implements error matching for InvalidLensPathErr.
func (e *InvalidLensPathErr) Is(err error) bool {
	_, ok := err.(*InvalidLensPathErr)
	return ok
}

// InvalidSetParamErr is returned when setter parameters don't match expectations.
type InvalidSetParamErr string

const (
	// ArrayParamExpectedErr indicates an array was expected for the set value
	ArrayParamExpectedErr InvalidSetParamErr = "expected array for set value"
	// ParamSizeMismatchErr indicates array parameter size doesn't match structure field array length
	ParamSizeMismatchErr InvalidSetParamErr = "array param and structure field array length should match"
)

func (e InvalidSetParamErr) Error() string {
	return fmt.Sprintf("lenspath: %s", string(e))
}
