package wire

// Person is someone in the household as every screen may see them.
type Person struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Initial string `json:"initial"`
	// Color is a lower-case hex colour, such as "#7b5cd6".
	Color     string `json:"color"`
	Role      string `json:"role" enum:"parent,kid" tstype:"'parent' | 'kid'"`
	SortOrder int    `json:"sortOrder"`
	// HasPin says whether the person can unlock a wall; the PIN itself never
	// leaves the server.
	HasPin bool `json:"hasPin"`
	// LeftCount is how many of today's todos are still open.
	LeftCount int `json:"leftCount"`
}

// PersonList is the answer from GET /api/v1/people: active people in sort
// order.
type PersonList struct {
	People []Person `json:"people"`
}

// PersonDetail is a person as a parent sees them in Admin.
type PersonDetail struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Initial string `json:"initial"`
	Color   string `json:"color"`
	Role    string `json:"role" enum:"parent,kid" tstype:"'parent' | 'kid'"`
	// Birthday is YYYY-MM-DD.
	Birthday *string `json:"birthday,omitempty" format:"date"`
	// SSOSubject is the identity the sign-in proxy reports for this person.
	SSOSubject *string `json:"ssoSubject,omitempty"`
	HasPin     bool    `json:"hasPin"`
	SortOrder  int     `json:"sortOrder"`
	Active     bool    `json:"active"`
	// BoardLocked is true when a parent has said this person may not arrange
	// their own page.
	BoardLocked bool `json:"boardLocked"`
}

// PersonDetailList is the answer from GET /api/v1/people/details.
type PersonDetailList struct {
	People []PersonDetail `json:"people"`
}

// PersonInput is the request body for creating and updating a person. The
// bounds mirror the CHECKs on people. An empty ssoSubject is stored as none.
type PersonInput struct {
	Name       string  `json:"name" minLength:"1" maxLength:"40"`
	Initial    string  `json:"initial" minLength:"1" maxLength:"2"`
	Color      string  `json:"color" pattern:"^#[0-9a-f]{6}$"`
	Role       string  `json:"role" enum:"parent,kid" tstype:"'parent' | 'kid'"`
	Birthday   *string `json:"birthday,omitempty" format:"date"`
	SSOSubject *string `json:"ssoSubject,omitempty" maxLength:"120"`
	SortOrder  int     `json:"sortOrder" minimum:"0" maximum:"999"`
	Active     bool    `json:"active"`
	// BoardLocked keeps the person from arranging their own page. Left out,
	// they may.
	BoardLocked bool `json:"boardLocked,omitempty"`
}

// SetPin is the request body for PUT /api/v1/people/{id}/pin.
type SetPin struct {
	PIN string `json:"pin" pattern:"^[0-9]{4,8}$"`
}

// Pillar is one of the areas of family life that goals hang from.
type Pillar struct {
	ID          int64  `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	LongName    string `json:"longName"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

// PillarList is the answer from GET /api/v1/pillars.
type PillarList struct {
	Pillars []Pillar `json:"pillars"`
}
