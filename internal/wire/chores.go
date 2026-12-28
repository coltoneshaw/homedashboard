package wire

// ChoreJobInput is the request body for adding or changing a chore job.
// The bounds mirror the CHECKs on chore_jobs.
type ChoreJobInput struct {
	Title string `json:"title" minLength:"1" maxLength:"60"`
	Note  string `json:"note,omitempty" maxLength:"120"`
	// Repeat is how often the job comes round. Left out with no cadence (or
	// "once"), the job is a one-off: done once and then gone, and only a grab
	// can be one.
	Repeat *Repeat `json:"repeat,omitempty"`
	// StartsOn is the first day a repeating job is up, which every "every N"
	// counts from. Left out, it stays, or is today when the rule changes.
	StartsOn *string `json:"startsOn,omitempty" format:"date"`
	// Cadence is the nearest of four to the rule, answered on a read. On a
	// write it is shorthand for a rule, taken beside repeat only when it is
	// what a read of that rule answers. Each day ticked earns its stars.
	Cadence string `json:"cadence,omitempty" enum:"daily,weekly,monthly,once" tstype:"'daily' | 'weekly' | 'monthly' | 'once'"`
	// PersonID is who does it. Left out, the job is up for grabs.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	// Stars is what one tick earns.
	Stars   int    `json:"stars" minimum:"1" maximum:"10"`
	DayPart string `json:"dayPart" enum:"morning,anytime,evening" tstype:"'morning' | 'anytime' | 'evening'"`
	// DueWeekday is the day a weekly job is due, Monday 1 to Sunday 7: on a
	// read a week rule's first weekday, on a write shorthand beside a weekly
	// cadence. A job of any other cadence cannot have one.
	DueWeekday *int `json:"dueWeekday,omitempty" minimum:"1" maximum:"7"`
	// DueOn is the day a one-off is due. Optional, and only a one-off has one.
	DueOn *string `json:"dueOn,omitempty" format:"date"`
}

// ChoreJob is a chore job as a parent sees it in Admin.
type ChoreJob struct {
	ID            int64 `json:"id"`
	ChoreJobInput `tstype:",extends"`
	SortOrder     int `json:"sortOrder"`
	// RepeatLabel is the rule in words, empty for a one-off.
	RepeatLabel string `json:"repeatLabel"`
}

// ChoreJobs is the answer to listing jobs: the active ones, in order.
type ChoreJobs struct {
	Jobs []ChoreJob `json:"jobs"`
}

// ChoreJobOrder is the request body for ordering jobs: every active job's id
// once, in the order wanted.
type ChoreJobOrder struct {
	IDs []int64 `json:"ids" maxItems:"500" minimum:"1"`
}

