package wire

// PlusAction is one thing the dock's plus button can add.
type PlusAction struct {
	// ID is what a module's screen registers the action as: a module id, a
	// dot and a name. The server does not know the actions: an id it has
	// never seen is kept as sent.
	ID string `json:"id" minLength:"3" maxLength:"64" pattern:"^[a-z][a-z0-9]{0,29}\\.[a-z][a-zA-Z0-9]{0,39}$" example:"meals.grocery"`
	// On is false for an action the plus button leaves out.
	On bool `json:"on"`
}

// PlusActions is the response of GET /api/v1/plus and the body and response
// of PUT /api/v1/plus: the household's list, whole and in its order.
type PlusActions struct {
	Actions []PlusAction `json:"actions" nullable:"false" maxItems:"64"`
}
