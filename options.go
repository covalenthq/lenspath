package lenspath

// LenspathOptions is a function type for configuring Lenspath behavior.
type LenspathOptions func(*Lenspath) error

// WithOptions applies one or more configuration options to this Lenspath.
// Options are applied in order and the first error encountered stops processing.
//
// Examples:
//
//	lp, _ := Create([]string{"user", "name"})
//	lp.WithOptions(WithAssumeNil(false))
func (lp *Lenspath) WithOptions(opts ...LenspathOptions) error {
	for _, opt := range opts {
		if err := opt(lp); err != nil {
			return err
		}
	}

	return nil
}

// WithAssumeNil configures whether to assume nil values when a path cannot be resolved.
//
// When assumeNil is true (default):
//   - Missing keys in maps return nil without error
//   - Missing fields in structs return nil without error
//
// When assumeNil is false:
//   - Missing paths return errors during traversal
//
// This option primarily affects getter operations.
//
// Examples:
//
//	lp, _ := Create([]string{"user", "age"})
//	lp.WithOptions(WithAssumeNil(true))   // Missing "age" returns nil
//	lp.WithOptions(WithAssumeNil(false))  // Missing "age" returns error
func WithAssumeNil(assumeNil bool) LenspathOptions {
	return func(lp *Lenspath) error {
		lp.assumeNil = assumeNil
		return nil
	}
}
