package wire

import "time"

// Notice is one thing the dashboard is telling the family.
type Notice struct {
	ID int64 `json:"id"`
	// Type is "module.name": the module before the dot owns it.
	Type string `json:"type"`
	// Module is the part of Type before the dot.
	Module string `json:"module"`
	// Subject says which thing of that type, when a type has more than one.
	Subject string `json:"subject"`
	// Kind is standing for a count that stays until it is dealt with, event
	// for a moment that is drawn over whatever screen is showing.
	Kind string `json:"kind" enum:"standing,event" tstype:"'standing' | 'event'"`
	// Level is attention for something to get to, urgent for something that
	// should not wait.
	Level string `json:"level" enum:"attention,urgent" tstype:"'attention' | 'urgent'"`
	// PersonID is whose it is. Absent for the whole family's.
	PersonID *int64 `json:"personId,omitempty"`
	// PersonIDs names who a notice is for when it is for named people (every
	// parent is told as well): the active people it names, all of them to
	// every reader who may read it. Absent for a notice for everyone or for
	// parents.
	PersonIDs []int64 `json:"personIds,omitempty"`
	Title     string  `json:"title"`
	Detail    string  `json:"detail"`
	// Count is how many things it stands for: 2 to buy.
	Count     int        `json:"count"`
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// NoticeList is the response of GET /api/v1/notices: everything that is up,
// urgent first.
type NoticeList struct {
	Notices []Notice `json:"notices"`
}

// NoticeInput is the request body for POST /api/v1/notices.
type NoticeInput struct {
	Type    string `json:"type" pattern:"^[a-z][a-z0-9]{0,29}\\.[a-z][a-zA-Z0-9]{0,39}$"`
	Subject string `json:"subject,omitempty" maxLength:"120"`
	Kind    string `json:"kind" enum:"standing,event" tstype:"'standing' | 'event'"`
	Level   string `json:"level" enum:"attention,urgent" tstype:"'attention' | 'urgent'"`
	// PersonID is whose it is. Leave out for the whole family's.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	Title    string `json:"title" minLength:"1" maxLength:"120"`
	Detail   string `json:"detail,omitempty" maxLength:"300"`
	// Count is how many things it stands for. Left out, one.
	Count int `json:"count,omitempty" minimum:"0" maximum:"999"`
	// ExpiresInSeconds takes it down by itself after that long. Left out, it
	// stays until it is cleared.
	ExpiresInSeconds int `json:"expiresInSeconds,omitempty" minimum:"0" maximum:"604800"`
}
