package voice

import (
	"reflect"
	"slices"
	"testing"
)

var wrenAndAlex = []person{{ID: 2, Name: "Wren"}, {ID: 3, Name: "Alex"}}

// Sentences the grammar places, and what it makes of each: a new row is a new
// sentence.
func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, say string
		speaker   int64
		want      []string // "kind|summary"
		unclear   int
	}{
		{"one grocery", "add milk to the grocery list", 2, []string{"grocery|Add milk to the groceries"}, 0},
		{"a list of groceries", "add milk, eggs and bread to the shopping list", 2, []string{
			"grocery|Add milk to the groceries", "grocery|Add eggs to the groceries", "grocery|Add bread to the groceries",
		}, 0},
		{"an amount", "we need 2 lb chicken thighs", 2, []string{"grocery|Add 2 lb chicken thighs to the groceries"}, 0},
		{"a number with no unit", "buy 6 apples", 2, []string{"grocery|Add 6 apples to the groceries"}, 0},
		{"a to-do for someone", "remind Wren to feed the dog", 3, []string{"todo|Feed the dog for Wren"}, 0},
		{"a to-do for me", "remind me to call the dentist", 2, []string{"todo|Call the dentist for you"}, 0},
		{"has to", "Alex has to take out the trash", 2, []string{"todo|Take out the trash for Alex"}, 0},
		{"several at once", "add milk and eggs to the grocery list, and Wren has to feed the dog, then remind me to pay the water bill", 3, []string{
			"grocery|Add milk to the groceries", "grocery|Add eggs to the groceries", "todo|Feed the dog for Wren", "todo|Pay the water bill for you",
		}, 0},
		{"a comma in a list is not a new request", "we need milk, eggs, bread", 2, []string{
			"grocery|Add milk to the groceries", "grocery|Add eggs to the groceries", "grocery|Add bread to the groceries",
		}, 0},
		{"me at a bare wall is unclear", "remind me to call the dentist", 0, nil, 1},
		{"someone not in the family is unclear", "remind Gus to feed the dog", 2, nil, 1},
		{"a sentence it does not know", "what is the weather", 2, nil, 1},
		{"a tail it does not know spoils its clause, and is said back", "add milk to the grocery list and the sky is blue", 2, nil, 1},
		{"nothing said", "   ", 2, nil, 0},
		{"a bare list", "milk and eggs", 2, []string{"grocery|Add milk to the groceries", "grocery|Add eggs to the groceries"}, 0},
		{"a longer bare list", "milk, eggs and bread", 2, []string{
			"grocery|Add milk to the groceries", "grocery|Add eggs to the groceries", "grocery|Add bread to the groceries",
		}, 0},
		{"a bare list beside a to-do", "milk and eggs, and Wren has to feed the dog", 3, []string{
			"grocery|Add milk to the groceries", "grocery|Add eggs to the groceries", "todo|Feed the dog for Wren",
		}, 0},
		{"an amount in a bare list", "2 apples and bread", 2, []string{"grocery|Add 2 apples to the groceries", "grocery|Add bread to the groceries"}, 0},
		{"a question is not a list", "what is the weather", 2, nil, 1},
		{"a task is not a list", "call grandma", 2, nil, 1},
		{"a sentence is not a list", "the dog needs a walk later today", 2, nil, 1},
		{"a long thing is not plain", "milk and eggs and bread and cheese and ham and the other thing from the shop", 2, nil, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			items, unclear := parse(tc.say, tc.speaker, wrenAndAlex)
			var got []string
			for _, it := range items {
				got = append(got, it.Kind+"|"+it.Summary)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("items %q, want %q", got, tc.want)
			}
			if len(unclear) != tc.unclear {
				t.Errorf("unclear %q, want %d", unclear, tc.unclear)
			}
		})
	}
}

// The fields are the endpoint's own, as text.
func TestParseFields(t *testing.T) {
	t.Parallel()
	items, _ := parse("we need 2 lb chicken thighs and remind Wren to feed the dog", 3, wrenAndAlex)
	if len(items) != 2 {
		t.Fatalf("items: %+v", items)
	}
	if want := map[string]string{"name": "chicken thighs", "quantity": "2", "unit": "lb"}; !reflect.DeepEqual(items[0].Fields, want) {
		t.Errorf("grocery fields %v", items[0].Fields)
	}
	if want := map[string]string{"title": "Feed the dog", "personId": "2"}; !reflect.DeepEqual(items[1].Fields, want) {
		t.Errorf("to-do fields %v", items[1].Fields)
	}
}

// More than twelve things is one refusal, not twelve, said or bare.
func TestParseTooMany(t *testing.T) {
	t.Parallel()
	for _, say := range []string{
		"add a, b, c, d, e, f, g, h, i, j, k, l, m to the grocery list",
		"milk, eggs, bread, rice, tea, jam, ham, figs, oats, corn, peas, kale, beef",
	} {
		items, unclear := parse(say, 2, wrenAndAlex)
		if items != nil || len(unclear) != 1 || unclear[0] != "That was a lot. Say it in two goes." {
			t.Errorf("%q: %v %q", say, items, unclear)
		}
	}
}

// A bare list is a guess, offered with its tick off; what is said plainly is
// sure, including beside a guess.
func TestParseSaysWhatItIsSureOf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, say string
		want      []bool
	}{
		{"a bare list is a guess", "milk and eggs", []bool{true, true}},
		{"said plainly is sure", "add milk and eggs to the groceries", []bool{false, false}},
		{"a to-do is sure", "Wren has to feed the dog", []bool{false}},
		{"a guess beside a sure to-do", "milk and eggs, and Wren has to feed the dog", []bool{true, true, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			items, _ := parse(tc.say, 2, wrenAndAlex)
			var got []bool
			for _, it := range items {
				got = append(got, it.IsGuess)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("guesses %v, want %v", got, tc.want)
			}
		})
	}
}
