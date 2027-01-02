package wire

// ListSummary is a list as GET /api/v1/lists reads it: one the reader may
// see and that is not archived.
type ListSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Kind is the key of the list's kind: "lists.made" for one a parent
	// made, or a module's own, such as "meals.groceries".
	Kind string `json:"kind"`
	// PersonID is whose list it is; left out for the family's.
	PersonID *int64 `json:"personId,omitempty"`
	// Fields are what a row may carry beside its name, in the order a
	// screen shows them.
	Fields []string `json:"fields" enum:"note,amount,label,day,person,price" tstype:"Array<'note' | 'amount' | 'label' | 'day' | 'person' | 'price'>"`
	// LabelName is what the label is called, such as "Store", when the list
	// has one.
	LabelName *string `json:"labelName,omitempty"`
	// Ticks says rows are ticked off.
	Ticks bool `json:"ticks"`
	// IsOnPlus says the dock's plus offers to add to it.
	IsOnPlus bool `json:"isOnPlus"`
	// HasPage says it has a page of its own in the dock.
	HasPage bool `json:"hasPage"`
	// CanAdd says whether the reader may add a row.
	CanAdd bool `json:"canAdd"`
	// CanEdit says whether the reader may change it or put it away: a
	// parent, on a list no module keeps.
	CanEdit bool `json:"canEdit"`
	// WhoAdds is who may add rows. Sent only when canEdit.
	WhoAdds *string `json:"whoAdds,omitempty" enum:"anyone,signedIn,parents" tstype:"'anyone' | 'signedIn' | 'parents'"`
	// IsForEveryone says everyone sees it. Sent only when canEdit.
	IsForEveryone *bool `json:"isForEveryone,omitempty"`
	// Left is how many open rows it has.
	Left int `json:"left"`
	// Totals add up the rows' prices. Sent only for a list that uses
	// price; a row with no price counts 0.
	Totals *ListTotals `json:"totals,omitempty"`
}

// ListTotals are a list's prices added up, in whole cents.
type ListTotals struct {
	// OpenCents is the open rows' prices.
	OpenCents int64 `json:"openCents"`
	// DoneCents is the ticked rows' prices.
	DoneCents int64 `json:"doneCents"`
}

// MakeList is the body of POST /api/v1/lists: a parent's new list.
type MakeList struct {
	Name   string   `json:"name" minLength:"1" maxLength:"60"`
	Fields []string `json:"fields" maxItems:"6" uniqueItems:"true" enum:"note,amount,label,day,person,price" tstype:"Array<'note' | 'amount' | 'label' | 'day' | 'person' | 'price'>"`
	// IsForEveryone says everyone sees it; otherwise its person and the
	// parents, or the parents alone on the family's.
	IsForEveryone bool   `json:"isForEveryone"`
	WhoAdds       string `json:"whoAdds" enum:"anyone,signedIn,parents" tstype:"'anyone' | 'signedIn' | 'parents'"`
	// PersonID is whose list it is; left out for the family's.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	IsOnPlus bool   `json:"isOnPlus"`
	HasPage  bool   `json:"hasPage"`
}

// ChangeList is the body of PATCH /api/v1/lists/{id}: only what is sent
// changes.
type ChangeList struct {
	Name *string `json:"name,omitempty" minLength:"1" maxLength:"60"`
	// Fields are all the fields its rows carry from now on. Taking one away
	// is refused while an open row carries it.
	Fields        []string `json:"fields,omitempty" maxItems:"6" uniqueItems:"true" enum:"note,amount,label,day,person,price" tstype:"Array<'note' | 'amount' | 'label' | 'day' | 'person' | 'price'>"`
	IsForEveryone *bool    `json:"isForEveryone,omitempty"`
	WhoAdds       *string  `json:"whoAdds,omitempty" enum:"anyone,signedIn,parents" tstype:"'anyone' | 'signedIn' | 'parents'"`
	PersonID      *int64   `json:"personId,omitempty" minimum:"1"`
	// ClearPerson makes it the family's.
	ClearPerson bool  `json:"clearPerson,omitempty"`
	IsOnPlus    *bool `json:"isOnPlus,omitempty"`
	HasPage     *bool `json:"hasPage,omitempty"`
}

