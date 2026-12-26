package wire

import "time"

// Fitness keeps distances in hundredths of a mile and weights in tenths of a
// pound, as whole numbers, and times in seconds. A pace is seconds per mile.

// FitnessPlanDay is one session a person plans for a day of every week.
// weekday is 1 for Monday to 7 for Sunday.
type FitnessPlanDay struct {
	Weekday   int    `json:"weekday" minimum:"1" maximum:"7"`
	Kind      string `json:"kind" enum:"run,lift" tstype:"'run' | 'lift'"`
	RegularID *int64 `json:"regularId,omitempty" minimum:"1" doc:"The person's regular workout planned for this day, of the same kind. Left out for a kind alone."`
}

// FitnessWorkout is one run or lift as a list and a day's cell show it.
// hundredthMiles, seconds and paceSeconds are sent for a run;
// liftCount and tenthsLifted for a lift (the weight of every set times
// its reps).
type FitnessWorkout struct {
	ID               int64  `json:"id" minimum:"1"`
	PersonID         int64  `json:"personId" minimum:"1"`
	Day              string `json:"day" doc:"YYYY-MM-DD."`
	Kind             string `json:"kind" enum:"run,lift,other" tstype:"'run' | 'lift' | 'other'"`
	Title            string `json:"title" doc:"What the person called it. Empty when they did not. For an other session, its name."`
	HundredthMiles   *int   `json:"hundredthMiles,omitempty"`
	Seconds          *int   `json:"seconds,omitempty"`
	PaceSeconds      *int   `json:"paceSeconds,omitempty" doc:"Seconds per mile, for a run."`
	LiftCount        *int   `json:"liftCount,omitempty"`
	TenthsLifted     *int64 `json:"tenthsLifted,omitempty"`
	Note             string `json:"note" doc:"What the person wrote about it. Empty when they wrote nothing."`
	RegularID        *int64 `json:"regularId,omitempty" doc:"The regular workout it came from, when it came from one that is still there."`
	Minutes          *int   `json:"minutes,omitempty" doc:"How long, for an other session."`
	CountsTowardPlan bool   `json:"countsTowardPlan" doc:"For an other session: whether it stands in for its day's planned session. Always false for a run or a lift."`
	IsFromStrava     bool   `json:"isFromStrava" doc:"True only for a workout read from Strava: an edit must send its day, title, distance and time unchanged (422 otherwise). False for one typed, a typed run that took a Strava id included: it is fully editable."`
}

// FitnessSet is one set of a lift: how many reps at what weight, or for a
// timed move (a plank) how many seconds. A set has reps or seconds, never
// both and never neither. A set not finished is its reps as done. A
// warmup set is kept with the rest and counts for nothing.
type FitnessSet struct {
	Reps     int  `json:"reps,omitempty" minimum:"0" maximum:"100" doc:"Reps done. Left out for a timed set."`
	Seconds  int  `json:"seconds,omitempty" minimum:"0" maximum:"3600" doc:"Seconds held, in place of reps. Left out for a set of reps."`
	Tenths   int  `json:"tenths" minimum:"0" maximum:"30000" doc:"The weight in tenths of the unit (the household's Weight unit); 0 for body weight."`
	IsWarmup bool `json:"isWarmup,omitempty" doc:"A warmup set: kept, but left out of the weight lifted, of whether the lift went as planned and of the next load."`
}

// FitnessLift is one exercise of a lift workout and its sets, in order.
type FitnessLift struct {
	Name string       `json:"name" minLength:"1" maxLength:"40"`
	Sets []FitnessSet `json:"sets" minItems:"1" maxItems:"20"`
}

// FitnessSession is a lift or a run going on now: what a parent started and
// fills in until they finish it, which makes it a workout. A run is one
// exercise with one set: its time and its distance.
type FitnessSession struct {
	ID        int64                `json:"id"`
	PersonID  int64                `json:"personId"`
	Kind      string               `json:"kind" enum:"lift,run" tstype:"'lift' | 'run'"`
	RegularID *int64               `json:"regularId,omitempty" doc:"The regular workout it was started from, while it is there."`
	Title     string               `json:"title"`
	StartedAt time.Time            `json:"startedAt"`
	Lifts     []FitnessSessionLift `json:"lifts" doc:"The exercises, in order."`
}

