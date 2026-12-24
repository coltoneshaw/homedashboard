package seerr

import "time"

// film is one film the stand-in knows. The ids are made up and are not TMDB's
// ids: nothing here may be looked up anywhere else.
type film struct {
	id       int
	title    string
	year     int
	released string // YYYY-MM-DD; empty means "days from today" below
	days     int    // for an invented film: days from today, negative for past
	runtime  int
	// us is the US certification text, and usEntry whether Seerr sends a US
	// entry at all. usAlso is an extra US release with no certification, as
	// TMDB sends for a premiere.
	us       string
	usEntry  bool
	usAlso   bool
	adult    bool
	poster   bool
	media    int // Seerr's media status; 0 means the film has no mediaInfo
	overview string
}

// The titles, years, running times and US certifications of the real films
// are facts typed by hand. The overviews are written here, one plain line
// each. Posters are drawn by this package, never copied.
var films = []film{
	{id: 1001, title: "Toy Story", year: 1995, released: "1995-11-22", runtime: 81, us: "G", usEntry: true, poster: true, media: 5, overview: "Toys that live when nobody is looking learn to share a bedroom."},
	{id: 1002, title: "The Lion King", year: 1994, released: "1994-06-24", runtime: 88, us: "G", usEntry: true, poster: true, media: 5, overview: "A lion cub must grow up and take his place as king."},
	{id: 1003, title: "Finding Nemo", year: 2003, released: "2003-05-30", runtime: 100, us: "G", usEntry: true, poster: true, media: 5, overview: "A worried clownfish crosses the ocean to find his lost son."},
	{id: 1004, title: "Shrek", year: 2001, released: "2001-05-18", runtime: 90, us: "PG", usEntry: true, usAlso: true, poster: true, media: 5, overview: "A grumpy ogre sets out to get his swamp back and ends up on a rescue."},
	{id: 1005, title: "The Princess Bride", year: 1987, released: "1987-09-25", runtime: 98, us: "PG", usEntry: true, poster: true, overview: "A farm boy, a sword fight and a grandfather reading a story aloud."},
	{id: 1006, title: "E.T. the Extra-Terrestrial", year: 1982, released: "1982-06-11", runtime: 115, us: "PG", usEntry: true, poster: true, media: 1, overview: "A boy hides a visitor from space in his closet and helps him get home."},
	{id: 1007, title: "Back to the Future", year: 1985, released: "1985-07-03", runtime: 116, us: "PG", usEntry: true, poster: true, media: 5, overview: "A teenager is sent thirty years into the past and has to fix his own family."},
	{id: 1008, title: "Matilda", year: 1996, released: "1996-08-02", runtime: 98, us: "PG", usEntry: true, poster: true, media: 2, overview: "A small girl who loves books finds she can move things with her mind."},
	{id: 1009, title: "Spirited Away", year: 2001, released: "2001-07-20", runtime: 125, us: "PG", usEntry: true, poster: true, media: 9, overview: "A girl takes a job at a bathhouse for spirits to free her parents."},
	{id: 1010, title: "Paddington 2", year: 2017, released: "2017-11-10", runtime: 103, us: "PG", usEntry: true, poster: true, media: 3, overview: "A polite bear takes odd jobs to buy a gift and is blamed for a theft."},
	{id: 1011, title: "Coco", year: 2017, released: "2017-11-22", runtime: 105, us: "PG", usEntry: true, poster: true, media: 5, overview: "A boy who wants to play music visits the land of his ancestors."},
	{id: 1012, title: "Jurassic Park", year: 1993, released: "1993-06-11", runtime: 127, us: "PG-13", usEntry: true, poster: true, media: 5, overview: "A theme park of living dinosaurs loses power on its opening weekend."},
	{id: 1013, title: "The Avengers", year: 2012, released: "2012-05-04", runtime: 143, us: "PG-13", usEntry: true, poster: true, media: 5, overview: "A team of heroes has to learn to work together to stop an invasion."},
	{id: 1014, title: "Alien", year: 1979, released: "1979-05-25", runtime: 117, us: "R", usEntry: true, poster: true, overview: "The crew of a cargo ship finds out they are not alone on board."},

	// Invented, to cover the shapes a reader has to handle.
	{id: 1101, title: "The Quiet Lighthouse", days: -30, runtime: 92, us: "NR", usEntry: true, poster: true, overview: "A keeper and a stray dog wait out a very long storm."},
	{id: 1102, title: "Paper Boats", days: 45, runtime: 88, us: "", usEntry: true, usAlso: true, poster: true, overview: "Two cousins race folded boats down a rainy street."},
	{id: 1103, title: "Moonlit Orchard", days: -10, runtime: 101, usEntry: false, poster: true, overview: "A family inherits an orchard that only wakes at night."},
	{id: 1104, title: "Midnight Ledger", days: 10, runtime: 118, us: "NC-17", usEntry: true, adult: true, poster: true, overview: "An accountant finds a second set of books, for grown-ups only."},
	{id: 1105, title: "Lantern Parade", days: 20, runtime: 79, us: "G", usEntry: true, poster: false, overview: "A village makes lanterns for one bright night, and one will not light."},
	// Real titles, dated from today so New releases is never empty: four just
	// out and three coming. Their ids are made up, and so are their dates.
	{id: 1201, title: "Moana 2", days: -3, runtime: 100, us: "PG", usEntry: true, poster: true, overview: "A voyager answers a call from the far seas and sails with a crew of strangers."},
	{id: 1202, title: "Inside Out 2", days: -14, runtime: 96, us: "PG", usEntry: true, poster: true, overview: "A girl turns thirteen and new feelings arrive without knocking."},
	{id: 1203, title: "The Wild Robot", days: -25, runtime: 102, us: "PG", usEntry: true, poster: true, overview: "A robot washed up on an island learns to look after a gosling."},
	{id: 1204, title: "Wicked", days: -38, runtime: 160, us: "PG", usEntry: true, poster: true, overview: "Two young witches meet at school and take very different roads."},
	{id: 1205, title: "Zootopia 2", days: 7, runtime: 108, us: "PG", usEntry: true, poster: true, overview: "A rabbit and a fox track a case through every district of the city."},
	{id: 1206, title: "Dune: Part Two", days: 21, runtime: 166, us: "PG-13", usEntry: true, poster: true, overview: "A young leader joins the desert people and a war begins."},
	{id: 1207, title: "A Minecraft Movie", days: 35, runtime: 101, us: "PG", usEntry: true, poster: true, overview: "Four misfits are pulled into a blocky world and have to build their way out."},
}

// show and person are in the mixed results of a search, with ids of their
// own, so a caller has to keep only the films.
type show struct {
	id            int
	name, started string
}

type person struct {
	id   int
	name string
}

var (
	shows   = []show{{id: 9001, name: "Toy Town Tales", started: "2019-03-01"}}
	persons = []person{{id: 9101, name: "Nemo Alder"}}
)

// posterPath is the TMDB-style path Seerr sends: a slash and a file name.
func (f film) posterPath() *string {
	if !f.poster {
		return nil
	}
	p := posterFile(f.id)
	return &p
}

func posterFile(id int) string { return "/mockposter" + itoa(id) + ".jpg" }

// date is when the film came out: its own date, or days from today.
func (f film) date(today time.Time) string {
	if f.released != "" {
		return f.released
	}
	return today.AddDate(0, 0, f.days).Format(time.DateOnly)
}

// byID finds a film.
func byID(id int) (film, bool) {
	for _, f := range films {
		if f.id == id {
			return f, true
		}
	}
	return film{}, false
}