// ListSummaries is the answer from GET /api/v1/lists, in the lists' order.
type ListSummaries struct {
	Lists []ListSummary `json:"lists"`
}

// ListItem is one row of a list.
type ListItem struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Note *string `json:"note,omitempty"`
	// Amount is a decimal with at most three places, as
	// MealGroceryItem.quantity.
	Amount   *string `json:"amount,omitempty"`
	Unit     *string `json:"unit,omitempty"`
	Label    *string `json:"label,omitempty"`
	Day      *string `json:"day,omitempty" format:"date"`
	PersonID *int64  `json:"personId,omitempty"`
	// PriceCents is the row's price in whole cents; left out when it has
	// none. 0 is a price.
	PriceCents *int64 `json:"priceCents,omitempty"`
	IsDone     bool   `json:"isDone"`
	// DoneOn is the day the row was ticked, in the household's zone; left
	// out while it is open.
	DoneOn   *string `json:"doneOn,omitempty" format:"date"`
	TickedBy *int64  `json:"tickedBy,omitempty"`
	AddedBy  *int64  `json:"addedBy,omitempty"`
	// CanTick is whether the reader may tick or untick the row: whoever
	// may add to the list, and on a row given to a person, that person or a
	// parent. False on a list that does not tick.
	CanTick bool `json:"canTick"`
	// CanRemove is whether the reader may change or remove the row: a
	// parent, or the one who added it while it is open.
	CanRemove bool `json:"canRemove"`
}

// ListDetail is the answer from GET /api/v1/lists/{id}: the list and its
// rows, the open ones in the order they were added, then the ticked ones,
// newest first.
type ListDetail struct {
	ListSummary `tstype:",extends"`
	Items       []ListItem `json:"items"`
}

// AddListItem is the body of POST /api/v1/lists/{id}/items. A field the
// list does not use is refused.
type AddListItem struct {
	Name     string  `json:"name" minLength:"1" maxLength:"120"`
	Note     *string `json:"note,omitempty" maxLength:"200"`
	Amount   *string `json:"amount,omitempty" maxLength:"20" doc:"A decimal with at most three places, above 0."`
	Unit     *string `json:"unit,omitempty" maxLength:"20"`
	Label    *string `json:"label,omitempty" maxLength:"40"`
	Day      *string `json:"day,omitempty" format:"date"`
	PersonID *int64  `json:"personId,omitempty" minimum:"1"`
	// PriceCents is a price in whole cents.
	PriceCents *int64 `json:"priceCents,omitempty" minimum:"0" maximum:"99999999"`
}

// ChangeListItem is the body of PATCH /api/v1/lists/{id}/items/{itemId}:
// only what is sent changes. An empty note, amount, unit or label empties
// it; clearDay, clearPerson and clearPrice empty those.
type ChangeListItem struct {
	Name     *string `json:"name,omitempty" minLength:"1" maxLength:"120"`
	Note     *string `json:"note,omitempty" maxLength:"200"`
	Amount   *string `json:"amount,omitempty" maxLength:"20" doc:"A decimal with at most three places, above 0, or empty."`
	Unit     *string `json:"unit,omitempty" maxLength:"20"`
	Label    *string `json:"label,omitempty" maxLength:"40"`
	Day      *string `json:"day,omitempty" format:"date"`
	PersonID *int64  `json:"personId,omitempty" minimum:"1"`
	// PriceCents is a price in whole cents.
	PriceCents  *int64 `json:"priceCents,omitempty" minimum:"0" maximum:"99999999"`
	ClearDay    bool   `json:"clearDay,omitempty"`
	ClearPerson bool   `json:"clearPerson,omitempty"`
	ClearPrice  bool   `json:"clearPrice,omitempty"`
}

// ListsCleared is the answer from DELETE /api/v1/lists/{id}/done: how many
// ticked rows went.
type ListsCleared struct {
	Removed int `json:"removed"`
}