// ChoreItem is one job as the wall shows it for one date: in its own period
// (the day, the week or the month), done or not.
type ChoreItem struct {
	// ID is the job's id.
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Note  string `json:"note"`
	// Cadence is how often the job comes round.
	Cadence string `json:"cadence" enum:"daily,weekly,monthly,once" tstype:"'daily' | 'weekly' | 'monthly' | 'once'"`
	// RepeatLabel is the rule in words, empty for a one-off.
	RepeatLabel string `json:"repeatLabel"`
	// StretchLabel is the stretch it is due in, in words: "This week",
	// "These 3 months, any day". Empty for a rule of days and a one-off.
	StretchLabel string `json:"stretchLabel"`
	// StretchName is the stretch alone, never with ", any day": "This
	// week", "These 3 months". Empty exactly when StretchLabel is.
	StretchName string `json:"stretchName"`
	// IsEveryDay is true when the rule falls on every day.
	IsEveryDay bool   `json:"isEveryDay"`
	Stars      int    `json:"stars"`
	DayPart    string `json:"dayPart" enum:"morning,anytime,evening" tstype:"'morning' | 'anytime' | 'evening'"`
	SortOrder  int    `json:"sortOrder"`
	// Due says how pressing it is: late, today, later this week, or this month.
	Due string `json:"due" enum:"late,today,later,month" tstype:"'late' | 'today' | 'later' | 'month'"`
	// DueOn is the day it is due, when it has one.
	DueOn  *string `json:"dueOn,omitempty" format:"date"`
	IsDone bool    `json:"isDone"`
	// DoneOn is the day it was ticked.
	DoneOn *string `json:"doneOn,omitempty" format:"date"`
	// TickID is the tick that marks it done.
	TickID *int64 `json:"tickId,omitempty"`
	// CreditID is who got the stars: the owner, or whoever did a grab.
	CreditID *int64 `json:"creditId,omitempty"`
	// CanUntick is whether this reader may take the tick back: the same rule
	// the un-tick route enforces. False for a job that is not done. It is who
	// and when only: a parent any tick, anyone else the tick's own person
	// and only on the day it was made; a screen with nobody signed in is
	// told yes, as it asks who first. Kid lock and spent stars are not part
	// of it: a locked screen answers 423 and spent stars answer 409.
	CanUntick bool `json:"canUntick"`
	// HandedFrom is who the job belongs to, when a trip handed it to the person
	// it is shown under.
	HandedFrom *int64 `json:"handedFrom,omitempty"`
	// WeekDone is a daily job's seven days, Monday to Sunday.
	WeekDone []bool `json:"weekDone,omitempty" minItems:"7" maxItems:"7"`
}

// ChoreWeek is one past week of a person's stars.
type ChoreWeek struct {
	WeekStart string `json:"weekStart" format:"date"`
	Stars     int    `json:"stars"`
	// Place is 1 for the most stars that week, 0 when nobody earned any. Left
	// out for a reader who is not a parent: stars are sent, places are not.
	Place *int `json:"place,omitempty"`
}

// ChorePerson is one person's jobs and week.
//
// A parent can leave a person out of the race (Admin, Visibility, "<Name> in
// the race"). For a reader who may not see them the weekly totals, places and
// four weeks are left out, and so is the person from every place, the
// family's total and last week's winner. This hides the race only: the jobs,
// each job's stars, what is done and leftStars are the family's and always
// sent.
//
// Places are for parents. For any other reader (a kid, the screen with nobody
// signed in, a token without the admin scope) the stars are sent and place,
// placeLastWeek, starsChange, behindNext, each week's place and the family's
// lastWeekWinner are not in the JSON at all; the people come in the family's
// own order, never ordered by stars.
type ChorePerson struct {
	PersonID int64 `json:"personId"`
	// StarsThisWeek is what the person's ticks earned this week, less any
	// that were undone.
	StarsThisWeek *int `json:"starsThisWeek,omitempty"`
	// StarsLastWeek is the same for the week before.
	StarsLastWeek *int `json:"starsLastWeek,omitempty"`
	// Place is 1 for the most stars this week, among the people the reader
	// may see; equal stars share a place. Left out when nobody has earned
	// any yet.
	Place *int `json:"place,omitempty"`
	// PlaceLastWeek is the place the week before, left out when nobody
	// earned any.
	PlaceLastWeek *int `json:"placeLastWeek,omitempty"`
	// CanTick is whether this reader may tick this person's jobs, from the
	// rule the tick route enforces: a parent anyone's, a signed-in kid their
	// own, a screen with nobody signed in anyone's (it asks who first). False
	// for a service token and a sign-in linked to no person. It is who may
	// tick, not whether the screen is locked: a locked screen answers 423 and
	// asks for a parent's PIN.
	CanTick bool `json:"canTick"`
	// StarsChange is this week's stars less last week's. It goes where
	// StarsThisWeek goes and is left out with it.
	StarsChange *int `json:"starsChange,omitempty"`
	// BehindNext is the person just above in the race and how many stars up
	// they are. Left out for the person in first place, for a tie, when
	// nobody has earned a star, when the reader may not see this person's
	// race, and when the person above is one the reader may not see.
	BehindNext *ChoreAhead `json:"behindNext,omitempty"`
	// Weeks is the four weeks before this one, oldest first.
	Weeks []ChoreWeek `json:"weeks,omitempty"`
	// DoneSoFar and DueSoFar are "6 of 7": a daily job counts once a day, up
	// to the date asked for.
	DoneSoFar int `json:"doneSoFar"`
	DueSoFar  int `json:"dueSoFar"`
	// LeftThisWeek is the jobs not done yet; LeftStars is what they would
	// earn.
	LeftThisWeek int `json:"leftThisWeek"`
	LeftStars    int `json:"leftStars"`
	// LeftToday is the jobs not done that are due today or were due before:
	// every open daily job, and a weekly or one-off job on or past its day.
	LeftToday int         `json:"leftToday"`
	Jobs      []ChoreItem `json:"jobs"`
}

