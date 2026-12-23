package movies

import (
	"strings"
	"time"
)

// Age is who a film is for, in the three words the screens show.
type Age string

// The three ages. They are what movie_films.age holds and what Visibility is
// asked about.
const (
	// AgeEveryone is for the whole family (G).
	AgeEveryone Age = "everyone"
	// AgeSevenUp is for 7 and up (PG).
	AgeSevenUp Age = "sevenUp"
	// AgeGrownUps is everything else, and what is not known: it is hidden
	// until a parent opens it.
	AgeGrownUps Age = "grownUps"
)

// Country is one country's entry in a film's releases, as Seerr sends it
// under releases.results (TMDB's release_dates).
type Country struct {
	Code     string    `json:"iso_3166_1"`
	Releases []Release `json:"release_dates"`
}

// Release is one release of a film in a country. Type is TMDB's: 1 premiere,
// 2 limited, 3 theatrical, 4 digital, 5 physical, 6 TV.
type Release struct {
	Certification string `json:"certification"`
	Type          int    `json:"type"`
	Date          string `json:"release_date"`
}

// region is the one country whose ratings the module reads.
const region = "US"

// maxCertification is the longest certification text a row keeps.
const maxCertification = 8

// AgeOf is the certification a film carries and who it is for. The rule:
// the US entry; among its rows of type 3, 4 and 5 (theatrical, digital,
// physical) that have a certification, the earliest by release date, with
// the lower type first on a tie. Re-releases are rated again and premieres
// have an empty row, so the earliest rating is the film's own. If none of
// those types has one, any non-empty US certification, earliest. With none,
// there is no certification and the film is for grown-ups, as is any film
// with the adult flag, whatever it was rated.
func AgeOf(releases []Country, adult bool) (string, Age) {
	cert := certificationOf(releases)
	if adult {
		return cert, AgeGrownUps
	}
	return cert, ageFor(cert)
}

// ageFor maps a certification to an age. It matches G and PG exactly, in the
// upper case TMDB sends, after trimming whitespace. Anything else, lower case
// included, is for grown-ups.
func ageFor(cert string) Age {
	switch strings.TrimSpace(cert) {
	case "G":
		return AgeEveryone
	case "PG":
		return AgeSevenUp
	default:
		return AgeGrownUps
	}
}

func certificationOf(releases []Country) string {
	var us []Release
	for i := range releases {
		if strings.EqualFold(releases[i].Code, region) {
			us = append(us, releases[i].Releases...)
		}
	}
	if best, ok := earliest(us, func(r Release) bool { return r.Type >= 3 && r.Type <= 5 }); ok {
		return clean(best.Certification)
	}
	if best, ok := earliest(us, func(Release) bool { return true }); ok {
		return clean(best.Certification)
	}
	return ""
}

// earliest is the first by date, then type, then order, of the rows that
// have a certification and pass keep. A row with no date comes after any with
// one.
func earliest(rows []Release, keep func(Release) bool) (Release, bool) {
	var best Release
	found := false
	for _, r := range rows {
		if strings.TrimSpace(r.Certification) == "" || !keep(r) {
			continue
		}
		if !found || before(r, best) {
			best, found = r, true
		}
	}
	return best, found
}

func before(a, b Release) bool {
	ta, tb := when(a.Date), when(b.Date)
	switch {
	case ta.Equal(tb):
		return a.Type < b.Type
	case ta.IsZero():
		return false
	case tb.IsZero():
		return true
	default:
		return ta.Before(tb)
	}
}

// when reads TMDB's date, "1995-11-22T00:00:00.000Z" or just the day. A date
// that does not read is the zero time.
func when(s string) time.Time {
	if len(s) >= 10 {
		if t, err := time.Parse(time.DateOnly, s[:10]); err == nil {
			return t
		}
	}
	return time.Time{}
}

// clean trims a certification. Text too long for a row is dropped, not cut:
// it is not a rating anyone knows, so the film is for grown-ups either way.
func clean(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > maxCertification {
		return ""
	}
	return s
}
