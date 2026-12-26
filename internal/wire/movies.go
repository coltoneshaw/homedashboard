package wire

import "time"

// Film is one film as a list and a sheet read it. id is TMDB's id.
//
// state is what the film is to the family: home (ready to watch), available
// (not at home, a parent can say yes), waiting (asked for, waiting for a
// parent), coming (on its way) or declined. The server derives it from
// Seerr: a film at home is home, one approved or being fetched is coming, one
// asked for that waits for a yes in Seerr is waiting, a request Seerr turned
// down is declined and any other film is available. Before Seerr's requests
// are first read, it comes from the film's media status alone (5 is home, 2
// and 3 are coming). askedByName is the Seerr user's name for a request made
// in Seerr, and askedBy the person a parent mapped that Seerr user to;
// isFriday is false until the Friday pick exists.
type Film struct {
	ID    int64  `json:"id" minimum:"1" doc:"TMDB's id for the film."`
	Title string `json:"title"`
	// ReleaseDate is YYYY-MM-DD; left out when Seerr sent none.
	ReleaseDate *string `json:"releaseDate,omitempty"`
	// RuntimeMin is the running time in minutes; left out when not known.
	RuntimeMin *int `json:"runtimeMin,omitempty"`
	// Age is who the film is for. The screen draws the words.
	Age string `json:"age" enum:"everyone,sevenUp,grownUps" tstype:"'everyone' | 'sevenUp' | 'grownUps'"`
	// Certification is the US rating text, such as PG; left out when unrated.
	Certification *string `json:"certification,omitempty"`
	// PosterVersion names the poster's file. The screen puts it in the
	// poster's address as ?v= so a new poster is fetched; the server ignores
	// it. Left out when the film has no poster.
	PosterVersion *string `json:"posterVersion,omitempty"`
	State         string  `json:"state" enum:"home,available,waiting,coming,declined" tstype:"'home' | 'available' | 'waiting' | 'coming' | 'declined'"`
	// SeerrStatus is where the film's request stands in Seerr, for a film that
	// has one: pendingApproval, approved, declined or failed. failed is sent
	// only to a parent; anyone else, a bare wall included, gets approved, and
	// the film's state is the same for everyone. Left out for a film with no
	// request.
	SeerrStatus *string `json:"seerrStatus,omitempty" enum:"pendingApproval,approved,declined,failed" tstype:"'pendingApproval' | 'approved' | 'declined' | 'failed'"`
	// AskedBy is the person who asked for the film at the wall, from the
	// session that asked, else the person a parent mapped the Seerr user to
	// for a request made in Seerr. Left out for an unmapped Seerr user and for
	// an ask from a bare wall with nobody signed in.
	AskedBy *int64 `json:"askedBy,omitempty"`
	// AskedByName is the Seerr user's name for a request filed in Seerr, plain
	// text and never an email address; left out for a film nobody asked for.
	AskedByName *string `json:"askedByName,omitempty"`
	// CanAnswer is true when the film is waiting and this reader may be offered
	// Yes and Not this one: a parent, or a screen where a parent can enter a
	// PIN. False for a kid, a token and any film that is not waiting.
	CanAnswer bool `json:"canAnswer"`
	// CanRetry is true when Seerr could not get the film and this reader is a
	// parent who may ask it again. False for everyone else and every other
	// film.
	CanRetry bool `json:"canRetry"`
	// IsFriday says the film is this Friday's pick. False until the Friday
	// pick exists.
	IsFriday bool `json:"isFriday"`
}

// FilmDetail is a film with its description, the answer from
// GET /api/v1/movies/films/{id}.
type FilmDetail struct {
	Film `tstype:",extends"`
	// Overview is a few plain lines about the film; left out when there is none.
	Overview *string `json:"overview,omitempty"`
}

// FilmList is a shelf of films, the answer from GET /api/v1/movies/films.
type FilmList struct {
	// Films are the films the reader may see, in the order Seerr gave them.
	Films []Film `json:"films"`
	// Failed, on the coming shelf only, are the films Seerr could not get:
	// asked for and approved but not on their way, so never among Films. Only
	// a parent is told a request failed; anyone else is told it was approved,
	// and it stays among Films. Left out on every other shelf and when there
	// are none.
	Failed []Film `json:"failed,omitempty"`
	// Kept says some films were left out because the reader may not see them.
	Kept bool `json:"kept"`
	// SyncedAt is when the shelf was last read from Seerr; left out when it
	// never was, or when Seerr is not set up.
	SyncedAt *time.Time `json:"syncedAt,omitempty"`
}

// SeerrUser is one of Seerr's users and the person a parent mapped it to.
// name is plain text and never an email address. personId is left out when
// the user is not mapped.
type SeerrUser struct {
	ID       int64  `json:"id" minimum:"1" doc:"Seerr's id for the user."`
	Name     string `json:"name"`
	PersonID *int64 `json:"personId,omitempty"`
}

// SeerrUsers is the answer from GET /api/v1/movies/seerr-users: Seerr's users
// by name, at most 500.
type SeerrUsers struct {
	Users []SeerrUser `json:"users"`
}

// SeerrUserMap is the body of PUT /api/v1/movies/seerr-users/{id}. personId
// is the person the Seerr user is, or null to clear the mapping.
type SeerrUserMap struct {
	PersonID *int64 `json:"personId" minimum:"1" required:"true" nullable:"true" tstype:"number | null" doc:"The person, or null to clear."`
}

// Friday is the film picked for the coming Friday, the answer from
// GET and PUT /api/v1/movies/friday.
type Friday struct {
	// On is the Friday the pick is for, YYYY-MM-DD, in the household's zone:
	// today when it is Friday, else the next one.
	On string `json:"on"`
	// IsPicked is true when that Friday has a pick, even if this reader may
	// not see the film (then Film and PickedBy are left out). It names no title.
	IsPicked bool `json:"isPicked"`
	// Film is the picked film. Left out when nothing is picked, when the film
	// is no longer at home, and when this reader may not see it.
	Film *FilmDetail `json:"film,omitempty"`
	// PickedBy is who picked it; left out with Film, and when that person
	// was removed or is not active.
	PickedBy *int64 `json:"pickedBy,omitempty"`
}

// FridayInput is a pick for the coming Friday.
type FridayInput struct {
	FilmID   int64 `json:"filmId" minimum:"1" maximum:"2147483647" doc:"TMDB's id for the film."`
	PersonID int64 `json:"personId" minimum:"1" doc:"Who is picking."`
}