// ChoreAhead is the person one step up the race: who, and by how many stars.
type ChoreAhead struct {
	PersonID int64 `json:"personId"`
	// Stars is how many more stars they have this week; always above zero.
	Stars int `json:"stars" minimum:"1"`
}

// ChoreWinner is who earned the most stars in a week.
type ChoreWinner struct {
	PersonID int64 `json:"personId"`
	Stars    int   `json:"stars"`
}

// ChoreFamily is the family's week in two numbers and its stars. The stars
// add up only the people the reader may see.
type ChoreFamily struct {
	DoneSoFar     int `json:"doneSoFar"`
	DueSoFar      int `json:"dueSoFar"`
	StarsThisWeek int `json:"starsThisWeek"`
	StarsLastWeek int `json:"starsLastWeek"`
	// LastWeekWinner is left out when nobody earned a star or two people
	// tied.
	LastWeekWinner *ChoreWinner `json:"lastWeekWinner,omitempty"`
}

// ChoreDayDone is how many jobs one person ticked on a day.
type ChoreDayDone struct {
	PersonID int64 `json:"personId"`
	Count    int   `json:"count"`
}

// ChoreDay is one day of the week and what was ticked on it.
type ChoreDay struct {
	Date string         `json:"date" format:"date"`
	Done []ChoreDayDone `json:"done"`
}

// ChoresBoard is the answer from GET /chores.
type ChoresBoard struct {
	Date       string        `json:"date" format:"date"`
	WeekStart  string        `json:"weekStart" format:"date"`
	WeekEnd    string        `json:"weekEnd" format:"date"`
	MonthStart string        `json:"monthStart" format:"date"`
	Family     ChoreFamily   `json:"family"`
	People     []ChorePerson `json:"people"`
	// Grabs are the jobs up for grabs: open, and done in this period.
	Grabs []ChoreItem `json:"grabs"`
	// Days is Monday to Sunday.
	Days []ChoreDay `json:"days"`
	// IsMoreForParents is true when some person's stars were left out for
	// this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
	// DefaultStars is what a new weekly job is worth by the star rules today:
	// the value a form starts from. The rules themselves are for parents; this
	// number is not private.
	DefaultStars int `json:"defaultStars" minimum:"1" maximum:"10"`
}

// ChoreTickInput is the request body for ticking a job.
type ChoreTickInput struct {
	// PersonID is who did a grab, when a parent names them. Everyone else
	// is themselves.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
}

// ChoreTickResult is the answer to ticking or un-ticking a job.
type ChoreTickResult struct {
	Item ChoreItem `json:"item"`
	// StarsAdded is negative when an un-tick took stars back.
	StarsAdded  int `json:"starsAdded"`
	StarBalance int `json:"starBalance"`
}

