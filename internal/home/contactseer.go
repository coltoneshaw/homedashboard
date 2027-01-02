package home

import "context"

// ContactSeer answers which contacts the reader may see: People. Another
// module that keeps a link to a contact asks it before it lists or sets
// the link, so it never reads People's tables. One module offers it.
type ContactSeer interface {
	// SeenContacts is the contacts in ids that are there and that the
	// reader in ctx may see, in the order asked, each once, with the name
	// and nothing else. A contact that is hidden from the reader and one
	// that never was are both left out, and the answer cannot tell them
	// apart.
	SeenContacts(ctx context.Context, ids []int64) ([]SeenContact, error)
}

// SeenContact is a contact as another module may show it: its id and
// name. It is never a person of the household.
type SeenContact struct {
	ID   int64
	Name string
}

// GuestSeer answers which projects a contact is coming to: Projects. People
// asks it to show them on the contact, so it never reads Projects' tables.
// One module offers it.
type GuestSeer interface {
	// ComingTo is the projects the contact is a guest of that the reader
	// in ctx may see, by the rule the reader's list of projects follows:
	// the going ones first, each by its day, those with none last.
	ComingTo(ctx context.Context, contactID int64) ([]GuestProject, error)
}

// GuestProject is a project a contact is coming to, as People shows it.
type GuestProject struct {
	ID   int64
	Name string
	// Day is YYYY-MM-DD, empty when the project has none.
	Day    string
	IsOver bool
	// Page opens the project's board.
	Page string
}
