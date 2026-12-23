package movies_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/movies"
)

func us(rows ...movies.Release) []movies.Country {
	return []movies.Country{{Code: "GB", Releases: []movies.Release{{Certification: "U", Type: 3, Date: "1990-01-01T00:00:00.000Z"}}}, {Code: "US", Releases: rows}}
}

func rel(cert string, typ int, date string) movies.Release {
	return movies.Release{Certification: cert, Type: typ, Date: date}
}

func TestAgeOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		releases []movies.Country
		adult    bool
		cert     string
		age      movies.Age
	}{
		{"G is everyone", us(rel("G", 3, "1995-11-22T00:00:00.000Z")), false, "G", movies.AgeEveryone},
		{"PG is 7 and up", us(rel("PG", 3, "2016-11-23T00:00:00.000Z")), false, "PG", movies.AgeSevenUp},
		{"PG-13 is grown-ups", us(rel("PG-13", 3, "1993-06-11T00:00:00.000Z")), false, "PG-13", movies.AgeGrownUps},
		{"R is grown-ups", us(rel("R", 3, "1979-05-25T00:00:00.000Z")), false, "R", movies.AgeGrownUps},
		{"NC-17 is grown-ups", us(rel("NC-17", 3, "2020-01-01T00:00:00.000Z")), false, "NC-17", movies.AgeGrownUps},
		{"NR is grown-ups", us(rel("NR", 3, "2020-01-01T00:00:00.000Z")), false, "NR", movies.AgeGrownUps},
		{"an unknown string is grown-ups", us(rel("TV-Y7", 3, "2020-01-01T00:00:00.000Z")), false, "TV-Y7", movies.AgeGrownUps},
		{"lower case is grown-ups", us(rel("g", 3, "2020-01-01T00:00:00.000Z")), false, "g", movies.AgeGrownUps},
		{"mixed case is grown-ups", us(rel("Pg", 3, "2020-01-01T00:00:00.000Z")), false, "Pg", movies.AgeGrownUps},
		{"spaces around G are trimmed", us(rel(" G ", 3, "2020-01-01T00:00:00.000Z")), false, "G", movies.AgeEveryone},
		{"too long to keep is grown-ups", us(rel("G-and-more-text", 3, "2020-01-01")), false, "", movies.AgeGrownUps},
		{"an empty certification is grown-ups", us(rel("", 3, "2020-01-01T00:00:00.000Z")), false, "", movies.AgeGrownUps},
		{"no US entry is grown-ups", []movies.Country{{Code: "GB", Releases: []movies.Release{rel("U", 3, "2020-01-01")}}}, false, "", movies.AgeGrownUps},
		{"no releases at all is grown-ups", nil, false, "", movies.AgeGrownUps},
		{"a US entry with no rows is grown-ups", us(), false, "", movies.AgeGrownUps},
		{"an adult film is grown-ups even rated G", us(rel("G", 3, "2020-01-01T00:00:00.000Z")), true, "G", movies.AgeGrownUps},
		{
			"the earliest rating wins over a later re-release",
			us(rel("PG", 3, "1993-06-11T00:00:00.000Z"), rel("G", 3, "2013-04-05T00:00:00.000Z")), false, "PG", movies.AgeSevenUp,
		},
		{
			"the order of the rows does not matter",
			us(rel("G", 3, "2013-04-05T00:00:00.000Z"), rel("PG", 3, "1993-06-11T00:00:00.000Z")), false, "PG", movies.AgeSevenUp,
		},
		{
			"an empty premiere row is passed over",
			us(rel("", 1, "1995-10-01T00:00:00.000Z"), rel("G", 3, "1995-11-22T00:00:00.000Z")), false, "G", movies.AgeEveryone,
		},
		{
			"a premiere's rating does not count while a release has one",
			us(rel("R", 1, "1990-01-01T00:00:00.000Z"), rel("G", 4, "1995-11-22T00:00:00.000Z")), false, "G", movies.AgeEveryone,
		},
		{
			"digital and physical count",
			us(rel("PG", 5, "2001-01-01T00:00:00.000Z"), rel("G", 4, "2002-01-01T00:00:00.000Z")), false, "PG", movies.AgeSevenUp,
		},
		{
			"theatrical wins a tie on the day",
			us(rel("PG", 4, "2001-01-01T00:00:00.000Z"), rel("G", 3, "2001-01-01T00:00:00.000Z")), false, "G", movies.AgeEveryone,
		},
		{
			"with none of types 3 to 5, any non-empty US rating, earliest",
			us(rel("PG-13", 2, "2005-01-01T00:00:00.000Z"), rel("PG", 1, "2004-01-01T00:00:00.000Z"), rel("", 6, "2003-01-01T00:00:00.000Z")), false, "PG", movies.AgeSevenUp,
		},
		{
			"a type 3 to 5 row beats an earlier premiere",
			us(rel("G", 1, "1990-01-01T00:00:00.000Z"), rel("PG-13", 3, "2000-01-01T00:00:00.000Z")), false, "PG-13", movies.AgeGrownUps,
		},
		{
			"a row with no date comes after one with a date",
			us(rel("R", 3, ""), rel("G", 3, "2000-01-01T00:00:00.000Z")), false, "G", movies.AgeEveryone,
		},
		{
			"only the US is read",
			[]movies.Country{{Code: "GB", Releases: []movies.Release{rel("U", 3, "1990-01-01")}}, {Code: "US", Releases: []movies.Release{rel("G", 3, "2000-01-01")}}},
			false, "G", movies.AgeEveryone,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cert, age := movies.AgeOf(tc.releases, tc.adult)
			if cert != tc.cert {
				t.Errorf("certification = %q, want %q", cert, tc.cert)
			}
			if age != tc.age {
				t.Errorf("age = %q, want %q", age, tc.age)
			}
		})
	}
}
