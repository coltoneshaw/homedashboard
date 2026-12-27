package wire

// OutputList is the answer of GET /outputs: the outputs this reader may
// pick for a tile, each with its fields' choices already cut down to what
// this reader may see.
type OutputList struct {
	Outputs []Output `json:"outputs"`
}

// Output is one number a module gives that a tile can follow, as the
// picker shows it.
type Output struct {
	// Key names it for good: "<module id>.<name>". A tile keeps it.
	Key string `json:"key"`
	// Module is the id of the module that gives it.
	Module string `json:"module"`
	Label  string `json:"label"`
	Blurb  string `json:"blurb"`
	// Kind is what it is. A number is the only kind so far.
	Kind string `json:"kind" enum:"number" tstype:"'number'"`
	// For says whose numbers it has: the household's (one number, nobody's),
	// each person's, or both.
	For []string `json:"for" enum:"household,people" tstype:"('household' | 'people')[]"`
	// IsParentsOnly is true when only a parent may read it. Only a parent is
	// sent one.
	IsParentsOnly bool `json:"isParentsOnly"`
	// Fields are what is picked when a tile follows it.
	Fields []OutputField `json:"fields"`
	Unit   GoalUnit      `json:"unit"`
	// Shape is total (adds up over a window) or level (stands at a value).
	Shape string `json:"shape" enum:"total,level" tstype:"'total' | 'level'"`
	// Windows are the windows a tile may pick: today, this week, this month
	// or this year for a total, none for a level, which reads as it stands.
	Windows []string `json:"windows" enum:"today,week,month,year" tstype:"('today' | 'week' | 'month' | 'year')[]"`
}

// OutputField is one thing a reader picks for a tile that follows an output.
type OutputField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Help  string `json:"help"`
	// Kind is one of a list, several of a list, or a switch.
	Kind       string `json:"kind" enum:"one,many,switch" tstype:"'one' | 'many' | 'switch'"`
	IsRequired bool   `json:"isRequired"`
	// Choices are what this reader may pick; empty for a switch.
	Choices []GoalChoice `json:"choices"`
}
