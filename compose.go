package lenspath

// Compose creates a new Lenspath by appending additional lens segments to this Lenspath.
// The original Lenspath is not modified; a new instance is returned.
//
// This is useful for building up complex paths programmatically or reusing common path prefixes.
//
// Examples:
//
//	base, _ := Create([]string{"users", "0"})
//	namePath, _ := base.Compose([]Lens{"name"})     // users[0].name
//	emailPath, _ := base.Compose([]Lens{"email"})   // users[0].email
//	// base remains unchanged as []string{"users", "0"}
func (lp *Lenspath) Compose(lens []Lens) (*Lenspath, error) {
	newlens := append(lp.lens, lens...)
	copylens := make([]Lens, len(newlens))
	copy(copylens, newlens)

	if lens, err := Create(copylens); err != nil {
		return nil, err
	} else {
		return lens, nil
	}
}
