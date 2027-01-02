package modules

// ownNames are the widgets whose tiles are not named by the widget: a board
// holds as many as a parent likes, or each is named by what it shows. A test
// holds the list equal to the manifests through docs/catalogue.json.
var ownNames = map[string]bool{
	"chores.person":     true,
	"goals.goal":        true,
	"goals.record":      true,
	"goals.history":     true,
	"goals.pace":        true,
	"goals.people":      true,
	"goals.steps":       true,
	"goals.about":       true,
	"fitness.done":      true,
	"fitness.week":      true,
	"fitness.log":       true,
	"fitness.lifts":     true,
	"fitness.next":      true,
	"fitness.lift":      true,
	"me.person":         true,
	"basics.note":       true,
	"basics.countdown":  true,
	"basics.number":     true,
	"basics.progress":   true,
	"basics.daySquares": true,
	"lists.list":        true,
	"house.vacuum":      true,
	"money.linked":      true,
}

// PlacedOnce is whether widget goes on a board once, its tile named by the
// widget's own id. A widget no module lists is not known to.
func (r *Registry) PlacedOnce(widget string) bool {
	_, listed := r.widgets[widget]
	return listed && !ownNames[widget]
}
