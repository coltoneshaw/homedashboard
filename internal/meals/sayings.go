package meals

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

var _ home.Sayable = (*Service)(nil)

// What the add endpoint's schema holds a body to, which a typed sentence is
// held to as well: Talk's Add does not go through the endpoint's validation.
const (
	nameLength     = 80
	quantityLength = 20
	unitLength     = 20
	storeLength    = 40
	noteLength     = 200
)

// Sayings is the grocery Talk may add from a typed sentence. It tells what the
// add endpoint tells, and Add does what the endpoint does.
func (s *Service) Sayings() []home.Saying {
	return []home.Saying{{
		Kind:   "grocery",
		Event:  eventGroceryAdded,
		Topics: []string{ID, kit.ListsTopic, "today"},
		Add:    s.say,
	}}
}

// say adds a grocery from text fields: name, quantity, unit, store and note.
// It answers the item as the list now shows it: "2 lb Chicken thighs".
func (s *Service) say(ctx context.Context, fields map[string]string) (string, error) {
	body, err := groceryBodyOf(fields)
	if err != nil {
		return "", err
	}
	out, err := s.addToList(ctx, &body)
	if err != nil {
		return "", err
	}
	item := out.Body
	parts := make([]string, 0, 3)
	if item.Quantity != nil {
		parts = append(parts, *item.Quantity)
	}
	if item.Unit != "" {
		parts = append(parts, item.Unit)
	}
	return strings.Join(append(parts, item.Name), " "), nil
}

// groceryBodyOf reads the endpoint's body out of text, refusing what the
// endpoint's schema refuses.
func groceryBodyOf(fields map[string]string) (wire.AddMealGrocery, error) {
	b := wire.AddMealGrocery{
		Name: fields["name"], Unit: fields["unit"], Store: fields["store"], Note: fields["note"],
	}
	if strings.TrimSpace(b.Name) == "" {
		return b, kit.Invalid("Give the item a name.")
	}
	if quantity := fields["quantity"]; quantity != "" {
		b.Quantity = &quantity
	}
	limits := []struct {
		what  string
		value string
		most  int
	}{
		{"name", b.Name, nameLength},
		{"amount", fields["quantity"], quantityLength},
		{"unit", b.Unit, unitLength},
		{"store", b.Store, storeLength},
		{"note", b.Note, noteLength},
	}
	for _, l := range limits {
		if utf8.RuneCountInString(l.value) > l.most {
			return b, kit.Invalid(fmt.Sprintf("Keep the %s to %d letters or fewer.", l.what, l.most))
		}
	}
	return b, nil
}
