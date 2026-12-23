package wire

import "time"

// Film is one film as a list and a sheet read it. id is TMDB's id.
//
// state is what the film is to the family: home (ready to watch), available
// (not at home, a parent can say yes), waiting (asked for, waiting for a
// parent), coming (on its way) or declined. Today the server derives it from
// Seerr's media status alone: 5 is home, 2 and 3 are coming and anything else
// is available. waiting, declined, askedBy and askedByName come with the
// requests, and isFriday is false until the Friday pick exists.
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
	// AskedBy is the person who asked for the film. Not sent yet.
	AskedBy *int64 `json:"askedBy,omitempty"`
	// AskedByName is that person's name. Not sent yet.
	AskedByName *string `json:"askedByName,omitempty"`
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
	// Kept says some films were left out because the reader may not see them.
	Kept bool `json:"kept"`
	// SyncedAt is when the shelf was last read from Seerr; left out when it
	// never was, or when Seerr is not set up.
	SyncedAt *time.Time `json:"syncedAt,omitempty"`
}