// FitnessSessionLift is one exercise of a live session and its sets.
type FitnessSessionLift struct {
	// Order is the exercise's place in the session from 1, and names it in a
	// remove or a move.
	Order int                 `json:"order" minimum:"1" maximum:"20"`
	Name  string              `json:"name"`
	Sets  []FitnessSessionSet `json:"sets"`
}

// FitnessSessionSet is one set of a live session. N counts the session's
// sets from 1 across every exercise, and names the set to change.
type FitnessSessionSet struct {
	N              int  `json:"n"`
	Reps           int  `json:"reps,omitempty" doc:"Reps. Left out for a timed set."`
	Seconds        int  `json:"seconds,omitempty" doc:"Seconds held, in place of reps; a run's time."`
	HundredthMiles int  `json:"hundredthMiles,omitempty" doc:"A run's distance in hundredths of a mile. Left out for a lift."`
	Tenths         int  `json:"tenths" doc:"The weight in tenths of the unit; 0 for body weight."`
	Done           bool `json:"done"`
	IsWarmup       bool `json:"isWarmup" doc:"A warmup set: it does not count toward the next load."`
}

// FitnessSessions is the live sessions a reader may see.
type FitnessSessions struct {
	Sessions []FitnessSession `json:"sessions"`
}

// FitnessSessionInput starts a live session for a parent with the sets they
// mean to do, none of them done yet.
type FitnessSessionInput struct {
	PersonID  int64         `json:"personId" minimum:"1"`
	RegularID *int64        `json:"regularId,omitempty" minimum:"1" doc:"The person's regular lift or run this is. With no title, the title is its name. A regular run starts a run with its distance and a time at the person's pace."`
	Title     string        `json:"title,omitempty" maxLength:"60"`
	Lifts     []FitnessLift `json:"lifts,omitempty" maxItems:"20" doc:"The exercises. Left out with a regular, each one is filled from its next weight with a warmup ramp on a bar."`
}

// FitnessSessionSetInput replaces one set of a live session whole.
type FitnessSessionSetInput struct {
	Reps           int  `json:"reps,omitempty" minimum:"0" maximum:"100" doc:"Reps. Left out for a timed set."`
	Seconds        int  `json:"seconds,omitempty" minimum:"0" maximum:"86400" doc:"Seconds held, in place of reps, at most an hour; a run's time."`
	HundredthMiles int  `json:"hundredthMiles,omitempty" minimum:"0" maximum:"10000" doc:"A run's distance in hundredths of a mile. Only a run has one."`
	Tenths         int  `json:"tenths" minimum:"0" maximum:"30000" doc:"The weight in tenths of the unit; 0 for body weight."`
	Done           bool `json:"done"`
	IsWarmup       bool `json:"isWarmup,omitempty" doc:"A warmup set."`
}

// FitnessWorkoutDetail is one workout whole: a run's miles one by one and a
// lift's sets.
type FitnessWorkoutDetail struct {
	Workout FitnessWorkout `json:"workout"`
	Splits  []int          `json:"splits" doc:"Seconds for each whole mile of a run, in order. Empty for a lift or a run with none kept."`
	Lifts   []FitnessLift  `json:"lifts" doc:"The exercises of a lift, in order. Empty for a run."`
}

// FitnessWorkoutInput logs a run or a lift. A run needs hundredthMiles and
// seconds and may have splits; a lift needs lifts and nothing of a run.
type FitnessWorkoutInput struct {
	PersonID         int64         `json:"personId" minimum:"1"`
	Day              string        `json:"day" doc:"YYYY-MM-DD, today or an earlier day."`
	Kind             string        `json:"kind" enum:"run,lift,other" tstype:"'run' | 'lift' | 'other'"`
	Title            string        `json:"title,omitempty" maxLength:"60" doc:"For an other session, its name, which it needs."`
	Minutes          int           `json:"minutes,omitempty" minimum:"0" maximum:"2880" doc:"How long, for an other session, which needs it. Nothing else has minutes."`
	CountsTowardPlan bool          `json:"countsTowardPlan,omitempty" doc:"Only for an other session: it stands in for that day's planned session. Default false."`
	HundredthMiles   int           `json:"hundredthMiles,omitempty" minimum:"0" maximum:"10000"`
	Seconds          int           `json:"seconds,omitempty" minimum:"0" maximum:"172800"`
	Splits           []int         `json:"splits,omitempty" maxItems:"100" doc:"Seconds for each whole mile, in order, each from 1 to 7200, and no more than one for each started mile."`
	Lifts            []FitnessLift `json:"lifts,omitempty" maxItems:"20"`
	Note             string        `json:"note,omitempty" maxLength:"500"`
	RegularID        *int64        `json:"regularId,omitempty" minimum:"1" doc:"The person's regular workout this is, of the same kind. With no title, the title is its name."`
}

