package wire

// PeopleContactList is the answer from GET /api/v1/contacts: the
// contacts the reader may see, by their soonest coming date, then name.
type PeopleContactList struct {
	Contacts []PeopleContact `json:"contacts"`
}

// PeopleContact is someone outside the house the family keeps dates for. It
// is never a person of the household: never in a picker, never given a task.
type PeopleContact struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Who is one line about them, such as "Jo's mother"; left out when
	// there is none.
	Who *string `json:"who,omitempty"`
	// IsParentsOnly is the "Only parents see" mark. A reader who is not a
	// parent is never sent such a contact.
	IsParentsOnly bool         `json:"isParentsOnly"`
	Dates         []PeopleDate `json:"dates"`
	// Next is the soonest coming date, today counting; left out when the
	// contact has no dates.
	Next *PeopleNextDate `json:"next,omitempty"`
}

// PeopleDate is a date that comes round every year.
type PeopleDate struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind" enum:"birthday,anniversary,other" tstype:"'birthday' | 'anniversary' | 'other'"`
	// Label names an other date, such as "Moved house"; left out for a
	// birthday or an anniversary.
	Label *string `json:"label,omitempty"`
	Month int     `json:"month" minimum:"1" maximum:"12"`
	// Day is checked against the month. February 29 shows on February 28
	// in a year that has none.
	Day int `json:"day" minimum:"1" maximum:"31"`
	// Year is when it first happened, when known.
	Year *int `json:"year,omitempty"`
}

// PeopleNextDate is a contact's soonest coming date.
type PeopleNextDate struct {
	DateID int64   `json:"dateId"`
	Kind   string  `json:"kind" enum:"birthday,anniversary,other" tstype:"'birthday' | 'anniversary' | 'other'"`
	Label  *string `json:"label,omitempty"`
	// Date is its next day in the household's zone, YYYY-MM-DD; today
	// counts.
	Date string `json:"date" format:"date"`
	// DaysAway is how many days until it: 0 is today.
	DaysAway int `json:"daysAway" minimum:"0"`
	// Years is the age turned or the years married on that day; left out
	// when the year is not known.
	Years *int `json:"years,omitempty"`
}

// PeopleDateInput is one date in a save.
type PeopleDateInput struct {
	Kind string `json:"kind" enum:"birthday,anniversary,other" tstype:"'birthday' | 'anniversary' | 'other'"`
	// Label is needed for an other date and refused for the rest.
	Label *string `json:"label,omitempty" minLength:"1" maxLength:"40"`
	Month int     `json:"month" minimum:"1" maximum:"12"`
	Day   int     `json:"day" minimum:"1" maximum:"31"`
	// Year is refused when it is after this year, or when it is not a leap
	// year for February 29.
	Year *int `json:"year,omitempty" minimum:"1900" maximum:"2200"`
}

// PeopleContactInput is the body of POST /api/v1/contacts.
type PeopleContactInput struct {
	Name          string            `json:"name" minLength:"1" maxLength:"80"`
	Who           *string           `json:"who,omitempty" minLength:"1" maxLength:"80"`
	IsParentsOnly bool              `json:"isParentsOnly,omitempty"`
	Dates         []PeopleDateInput `json:"dates,omitempty" maxItems:"20"`
}

// PeopleContactChange is the body of PATCH /api/v1/contacts/{id}:
// each field sent is changed, and the rest are kept.
type PeopleContactChange struct {
	Name *string `json:"name,omitempty" minLength:"1" maxLength:"80"`
	Who  *string `json:"who,omitempty" minLength:"1" maxLength:"80"`
	// ClearWho takes the line away; refused beside who.
	ClearWho      bool  `json:"clearWho,omitempty"`
	IsParentsOnly *bool `json:"isParentsOnly,omitempty"`
}

// PeopleDatesInput is the body of PUT /api/v1/contacts/{id}/dates:
// the contact's whole list of dates, which replaces the one kept.
type PeopleDatesInput struct {
	Dates []PeopleDateInput `json:"dates" maxItems:"20"`
}
