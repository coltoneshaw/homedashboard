package wire

import "time"

// PersonLogEntry is one thing that happened for a person, in their log.
type PersonLogEntry struct {
	ID int64 `json:"id"`
	// PersonID is whose log it is in: who it happened for.
	PersonID int64     `json:"personId"`
	At       time.Time `json:"at"`
	// Module is the module it came from.
	Module string `json:"module"`
	// Kind is what happened, in the module's own word: done, given, spent.
	Kind string `json:"kind"`
	// Title is the sentence to show, made on the server.
	Title string `json:"title"`
	// ByID is who did it, when that was somebody other than the person. Left
	// out for the person themselves, the wall with nobody signed in and the
	// server.
	ByID *int64 `json:"byId,omitempty"`
	// Link is what the entry opens. Left out when it opens nothing.
	Link *PersonLogLink `json:"link,omitempty"`
	// IsParents marks an entry only a parent is sent.
	IsParents bool `json:"isParents"`
	// IsNew is true when this entry is one of those that make hasNew true:
	// the person reading their own log, an entry somebody else did, newer
	// than they last looked. Always sent, and false for every other reader.
	IsNew bool `json:"isNew"`
}

// PersonLogLink names the thing an entry opens: its module and its id there.
type PersonLogLink struct {
	Module string `json:"module"`
	ID     string `json:"id"`
}

// PersonLog is the response of GET /api/v1/log: a page of a person's log.
type PersonLog struct {
	// Entries are newest first, at most the limit asked for, and only what
	// the reader may see.
	Entries []PersonLogEntry `json:"entries"`
	// More says there is an older entry this reader may see: ask again with
	// before set to the last entry's id.
	More bool `json:"more"`
	// HasNew says something the person may see happened since they last
	// looked, whether or not it is on this page: true when any such entry is
	// isNew. Only ever true for the person themselves.
	HasNew bool `json:"hasNew"`
	// SeenAt is when the person last looked at their log. Sent to the person
	// themselves only, and left out until they first do.
	SeenAt *time.Time `json:"seenAt,omitempty"`
}

// PersonLogSeenInput is the request body for PUT /api/v1/log/seen.
type PersonLogSeenInput struct {
	PersonID int64 `json:"personId" minimum:"1"`
	// UpTo is the time of the newest entry the screen showed. The mark never
	// moves back, nor past now.
	UpTo time.Time `json:"upTo"`
}

// PersonLogSeen is the response of PUT /api/v1/log/seen.
type PersonLogSeen struct {
	SeenAt time.Time `json:"seenAt"`
}