// FitnessWorkoutEdit replaces a workout whole: the same fields as logging it
// without the person and the kind, which never change. Whatever is left out
// is taken away. A workout read from Strava keeps its day, title, miles and
// time (422 for a change): its note, its miles one by one and its lifts are
// the person's to edit.
type FitnessWorkoutEdit struct {
	Day              string        `json:"day" doc:"YYYY-MM-DD, today or an earlier day."`
	Title            string        `json:"title,omitempty" maxLength:"60"`
	Minutes          int           `json:"minutes,omitempty" minimum:"0" maximum:"2880" doc:"For an other session."`
	CountsTowardPlan bool          `json:"countsTowardPlan,omitempty" doc:"For an other session. Left out, off."`
	HundredthMiles   int           `json:"hundredthMiles,omitempty" minimum:"0" maximum:"10000"`
	Seconds          int           `json:"seconds,omitempty" minimum:"0" maximum:"172800"`
	Splits           []int         `json:"splits,omitempty" maxItems:"100" doc:"Seconds for each whole mile, in order, each from 1 to 7200, and no more than one for each started mile."`
	Lifts            []FitnessLift `json:"lifts,omitempty" maxItems:"20"`
	Note             string        `json:"note,omitempty" maxLength:"500"`
	RegularID        *int64        `json:"regularId,omitempty" minimum:"1" doc:"The person's regular workout this is, of the same kind. Left out, it is none."`
}

// FitnessPlanInput replaces a person's plan whole.
type FitnessPlanInput struct {
	Days []FitnessPlanDay `json:"days" maxItems:"14"`
}

// FitnessPlan is a person's plan.
type FitnessPlan struct {
	PersonID int64            `json:"personId" minimum:"1"`
	Days     []FitnessPlanDay `json:"days"`
}

// FitnessDay is one day of a week: what is planned for it and what was done.
// A screen draws a planned kind with a workout of its kind as done, one
// without as still to do, and a day with neither as nothing planned.
type FitnessDay struct {
	Day      string           `json:"day" doc:"YYYY-MM-DD."`
	IsToday  bool             `json:"isToday"`
	Planned  []string         `json:"planned" doc:"The kinds planned for this day: run, lift."`
	Workouts []FitnessWorkout `json:"workouts"`
}

// FitnessLastWeek is how the week before went: one number.
type FitnessLastWeek struct {
	Planned int `json:"planned"`
	Done    int `json:"done"`
}

// FitnessPerson is one person's week. planned is how many sessions the plan
// has for the week and done how many of them were met: a session is met by
// any workout of its kind that week, and extras do not raise it. In a rest
// week (planned is 0) isOnPace is false and the screen says "Rest week".
type FitnessPerson struct {
	PersonID       int64            `json:"personId" minimum:"1"`
	Plan           []FitnessPlanDay `json:"plan"`
	Days           []FitnessDay     `json:"days" minItems:"7" maxItems:"7" doc:"Monday to Sunday."`
	Planned        int              `json:"planned"`
	Done           int              `json:"done"`
	IsRestWeek     bool             `json:"isRestWeek"`
	IsOnPace       bool             `json:"isOnPace" doc:"Done is at least the plan's share of the week to date: done times 7 is at least planned times today's weekday number."`
	HundredthMiles int              `json:"hundredthMiles" doc:"Miles run this week."`
	LastWeek       FitnessLastWeek  `json:"lastWeek"`
}

// FitnessWeek is each person's week, for the parents the reader may see.
// isKept says there is more for the parents.
type FitnessWeek struct {
	WeekOf string          `json:"weekOf" doc:"The Monday, YYYY-MM-DD."`
	People []FitnessPerson `json:"people"`
	IsKept bool            `json:"isKept"`
}

// FitnessWorkouts is a list of workouts, newest first.
type FitnessWorkouts struct {
	Workouts []FitnessWorkout `json:"workouts"`
	IsKept   bool             `json:"isKept"`
}

