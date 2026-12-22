package wire

// ChoreJobInput is the request body for adding or changing a chore job.
// The bounds mirror the CHECKs on chore_jobs.
type ChoreJobInput struct {
	Title string `json:"title" minLength:"1" maxLength:"60"`
	Note  string `json:"note,omitempty" maxLength:"120"`
	// Cadence is how often the job comes round: each day ticked earns its
	// stars. A one-off is done once and then gone; only a grab can be one.
	Cadence string `json:"cadence" enum:"daily,weekly,monthly,once" tstype:"'daily' | 'weekly' | 'monthly' | 'once'"`
	// PersonID is who does it. Left out, the job is up for grabs.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	// Stars is what one tick earns.
	Stars   int    `json:"stars" minimum:"1" maximum:"10"`
	DayPart string `json:"dayPart" enum:"morning,anytime,evening" tstype:"'morning' | 'anytime' | 'evening'"`
	// DueWeekday is the day a weekly job is due, Monday 1 to Sunday 7. A job
	// of any other cadence cannot have one.
	DueWeekday *int `json:"dueWeekday,omitempty" minimum:"1" maximum:"7"`
	// DueOn is the day a one-off is due. Optional, and only a one-off has one.
	DueOn *string `json:"dueOn,omitempty" format:"date"`
}

// ChoreJob is a chore job as a parent sees it in Admin.
type ChoreJob struct {
	ID int64 `json:"id"`
	ChoreJobInput
	SortOrder int `json:"sortOrder"`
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
