package home

import (
	"fmt"
	"regexp"
	"strings"
)

// ListField is a field a row of a list may carry beside its name.
type ListField string

// The fields a list row may carry.
const (
	// ListNote is a line of words under the name.
	ListNote ListField = "note"
	// ListAmount is an amount with a unit: "2 kg".
	ListAmount ListField = "amount"
	// ListLabel is a short word the rows are grouped by; the kind names it
	// (LabelName), such as "Store".
	ListLabel ListField = "label"
	// ListDay is a day.
	ListDay ListField = "day"
	// ListPerson is someone in the family the row is for.
	ListPerson ListField = "person"
	// ListPrice is a price in whole cents. A kind that merges rows never
	// offers it: two rows made one would have no one price.
	ListPrice ListField = "price"
)

// ListFields is every field, in the order a screen shows them.
var ListFields = []ListField{ListNote, ListAmount, ListLabel, ListDay, ListPerson, ListPrice}

// ListKind is a kind of list a module offers: what its rows may carry and
// how it behaves. A list is made as one kind and keeps it. Read and write
// lists only through kit.Lists (docs/lists.md).
type ListKind struct {
	// Key is "<module id>.<name>", such as "meals.groceries". A list keeps
	// it, so it never changes.
	Key string
	// Module is the module that declared it; the registry fills it in, and
	// it is "" for the platform's own kinds.
	Module string
	// Label is what a parent picks when making a list: "Shopping".
	Label string
	// Fields are the fields a row MAY carry. A list of the kind uses some
	// or all of them, never another.
	Fields []ListField
	// LabelName is what the label field is called on a screen: "Store".
	// Needed when Fields has ListLabel.
	LabelName string
	// Merges lets a list of the kind add an amount to the open row of the
	// same name and unit instead of a second row. A list merges exactly
	// when its kind does and it uses amount. A module's kind that merges
	// never offers price, and a list that merges never uses it.
	Merges bool
	// Cap is the most open rows a list of the kind holds.
	Cap int
	// Ticks says rows may be ticked off. A kind that does not tick only
	// adds and removes.
	Ticks bool
	// TidyAfterDays is how long a ticked row stays; 0 keeps it until a
	// parent clears it.
	TidyAfterDays int
	// Open says a list of the kind with no rule of its own is seen by
	// whoever may see what it is in, as a module's page is, until a parent
	// closes it in Admin. A list Make keeps always has a rule, so this
	// matters for a list its module keeps, such as the grocery list.
	Open bool
	// ModuleManaged says a list of the kind is its module's to manage: it
	// is made, put away and brought back only in a write of that module
	// (kit.Lists MakeTx, ArchiveTx, BringBackTx), and Archive from the
	// platform's routes refuses it, a parent included.
	ModuleManaged bool
	// StaysHeld says a list of the kind stays with the thing it is held
	// under (MakeList.Under): it is read and changed only from its
	// holder's screen, so it is never among the household's lists: not in
	// GET /lists, a list tile or its picker, nor Today. Needs
	// ModuleManaged. A project's lists do not stay held and show
	// everywhere a list does.
	StaysHeld bool
	// Single says the kind has one open list at most: the list is made
	// is_single, and the schema refuses a second open one of the kind.
	Single bool
	// Topics are more topics every write to a list of the kind tells,
	// beside lists, the list's own and the module's: the grocery list
	// tells today, whose tile shows what is still to buy.
	Topics []string
}

// Allows says whether a row of the kind may carry a field.
func (k *ListKind) Allows(f ListField) bool {
	for _, have := range k.Fields {
		if have == f {
			return true
		}
	}
	return false
}

// Lister is a service that offers kinds of list. A module that is off
// offers none: the kit hides its lists.
type Lister interface {
	ListKinds() []ListKind
}

// PlatformListModule is the topic and the prefix of the platform's own
// kinds. No module may take it as its id.
const PlatformListModule = "lists"

// PlatformListKinds are the platform's own kinds, declared by no module and
// never off. A parent makes a list of lists.made from POST /lists and picks
// its fields; it merges exactly when it uses amount.
var PlatformListKinds = []ListKind{
	{
		Key: PlatformMadeKind, Label: "List", Fields: []ListField{ListNote, ListAmount, ListLabel, ListDay, ListPerson, ListPrice},
		LabelName: "Store", Merges: true, Cap: 200, Ticks: true, TidyAfterDays: 14,
	},
}

// PlatformMadeKind is the kind of every list a parent makes from POST /lists.
const PlatformMadeKind = "lists.made"

// listKindKey is a kind's key, the pattern lists.kind holds in the schema.
var listKindKey = regexp.MustCompile(`^[a-z][a-z0-9]{0,29}\.[a-z][a-zA-Z0-9]{0,39}$`)

// MaxListCap is the most open rows any kind may hold.
const MaxListCap = 500

// ValidListKind says what is wrong with a kind a module declared, or "".
func ValidListKind(module string, k *ListKind) string {
	switch {
	case module == PlatformListModule:
		return fmt.Sprintf("%q is the platform's own: no module may take it", module)
	case !listKindKey.MatchString(k.Key):
		return fmt.Sprintf("key %q is not module.name", k.Key)
	case !strings.HasPrefix(k.Key, module+"."):
		return fmt.Sprintf("key %q does not start with %q", k.Key, module+".")
	}
	if k.Merges && k.Allows(ListPrice) {
		return fmt.Sprintf("kind %q merges and has a price", k.Key)
	}
	if k.StaysHeld && !k.ModuleManaged {
		return fmt.Sprintf("kind %q stays held but is not module managed", k.Key)
	}
	return validListKindBody(k)
}

func validListKindBody(k *ListKind) string {
	switch {
	case strings.TrimSpace(k.Label) == "":
		return fmt.Sprintf("kind %q has no label", k.Key)
	case k.Cap < 1 || k.Cap > MaxListCap:
		return fmt.Sprintf("kind %q has a cap of %d, not 1 to %d", k.Key, k.Cap, MaxListCap)
	case k.TidyAfterDays < 0:
		return fmt.Sprintf("kind %q tidies after %d days", k.Key, k.TidyAfterDays)
	case k.Allows(ListLabel) != (strings.TrimSpace(k.LabelName) != ""):
		return fmt.Sprintf("kind %q names its label without one, or has one without a name", k.Key)
	case k.Merges && !k.Allows(ListAmount):
		return fmt.Sprintf("kind %q merges without an amount", k.Key)
	}
	seen := map[ListField]bool{}
	for _, f := range k.Fields {
		known := false
		for _, g := range ListFields {
			known = known || f == g
		}
		if !known || seen[f] {
			return fmt.Sprintf("kind %q has field %q twice or unknown", k.Key, f)
		}
		seen[f] = true
	}
	return ""
}

// ValidListKinds refuses two kinds with one key, a platform kind among
// them included.
func ValidListKinds(kinds []ListKind) error {
	seen := map[string]bool{}
	for i := range PlatformListKinds {
		if why := validListKindBody(&PlatformListKinds[i]); why != "" {
			return fmt.Errorf("home: platform list %s", why)
		}
		seen[PlatformListKinds[i].Key] = true
	}
	for i := range kinds {
		if seen[kinds[i].Key] {
			return fmt.Errorf("home: list kind %q is declared twice", kinds[i].Key)
		}
		seen[kinds[i].Key] = true
	}
	return nil
}