// FitnessStrength is the best and the latest weight of one lift for a person.
type FitnessStrength struct {
	PersonID      int64           `json:"personId" minimum:"1"`
	Lift          string          `json:"lift"`
	BestTenths    int             `json:"bestTenths"`
	LastTenths    int             `json:"lastTenths" doc:"The heaviest set of the latest day the lift was done."`
	LastDay       string          `json:"lastDay" doc:"YYYY-MM-DD."`
	Recent        []FitnessRecent `json:"recent" maxItems:"8" doc:"The last eight sessions of the lift, oldest first, each its day and its heaviest weight."`
	NextTenths    int             `json:"nextTenths" doc:"What to lift next: the weight last used plus the step when the last session went as planned (every planned set at its planned reps or seconds), else the weight last used again. A lift no regular workout plans is the weight last used."`
	StepTenths    int             `json:"stepTenths" doc:"The step added after a session as planned, from the person's regular workout that has the lift (5, and 10 for a deadlift, in the unit when none has)."`
	Unit          string          `json:"unit" enum:"lb,kg" tstype:"'lb' | 'kg'" doc:"The unit every weight here is in: the household's Weight unit in Fitness settings."`
	Equipment     string          `json:"equipment" enum:"barbell,dumbbell,other" tstype:"'barbell' | 'dumbbell' | 'other'" doc:"What the lift is done with, from the person's regular workout that has it; other when none says."`
	BarTenth      int             `json:"barTenth,omitempty" minimum:"0" maximum:"600" doc:"A barbell lift's bar, in tenths of the unit. Left out for any other lift."`
	PlatesPerSide []int           `json:"platesPerSideHundredths" maxItems:"20" doc:"What goes on each side of the bar for the next weight, in hundredths of the unit, heaviest first. Empty for a lift that is not a barbell lift, for the bar alone, under the bar, and for a weight the household's plates cannot make exactly."`
}

// FitnessRecent is one session of a lift: its day and the heaviest weight.
type FitnessRecent struct {
	Day    string `json:"day" doc:"YYYY-MM-DD."`
	Tenths int    `json:"topTenths"`
}

// FitnessStrengthList is every lift a reader may see.
type FitnessStrengthList struct {
	Lifts  []FitnessStrength `json:"lifts"`
	IsKept bool              `json:"isKept"`
}

// FitnessRegularLift is one exercise of a regular lift workout: how many
// sets of how many reps (or seconds, for a timed move) at what starting
// weight, and the step to add when the last session went as planned.
type FitnessRegularLift struct {
	Exercise   string `json:"exercise" minLength:"1" maxLength:"40"`
	Sets       int    `json:"sets" minimum:"1" maximum:"20"`
	Reps       int    `json:"reps,omitempty" minimum:"0" maximum:"100" doc:"Reps in each set. Left out for a timed move."`
	Seconds    int    `json:"seconds,omitempty" minimum:"0" maximum:"3600" doc:"Seconds in each set, in place of reps."`
	Tenths     int    `json:"tenths" minimum:"0" maximum:"30000" doc:"The starting weight in tenths of the unit; 0 for body weight."`
	StepTenths *int   `json:"stepTenths,omitempty" minimum:"0" maximum:"1000" doc:"What is added when the last session went as planned. Always sent. On a write, left out is 5, and 10 for a deadlift, in tenths of the unit as 50 and 100; 0 is no step."`
	Equipment  string `json:"equipment,omitempty" enum:"barbell,dumbbell,other" tstype:"'barbell' | 'dumbbell' | 'other'" doc:"What it is done with. Always sent. On a write, left out is other: the tile draws plates only for a barbell."`
}

// FitnessRegular is a regular workout of a person: a lift, or a run whose
// name is its type (Easy run, Long run) with an optional planned distance.
type FitnessRegular struct {
	ID             int64                `json:"id" minimum:"1"`
	PersonID       int64                `json:"personId" minimum:"1"`
	Name           string               `json:"name"`
	Kind           string               `json:"kind" enum:"run,lift" tstype:"'run' | 'lift'"`
	HundredthMiles *int                 `json:"plannedHundredthMiles,omitempty" doc:"The distance planned, for a run."`
	Lifts          []FitnessRegularLift `json:"lifts" doc:"The exercises of a lift, in order. Empty for a run."`
}

// FitnessRegulars is the regular workouts a reader may see, a person's
// each in the order they were made.
type FitnessRegulars struct {
	Regulars []FitnessRegular `json:"regulars"`
	IsKept   bool             `json:"isKept"`
}

