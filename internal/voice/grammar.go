package voice

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// person is a family member the grammar may name.
type person struct {
	ID   int64
	Name string
}

// item is one thing a sentence asked for: the kind of thing, the endpoint's
// own fields for it, and a sentence the sheet shows before anyone confirms.
type item struct {
	Kind    string
	Fields  map[string]string
	Summary string
	// IsGuess is true for what the grammar only supposes: a bare list, or a
	// person matched by sound. It is offered with its tick off.
	IsGuess bool
	// Guessed is the person a heard word was taken to mean when it was not
	// exactly a family name.
	Guessed *guess
}

// guess is a heard word and the family member it sounds like.
type guess struct {
	Heard, Name string
}

// maxItems is the most things one sentence may add.
const maxItems = 12

const (
	kindGrocery = "grocery"
	kindTodo    = "todo"
)

// The words the grammar knows. It is deliberately small: a sentence it cannot
// place is said back as not understood, never guessed.
var (
	groceryList = regexp.MustCompile(`(?i)^(?:please\s+)?(?:add|put)\s+(.+?)\s+(?:to|on|onto)\s+(?:the\s+|our\s+|my\s+)?(?:grocery|groceries|shopping)(?:\s+list)?$`)
	groceryNeed = regexp.MustCompile(`(?i)^(?:please\s+)?(?:we\s+need|we\s+are\s+out\s+of|we're\s+out\s+of|we\s+ran\s+out\s+of|buy|pick\s+up)\s+(.+)$`)
	remind      = regexp.MustCompile(`(?i)^(?:please\s+)?remind\s+(\S+)\s+to\s+(.+)$`)
	hasTo       = regexp.MustCompile(`(?i)^(\S+)\s+(?:has\s+to|have\s+to|needs\s+to|need\s+to|must|should)\s+(.+)$`)
	quantity    = regexp.MustCompile(`^(\d+(?:\.\d{1,3})?)\s*(lbs?|pounds?|oz|ounces?|cups?|dozen|gallons?|bags?|boxes|box|cans?|bottles?|jars?|packs?|loaves|loaf)?\s+(?:of\s+)?(.+)$`)
	boundary    = regexp.MustCompile(`(?i)[;.]|,|\band\b|\bthen\b|\balso\b`)
	filler      = regexp.MustCompile(`(?i)^(?:and|then|also|please)\s+`)
	article     = regexp.MustCompile(`(?i)^(?:some|a|an|the|more)\s+`)
	unitWords   = map[string]string{
		"lb": "lb", "lbs": "lb", "pound": "lb", "pounds": "lb", "oz": "oz", "ounce": "oz", "ounces": "oz",
		"cup": "cup", "cups": "cup", "dozen": "dozen", "gallon": "gallon", "gallons": "gallon",
		"bag": "bag", "bags": "bag", "box": "box", "boxes": "box", "can": "can", "cans": "can",
		"bottle": "bottle", "bottles": "bottle", "jar": "jar", "jars": "jar", "pack": "pack", "packs": "pack",
		"loaf": "loaf", "loaves": "loaf",
	}
)

// parse turns what was typed into things to add. speaker is the person who
// typed, zero at a bare wall; family are the people the sentence may name.
// What it could not place comes back as unclear, in the person's own words
// cut short, never as an error: the sentence is a person's, and an error is
// logged.
func parse(text string, speaker int64, family []person) (items []item, unclear []string) {
	for _, clause := range clauses(text, family) {
		got, ok := place(clause, speaker, family)
		if !ok {
			unclear = append(unclear, clipped(clause))
			continue
		}
		items = append(items, got...)
	}
	if len(items) > maxItems {
		return nil, []string{"That was a lot. Say it in two goes."}
	}
	return items, unclear
}

// clauses cuts a sentence where a new request begins: at a stop, a comma, an
// "and" or a "then" that is followed by one. "milk and eggs" stays one clause
// (one list of groceries); "milk and Wren has to feed the dog" is two.
func clauses(text string, family []person) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	last := 0
	for _, at := range boundary.FindAllStringIndex(text, -1) {
		rest := strings.TrimSpace(text[at[1]:])
		rest = filler.ReplaceAllString(rest, "")
		if !begins(rest, family) {
			continue
		}
		out = append(out, strings.TrimSpace(text[last:at[0]]))
		last = at[1]
	}
	out = append(out, strings.TrimSpace(text[last:]))
	cleaned := out[:0]
	for _, c := range out {
		c = strings.TrimRight(strings.TrimSpace(filler.ReplaceAllString(c, "")), ".,;!?")
		if c != "" {
			cleaned = append(cleaned, c)
		}
	}
	return cleaned
}

// begins says whether a clause starts with one of the shapes the grammar
// knows.
func begins(s string, family []person) bool {
	if groceryList.MatchString(s) || groceryNeed.MatchString(s) && !strings.HasPrefix(strings.ToLower(s), "we need to ") {
		return true
	}
	if m := remind.FindStringSubmatch(s); m != nil {
		return true
	}
	if m := hasTo.FindStringSubmatch(s); m != nil {
		_, _, named := who(m[1], 1, family)
		return named || strings.EqualFold(m[1], "i")
	}
	return strings.HasPrefix(strings.ToLower(s), "add ") || strings.HasPrefix(strings.ToLower(s), "remind ")
}