// ChoreTick is a job that was done, as a parent reads it in Admin.
type ChoreTick struct {
	ID    int64  `json:"id"`
	JobID int64  `json:"jobId"`
	Title string `json:"title"`
	// Cadence is how often the job comes round.
	Cadence string `json:"cadence" enum:"daily,weekly,monthly,once" tstype:"'daily' | 'weekly' | 'monthly' | 'once'"`
	// PersonID is who got the stars.
	PersonID int64 `json:"personId"`
	// TickedBy is who tapped, when it is known.
	TickedBy *int64 `json:"tickedBy,omitempty"`
	// TickedOn is the day it was done.
	TickedOn string `json:"tickedOn" format:"date"`
	// PeriodStart is the day, the Monday or the 1st the tick counts for.
	PeriodStart string `json:"periodStart" format:"date"`
	Stars       int    `json:"stars"`
}

// ChoreTicks is the answer to listing done jobs, newest first.
type ChoreTicks struct {
	Ticks []ChoreTick `json:"ticks"`
}

// ChoreTripJob is one of the traveler's jobs a trip deals with.
type ChoreTripJob struct {
	JobID int64 `json:"jobId" minimum:"1"`
	// StandInID is who does the job while the traveler is away and earns its
	// stars. Left out, the job is excused.
	StandInID *int64 `json:"standInId,omitempty" minimum:"1"`
}

// ChoreTripInput is the request body for adding or changing a trip.
type ChoreTripInput struct {
	// PersonID is who is away. Left out, the whole family is.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	Title    string `json:"title,omitempty" maxLength:"60"`
	// FirstDay and LastDay are the days away, both included. At most 61 days.
	FirstDay string `json:"firstDay" format:"date"`
	LastDay  string `json:"lastDay" format:"date"`
	// Jobs are the traveler's jobs the trip excuses or hands over. A trip for
	// the family excuses every job on its days and names none.
	Jobs []ChoreTripJob `json:"jobs" maxItems:"100"`
}

// ChoreTrip is a trip as a parent sees it.
type ChoreTrip struct {
	ID             int64 `json:"id"`
	ChoreTripInput `tstype:",extends"`
	CreatedBy      *int64 `json:"createdBy,omitempty"`
}

// ChoreTrips is the answer to listing trips, earliest first.
type ChoreTrips struct {
	Trips []ChoreTrip `json:"trips"`
}

// TodoTickInput is the request body for ticking a to-do.
type TodoTickInput struct {
	// PersonID is who the tick is for, when a parent ticks on another
	// person's page. A signed-in person may name only themselves.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
}

// ChoreTripWeek is one week of who does what, after trips: the Travel page's
// week strip and who picks up extra.
type ChoreTripWeek struct {
	// WeekStart is the Monday of the week, the day asked for snapped to it.
	WeekStart string `json:"weekStart" format:"date"`
	// Days is Monday to Sunday.
	Days []ChoreTripDay `json:"days"`
	// Extra is what each stand-in picks up over the week.
	Extra []ChoreExtra `json:"extra"`
}

// ChoreTripDay is one day of the week.
type ChoreTripDay struct {
	Day string `json:"day" format:"date"`
	// Away is the active people away that day; a trip for everyone lists them all.
	Away []int64 `json:"away"`
	// Jobs are the jobs that fall on the day, in job order.
	Jobs []ChoreWeekJob `json:"jobs"`
}

// ChoreWeekJob is one job on one day.
type ChoreWeekJob struct {
	JobID int64  `json:"jobId"`
	Title string `json:"title"`
	// OwnerID is the job's owner; left out for a job up for grabs.
	OwnerID *int64 `json:"ownerId,omitempty"`
	// DoerID is who does it that day after trips; left out when it is excused
	// or a grab nobody has taken.
	DoerID    *int64 `json:"doerId,omitempty"`
	IsExcused bool   `json:"isExcused"`
	// IsHandedOver is true when a trip handed it to DoerID.
	IsHandedOver bool `json:"isHandedOver"`
}

// ChoreExtra is the jobs a person does for someone who is away over a week,
// and the stars they earn.
type ChoreExtra struct {
	PersonID int64 `json:"personId"`
	Jobs     int   `json:"jobs"`
	Stars    int   `json:"stars"`
}