// FitnessRegularInput makes a regular workout for a person. A run has a name
// and may have a planned distance and no lifts; a lift has at least one
// exercise and no distance. The name is cleaned and is the person's own: no
// two of a person's are named alike, whatever the case.
type FitnessRegularInput struct {
	PersonID       int64                `json:"personId" minimum:"1"`
	Name           string               `json:"name" minLength:"1" maxLength:"40"`
	Kind           string               `json:"kind" enum:"run,lift" tstype:"'run' | 'lift'"`
	HundredthMiles int                  `json:"plannedHundredthMiles,omitempty" minimum:"0" maximum:"10000"`
	Lifts          []FitnessRegularLift `json:"lifts,omitempty" maxItems:"20"`
}

// FitnessRegularEdit replaces a regular workout whole. Its person and kind
// never change.
type FitnessRegularEdit struct {
	Name           string               `json:"name" minLength:"1" maxLength:"40"`
	HundredthMiles int                  `json:"plannedHundredthMiles,omitempty" minimum:"0" maximum:"10000"`
	Lifts          []FitnessRegularLift `json:"lifts,omitempty" maxItems:"20"`
}

// FitnessNextLift is one exercise of the next session, filled for a form:
// what is planned and the weight to lift.
type FitnessNextLift struct {
	Exercise    string `json:"exercise"`
	Sets        int    `json:"sets"`
	Reps        int    `json:"reps,omitempty" doc:"Reps in each set. Left out for a timed move."`
	Seconds     int    `json:"seconds,omitempty" doc:"Seconds in each set, in place of reps."`
	Tenths      int    `json:"tenths" doc:"The weight to lift: the weight last used plus the step when the last session went as planned, else the weight last used again; the regular's starting weight when the lift was never done."`
	StepTenths  int    `json:"stepTenths"`
	LastTenths  *int   `json:"lastTenths,omitempty" doc:"The heaviest weight of the last session of this lift, before the day asked for. Left out when never done."`
	LastDay     string `json:"lastDay,omitempty" doc:"YYYY-MM-DD of that session."`
	IsAsPlanned bool   `json:"isAsPlanned" doc:"Whether the last session went as planned: every planned set at its planned reps or seconds. False when never done."`
	// Warmups is how many warmup sets a session started from this regular
	// is filled with before the working sets.
	Warmups int `json:"warmups" minimum:"0" doc:"The warmup sets a session started from the regular gets before this exercise's working sets: a barbell move's ramp up to the weight to lift. 0 when none."`
}

// FitnessComing is every session a person's plan has from today through 13
// days on, in order, each filled for the form that logs it.
type FitnessComing struct {
	PersonID int64         `json:"personId"`
	Sessions []FitnessNext `json:"sessions" doc:"In order of day; today's sessions already done are left out."`
}

// FitnessNext is the next session of a kind for a person on a day, filled
// for the form that logs it.
type FitnessNext struct {
	PersonID       int64             `json:"personId" minimum:"1"`
	Day            string            `json:"day" doc:"YYYY-MM-DD."`
	Kind           string            `json:"kind" enum:"run,lift" tstype:"'run' | 'lift'"`
	IsPlanned      bool              `json:"isPlanned" doc:"Whether the person's plan has this kind on that weekday."`
	RegularID      *int64            `json:"regularId,omitempty" minimum:"1" doc:"The regular workout it fills from: the one asked for, else the one the plan names for that weekday. Left out when there is none."`
	Name           string            `json:"name,omitempty" doc:"The regular workout's name: for a run, its type. Empty when there is none."`
	HundredthMiles *int              `json:"plannedHundredthMiles,omitempty" doc:"The distance planned, for a run."`
	Lifts          []FitnessNextLift `json:"lifts" doc:"The exercises of a lift, in order. Empty for a run and when there is no regular."`
	Last           *FitnessWorkout   `json:"last,omitempty" doc:"The person's latest workout before that day: of the same regular when there is one and it has been done, else of the same kind."`
}

// FitnessNextAfterInput is a session as it is being entered, for the live
// answer of what its weights would be next time. Nothing is kept.
type FitnessNextAfterInput struct {
	PersonID  int64         `json:"personId" minimum:"1"`
	RegularID *int64        `json:"regularId,omitempty" minimum:"1" doc:"Judge against this regular workout of the person, a lift. Left out, against the first of the person's regular workouts that has each exercise."`
	Lifts     []FitnessLift `json:"lifts" maxItems:"20"`
}

