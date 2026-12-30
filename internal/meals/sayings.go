package meals

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

var _ home.Sayable = (*Service)(nil)

// What a typed sentence's fields are held to: Talk's Add does not go
// through an endpoint's validation.
const (
	nameLength     = 80
	quantityLength = 20
	unitLength     = 20
	storeLength    = 40
	noteLength     = 200
)

// Sayings is the grocery Talk may add from a typed sentence. It tells what
// adding from a recipe tells.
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
	row, err := groceryRowOf(fields)
	if err != nil {
		return "", err
	}
	item, err := s.addToList(ctx, &row)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, 3)
	if item.Quantity != nil {
		parts = append(parts, *item.Quantity)
	}
	if item.Unit != "" {
		parts = append(parts, item.Unit)
	}
	return strings.Join(append(parts, item.Name), " "), nil
}

// groceryRowOf reads a list row out of text, in the list's own sentences.
func groceryRowOf(fields map[string]string) (kit.ListRow, error) {
	limits := []struct {
		what  string
		value string
		most  int
	}{
		{"name", fields["name"], nameLength},
		{"amount", fields["quantity"], quantityLength},
		{"unit", fields["unit"], unitLength},
		{"store", fields["store"], storeLength},
		{"note", fields["note"], noteLength},
	}
	row := kit.ListRow{
		Name: kit.PlainText(fields["name"]), Unit: kit.PlainText(fields["unit"]),
		Label: kit.PlainText(fields["store"]), Note: kit.PlainText(fields["note"]),
	}
	if row.Name == "" {
		return row, kit.Invalid("Give the item a name.")
	}
	for _, l := range limits {
		if utf8.RuneCountInString(l.value) > l.most {
			return row, kit.Invalid(fmt.Sprintf("Keep the %s to %d letters or fewer.", l.what, l.most))
		}
	}
	if q := strings.TrimSpace(fields["quantity"]); q != "" {
		n, err := quantity.Parse(q)
		if err != nil || n <= 0 || n > maxQuantity {
			return row, kit.Invalid("The amount must be a number above 0 with at most three decimal places.")
		}
		row.Amount = q
	}
	return row, nil
}