// place makes the things one clause asks for, or says it cannot.
func place(clause string, speaker int64, family []person) ([]item, bool) {
	if m := groceryList.FindStringSubmatch(clause); m != nil {
		return groceries(m[1])
	}
	lower := strings.ToLower(clause)
	if m := groceryNeed.FindStringSubmatch(clause); m != nil && !strings.HasPrefix(lower, "we need to ") {
		return groceries(m[1])
	}
	if m := remind.FindStringSubmatch(clause); m != nil {
		return todo(m[1], m[2], speaker, family)
	}
	if m := hasTo.FindStringSubmatch(clause); m != nil {
		return todo(m[1], m[2], speaker, family)
	}
	if isPlainList(clause) {
		got, ok := groceries(clause)
		for i := range got {
			got[i].IsGuess = true
		}
		return got, ok
	}
	return nil, false
}

// plainThing is one thing in a bare list: an optional amount, then one to
// three plain words and nothing else.
var plainThing = regexp.MustCompile(`^(?:\d+(?:\.\d{1,3})?\s*)?[A-Za-z][A-Za-z'-]*(?:\s+[A-Za-z][A-Za-z'-]*){0,2}$`)

// notThings are the words that start a question or a task, so a clause
// that begins with one is not a list of things to buy.
var notThings = map[string]bool{
	"what": true, "who": true, "whom": true, "when": true, "where": true, "why": true, "how": true, "which": true,
	"is": true, "are": true, "was": true, "were": true, "do": true, "does": true, "did": true, "can": true, "could": true,
	"will": true, "would": true, "should": true, "may": true, "might": true, "please": true,
	"call": true, "take": true, "get": true, "make": true, "clean": true, "pay": true, "wash": true, "feed": true,
	"fix": true, "send": true, "book": true, "plan": true, "put": true, "walk": true, "check": true, "ask": true,
	"tell": true, "bring": true, "find": true, "go": true, "set": true, "turn": true, "read": true, "write": true,
	"cook": true, "drive": true, "buy": true, "add": true, "remind": true, "remember": true, "help": true, "give": true,
	"open": true, "close": true, "water": true, "empty": true, "vacuum": true, "sweep": true, "mop": true,
	"schedule": true, "cancel": true, "pick": true, "play": true, "text": true, "email": true, "visit": true,
	"i": true, "we": true, "you": true, "it": true, "this": true, "that": true, "there": true, "my": true, "our": true,
}

// isPlainList says whether a clause with no shape of its own is a short list
// of plain things, "milk and eggs" or "milk, eggs and bread": each one to three
// plain words, none starting a question or a task. Anything else stays
// unplaced and is said back as not understood.
func isPlainList(clause string) bool {
	parts := regexp.MustCompile(`(?i)\s*(?:,|\band\b)\s*`).Split(clause, -1)
	things := 0
	for _, part := range parts {
		part = strings.TrimSpace(article.ReplaceAllString(strings.TrimSpace(part), ""))
		if part == "" {
			continue
		}
		if !plainThing.MatchString(part) || notThings[strings.ToLower(strings.Fields(part)[0])] {
			return false
		}
		things++
	}
	return things > 0
}

// groceries makes one item for each thing in a list: "milk, eggs and 2 lb
// chicken".
func groceries(list string) ([]item, bool) {
	var out []item
	for _, part := range regexp.MustCompile(`(?i)\s*(?:,|\band\b)\s*`).Split(list, -1) {
		part = strings.TrimSpace(article.ReplaceAllString(strings.TrimSpace(part), ""))
		if part == "" {
			continue
		}
		fields := map[string]string{"name": part}
		summary := part
		if m := quantity.FindStringSubmatch(part); m != nil {
			fields = map[string]string{"name": m[3], "quantity": m[1]}
			summary = m[1]
			if u, ok := unitWords[strings.ToLower(m[2])]; ok {
				fields["unit"] = u
				summary += " " + u
			}
			summary += " " + m[3]
		}
		out = append(out, item{Kind: kindGrocery, Fields: fields, Summary: "Add " + summary + " to the groceries"})
	}
	return out, len(out) > 0
}

// todo makes one to-do for the person named, or the speaker for "me" and "I".
func todo(subject, what string, speaker int64, family []person) ([]item, bool) {
	id, heard, ok := who(subject, speaker, family)
	if !ok {
		return nil, false
	}
	title := strings.TrimSpace(what)
	if title == "" {
		return nil, false
	}
	title = upperFirst(title)
	whom := "for you"
	if id != speaker {
		whom = "for " + nameOf(id, family)
	}
	it := item{
		Kind:    kindTodo,
		Fields:  map[string]string{"title": title, "personId": strconv.FormatInt(id, 10)},
		Summary: title + " " + whom,
	}
	if heard != nil {
		it.IsGuess, it.Guessed = true, heard
	}
	return []item{it}, true
}

// who finds the person a word names: "me" and "I" are the speaker (nobody at
// a bare wall), a name is a family member, and a word that only sounds like
// one family member is them as a guess. It runs only where the grammar has
// already placed a person, so a word inside a grocery never becomes one.
func who(word string, speaker int64, family []person) (int64, *guess, bool) {
	switch strings.ToLower(word) {
	case "me", "i", "myself":
		return speaker, nil, speaker != 0
	}
	for _, p := range family {
		if strings.EqualFold(p.Name, word) {
			return p.ID, nil, true
		}
	}
	if p, ok := soundsLike(word, family); ok {
		return p.ID, &guess{Heard: word, Name: p.Name}, true
	}
	return 0, nil, false
}

func nameOf(id int64, family []person) string {
	for _, p := range family {
		if p.ID == id {
			return p.Name
		}
	}
	return ""
}

func upperFirst(s string) string {
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// clipped is a part of the sentence the grammar could not place, short enough
// to show and nothing more.
func clipped(s string) string {
	r := []rune(s)
	if len(r) > 60 {
		return string(r[:60]) + "..."
	}
	return s
}