// FitnessNextAfterLift is what one entered exercise would mean next time.
type FitnessNextAfterLift struct {
	Exercise    string `json:"exercise"`
	IsAsPlanned bool   `json:"isAsPlanned" doc:"Whether every planned set was done at its planned reps or seconds. False for an exercise no regular workout plans."`
	NextTenths  int    `json:"nextTenths" doc:"The weight used plus the step when as planned, else the weight used again."`
}

// FitnessNextAfter is the answer for each entered exercise, in order.
type FitnessNextAfter struct {
	Lifts []FitnessNextAfterLift `json:"lifts"`
}

// FitnessPlates is how a weight is loaded on the household's bar.
type FitnessPlates struct {
	WeightUnit    string `json:"weightUnit" enum:"lb,kg" tstype:"'lb' | 'kg'" doc:"The household's unit."`
	Tenths        int    `json:"tenths" minimum:"0" doc:"The weight asked for, in tenths of the unit."`
	BarTenth      int    `json:"barTenth" minimum:"0" doc:"What the household's bar weighs, in tenths of the unit."`
	PlatesPerSide []int  `json:"platesPerSideHundredths" maxItems:"20" doc:"What goes on each side of the bar, in hundredths of the unit, heaviest first. Empty for the bar alone, under the bar, and for a weight the household's plates cannot make exactly."`
}

// FitnessHistory is the last sessions of one exercise of one person, newest
// first, set by set.
type FitnessHistory struct {
	Exercise string                  `json:"exercise"`
	Sessions []FitnessHistorySession `json:"sessions" maxItems:"10" doc:"Newest first. Only the sets marked done are kept, so every set here was done."`
}

// FitnessHistorySession is one workout's sets of the exercise, in order.
type FitnessHistorySession struct {
	WorkoutID int64        `json:"workoutId"`
	Day       string       `json:"day" doc:"YYYY-MM-DD."`
	Sets      []FitnessSet `json:"sets"`
}

// FitnessSessionLiftInput adds an exercise to the end of a live session: so
// many sets of the same reps or seconds and weight, none done.
type FitnessSessionLiftInput struct {
	Name    string `json:"name" minLength:"1" maxLength:"40"`
	Sets    int    `json:"sets" minimum:"1" maximum:"20"`
	Reps    int    `json:"reps,omitempty" minimum:"0" maximum:"100" doc:"Reps a set. Left out for a timed move."`
	Seconds int    `json:"seconds,omitempty" minimum:"0" maximum:"3600" doc:"Seconds a set, in place of reps."`
	Tenths  int    `json:"tenths" minimum:"0" maximum:"30000" doc:"The weight in tenths of the household's unit; 0 for body weight."`
}

// FitnessExercise is an exercise a person knows, filled as a session would
// start it: the planned sets and reps, at the next weight.
type FitnessExercise struct {
	Name    string `json:"name"`
	Sets    int    `json:"sets"`
	Reps    int    `json:"reps,omitempty"`
	Seconds int    `json:"seconds,omitempty"`
	Tenths  int    `json:"tenths" doc:"The next weight, in tenths of the household's unit."`
}

// FitnessExercises is every exercise a person's regulars plan or they have
// lifted, planned ones first.
type FitnessExercises struct {
	Exercises []FitnessExercise `json:"exercises"`
}

// FitnessSessionLiftMove moves an exercise of a live session to place To,
// counted from 1; the exercises between shift over one.
type FitnessSessionLiftMove struct {
	To int `json:"to" minimum:"1" maximum:"20"`
}

// FitnessWorkoutImport is a finished workout from outside the app. A run needs
// hundredthMiles and an other session needs a title; distance is kept only for
// a run, and a lift's time is not kept.
type FitnessWorkoutImport struct {
	PersonID       int64         `json:"personId" minimum:"1"`
	Kind           string        `json:"kind" enum:"run,lift,other" tstype:"'run' | 'lift' | 'other'"`
	Start          time.Time     `json:"start" doc:"When it began. Its day in the household's zone is the day it is filed under."`
	Seconds        int           `json:"seconds" minimum:"1" maximum:"172800"`
	HundredthMiles int           `json:"hundredthMiles,omitempty" minimum:"0" maximum:"10000"`
	Title          string        `json:"title,omitempty" maxLength:"60"`
	SourceID       string        `json:"sourceId" minLength:"1" maxLength:"100" doc:"The workout's id where it came from. The same id again answers the workout already filed."`
	Lifts          []FitnessLift `json:"lifts,omitempty" maxItems:"20" doc:"The exercises of a lift, if known."`
}
