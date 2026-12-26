package voice

import (
	"context"
	_ "embed" // the reader's instruction and grammar are files, locked by a test
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// ReadKey is the reading service's integration key.
const ReadKey = "read"

const (
	// ReadDefaultAddress is where the compose profile `read` answers.
	ReadDefaultAddress = "http://read:8080"
	// ReadStandInAddress is the address the reading stand-in takes over.
	ReadStandInAddress = "http://read.stand-in"

	// readFor is how long the reader has to answer one sentence.
	readFor = 20 * time.Second
	// readMost is the largest answer the reader may send, in bytes.
	readMost = 16 << 10
	// readTokens is the longest answer the reader may write, in tokens.
	readTokens = 160
	// primeFor is how long the re-prime after an answer may hold the
	// reading slot. It takes about half a second.
	primeFor = 2 * time.Second

	// The longest value of each field the reader may fill, in characters.
	maxName     = 80
	maxQuantity = 20
	maxUnit     = 20
	maxTitle    = 120

	placedRules  = "rules"
	placedReader = "reader"

	typeReaderDown    = "voice_reader_down"
	typeReaderSlow    = "voice_reader_slow"
	typeReaderCut     = "voice_reader_cut"
	typeNotUnderstood = "voice_not_understood"

	sayReaderDown    = "Talk cannot read right now."
	sayReaderSlow    = "That took too long. Try again."
	sayReaderCut     = "That was too much at once. Say it in a shorter go."
	sayNotUnderstood = "That was not understood."

	speakerWord = "speaker"
	// peopleLine and peopleRule are the parts of the instruction and the
	// grammar that name the family; they are written for four people and
	// rendered for the family there is.
	peopleLine = "People: P1, P2, P3, P4."
	peopleRule = `person ::= "\"speaker\"" | "\"P1\"" | "\"P2\"" | "\"P3\"" | "\"P4\""`
)

var (
	//go:embed reader/instruction.txt
	instruction string
	//go:embed reader/grammar.gbnf
	grammarText string

	// placeholder is a word the reader could take for a person it was given.
	placeholder = regexp.MustCompile(`(?i)\bP\d+\b`)
	extraSpace  = regexp.MustCompile(`\s+`)
	notWord     = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// ReadStandIn is how the platform reroutes the reading service to its
// stand-in (internal/mock/read). It has no secret.
var ReadStandIn = home.StandIn{
	Key: ReadKey, Name: "Reading", Made: "words", Variable: "MOCK_READ_URL",
	Routes: []home.StandInRoute{{From: ReadStandInAddress}},
}

// readIntegration is the reader Talk sends a sentence to. It is in-house:
// the platform dials it only on this network, through no proxy.
func (s *Service) readIntegration() home.Integration {
	address := home.Field{
		Key: "address", Label: "Reading service address", Required: true, Address: true,
		Help: "Where the reading service answers. The compose profile `read` answers at " + ReadDefaultAddress + ". Until it is set, Talk places a sentence by its own rules. It must be on this network. Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(ReadStandInAddress) {
		address.Default = ReadStandInAddress
	}
	return home.Integration{
		Key:     ReadKey,
		Name:    "Reading",
		Detail:  "Reads a sentence said to Talk as things to add. It runs in the house; nothing is sent out, and the sentence is kept nowhere.",
		Fields:  []home.Field{address},
		StandIn: &ReadStandIn,
		InHouse: true,
		Check:   s.ping,
		Sync:    &home.Sync{Every: pingEvery, RetryAfter: pingRetry, Run: s.pingSync},
	}
}

// render writes the instruction and the grammar for this family: one
// placeholder for each person, in the family's order.
func render(family []person) (sys, grammar string) {
	names := make([]string, 0, len(family))
	rule := make([]string, 0, 1+len(family))
	rule = append(rule, `"\"`+speakerWord+`\""`)
	for i := range family {
		p := "P" + strconv.Itoa(i+1)
		names = append(names, p)
		rule = append(rule, `"\"`+p+`\""`)
	}
	line := "People: none."
	if len(names) > 0 {
		line = "People: " + strings.Join(names, ", ") + "."
	}
	sys = strings.Replace(strings.TrimSpace(instruction), peopleLine, line, 1)
	grammar = strings.Replace(strings.TrimRight(grammarText, "\n"), peopleRule, "person ::= "+strings.Join(rule, " | "), 1)
	return sys, grammar
}

// swap takes out any word that looks like a placeholder, then puts one in
// place of each family name: the longest name first, whole words only,
// any case, a possessive kept. It says whether anything was taken out.
func swap(text string, family []person) (string, bool) {
	stripped := placeholder.MatchString(text)
	text = placeholder.ReplaceAllString(text, " ")
	order := make([]int, 0, len(family))
	for i := range family {
		if strings.TrimSpace(family[i].Name) != "" {
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool {
		return len([]rune(family[order[a]].Name)) > len([]rune(family[order[b]].Name))
	})
	for _, i := range order {
		name := regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}_])` + regexp.QuoteMeta(strings.TrimSpace(family[i].Name)) + `($|[^\p{L}\p{N}_])`)
		p := "P" + strconv.Itoa(i+1)
		// Twice: a match takes the space after it, so a name said twice in a
		// row is caught on the second pass.
		for range 2 {
			text = name.ReplaceAllString(text, "${1}"+p+"${2}")
		}
	}
	return strings.TrimSpace(extraSpace.ReplaceAllString(text, " ")), stripped
}

// unswap puts the family's names back in place of their placeholders.
func unswap(s string, family []person) string {
	return placeholder.ReplaceAllStringFunc(s, func(p string) string {
		if n, err := strconv.Atoi(p[1:]); err == nil && n >= 1 && n <= len(family) {
			return family[n-1].Name
		}
		return p
	})
}

type readMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// readBody is what the reader is sent: an OpenAI-shaped chat completion
// with llama.cpp's own fields: the grammar the answer must follow, and the
// instruction kept in slot 0's cache.
type readBody struct {
	Messages    []readMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
	Stop        []string      `json:"stop,omitempty"`
	Grammar     string        `json:"grammar,omitempty"`
	CachePrompt bool          `json:"cache_prompt"`
	Slot        int           `json:"id_slot"`
}

type readReply struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// read places a sentence with the reader. It holds the reading slot for the
// call and the re-prime after it, so one sentence is read at a time. The
// re-prime runs after the answer goes back to the screen.
func (s *Service) read(ctx context.Context, conn *outside.Conn, p auth.Principal, text string, family []person) ([]item, []string, error) {
	if integ, ok := kit.IntegrationOf(s.deps, ReadKey); !ok || !integ.InHouse {
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "voice: the read integration is not in-house")
		return nil, nil, kit.Unavailable(typeReaderDown, sayReaderDown, errors.New("voice: read: not in-house"))
	}
	s.stopWarming()
	select {
	case s.reading <- struct{}{}:
	default:
		return nil, nil, kit.TryLaterAs(typeBusy, sayBusy, 3*time.Second)
	}
	sys, grammar := render(family)
	said, stripped := swap(text, family)
	content, answered, err := s.ask(ctx, conn, sys, grammar, said)
	if answered {
		// The request is answered before the prime ends, so the prime keeps
		// the request's values but not its end, under a deadline of its own
		// (as kit's OAuth rescue does).
		primeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.primeFor)
		go func() {
			defer func() { <-s.reading }()
			defer cancel()
			s.prime(primeCtx, conn, sys, s.primeFor)
		}()
	} else {
		<-s.reading
	}
	if err != nil {
		return nil, nil, err
	}
	items, unclear, err := placeRead(content, text, p.PersonID, family, stripped)
	if err != nil {
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "voice: the reader's answer was cut", "kind", "schema", "length", len(content))
		return nil, nil, err
	}
	if len(items) == 0 && len(unclear) == 0 {
		return nil, nil, kit.InvalidAs(typeNotUnderstood, sayNotUnderstood)
	}
	return items, unclear, nil
}

// ask sends one sentence and gives back what the reader wrote. answered
// says whether the reader answered at all, so its cache is worth priming.
func (s *Service) ask(ctx context.Context, conn *outside.Conn, sys, grammar, said string) (content string, answered bool, err error) {
	body, err := json.Marshal(readBody{
		Messages:    []readMessage{{Role: "system", Content: sys}, {Role: "user", Content: said}},
		MaxTokens:   readTokens,
		Stop:        []string{"\n\n\n"},
		Grammar:     grammar,
		CachePrompt: true,
	})
	if err != nil {
		return "", false, fmt.Errorf("voice: read: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, s.readFor)
	defer cancel()
	raw, err := conn.Bytes(callCtx, outside.Call{
		Method: http.MethodPost, URL: conn.Setting("address") + "/v1/chat/completions",
		Raw: body, ContentType: "application/json", NoNote: true, Most: readMost, Timeout: s.readFor,
	})
	if err != nil {
		return "", false, s.readRefusal(ctx, callCtx, err)
	}
	var reply readReply
	if err := json.Unmarshal(raw, &reply); err != nil || len(reply.Choices) == 0 {
		return "", true, s.cut(ctx, "reply", len(raw))
	}
	choice := reply.Choices[0]
	if choice.FinishReason == "length" {
		return "", true, s.cut(ctx, "length", len(choice.Message.Content))
	}
	return choice.Message.Content, true, nil
}

// prime sends the instruction alone, one token long, so the reader keeps it
// cached for the next sentence, and says whether it did. ctx carries its
// deadline and limit is how long the call itself may take. It is not retried
// here, and a failure only makes the next sentence slower; it logs no words.
func (s *Service) prime(ctx context.Context, conn *outside.Conn, sys string, limit time.Duration) bool {
	body, err := json.Marshal(readBody{
		Messages:    []readMessage{{Role: "system", Content: sys}, {Role: "user", Content: "ok"}},
		MaxTokens:   1,
		CachePrompt: true,
	})
	if err != nil {
		return false
	}
	if _, err := conn.Bytes(ctx, outside.Call{
		Method: http.MethodPost, URL: conn.Setting("address") + "/v1/chat/completions",
		Raw: body, ContentType: "application/json", NoNote: true, Most: readMost, Timeout: limit,
	}); err != nil {
		kit.Log(ctx, s.deps.Log).DebugContext(ctx, "voice: the reader was not primed")
		return false
	}
	return true
}

func (s *Service) cut(ctx context.Context, kind string, length int) error {
	kit.Log(ctx, s.deps.Log).WarnContext(ctx, "voice: the reader's answer was cut", "kind", kind, "length", length)
	return kit.Unavailable(typeReaderCut, sayReaderCut, errors.New("voice: read: the answer was cut"))
}

// readRefusal turns a failed call into the sentence a screen may show.
// Nothing the reader said, the sentence or its address is logged or sent.
func (s *Service) readRefusal(ctx, callCtx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "voice: the reader was too slow")
		return kit.Unavailable(typeReaderSlow, sayReaderSlow, err)
	}
	if errors.Is(err, outside.ErrRefused) || errors.Is(err, outside.ErrRevoked) || errors.Is(err, outside.ErrUnreachable) {
		why := "no answer"
		if status := outside.StatusOf(err); status != 0 {
			why = "status " + strconv.Itoa(status)
		}
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "voice: the reader did not read", "why", why)
		return kit.Unavailable(typeReaderDown, sayReaderDown, err)
	}
	return fmt.Errorf("voice: read: %w", err)
}

type readGrocery struct {
	Name     string
	Quantity *float64
	Unit     *string
}

type readTodo struct {
	Title  string
	Person string
	When   *string
}

var errCut = kit.Unavailable(typeReaderCut, sayReaderCut, errors.New("voice: read: the answer does not fit the grammar"))

// placeRead checks what the reader wrote against the grammar and against
// what was said, and turns it into things to add. The answer is
// {"i":[...]} with each thing a list: ["g", name, quantity?, unit?] or
// ["t", title, person, when?]; or {"r":"refuse"} or {"r":"not_understood"}.
// A field the reader made up is dropped and its thing offered unticked; a
// person it was not given sends the thing back as unclear. An answer that
// breaks the grammar is cut.
func placeRead(content, text string, speaker int64, family []person, stripped bool) ([]item, []string, error) {
	var ans struct {
		Items  []json.RawMessage `json:"i"`
		Result *string           `json:"r"`
	}
	if err := strict(content, &ans); err != nil || (ans.Items == nil) == (ans.Result == nil) {
		return nil, nil, errCut
	}
	if ans.Result != nil {
		if *ans.Result == "refuse" || *ans.Result == "not_understood" {
			return nil, nil, kit.InvalidAs(typeNotUnderstood, sayNotUnderstood)
		}
		return nil, nil, errCut
	}
	if len(ans.Items) > maxItems {
		ans.Items = ans.Items[:maxItems]
	}
	h := spokenOf(text)
	var items []item
	var unclear []string
	for _, raw := range ans.Items {
		var parts []json.RawMessage
		if err := strict(string(raw), &parts); err != nil || len(parts) < 2 {
			return nil, nil, errCut
		}
		var kind string
		if err := json.Unmarshal(parts[0], &kind); err != nil {
			return nil, nil, errCut
		}
		var (
			it  item
			say string
			ok  bool
		)
		switch kind {
		case "g":
			g, err := compactGrocery(parts[1:])
			if err != nil {
				return nil, nil, err
			}
			it, say, ok = h.grocery(g, family, stripped)
		case "t":
			t, err := compactTodo(parts[1:])
			if err != nil {
				return nil, nil, err
			}
			it, say, ok = readTodoItem(t, speaker, family, stripped)
		default:
			return nil, nil, errCut
		}
		if ok {
			items = append(items, it)
		} else if say != "" {
			unclear = append(unclear, say)
		}
	}
	return items, unclear, nil
}

// compactGrocery reads a grocery's name, quantity and unit.
func compactGrocery(parts []json.RawMessage) (readGrocery, error) {
	var g readGrocery
	if len(parts) > 3 || json.Unmarshal(parts[0], &g.Name) != nil {
		return g, errCut
	}
	if len(parts) > 1 {
		var q float64
		if json.Unmarshal(parts[1], &q) != nil {
			return g, errCut
		}
		g.Quantity = &q
	}
	if len(parts) > 2 {
		var u string
		if json.Unmarshal(parts[2], &u) != nil {
			return g, errCut
		}
		g.Unit = &u
	}
	return g, nil
}

// compactTodo reads a to-do's title, person and when.
func compactTodo(parts []json.RawMessage) (readTodo, error) {
	var t readTodo
	if len(parts) < 2 || len(parts) > 3 || json.Unmarshal(parts[0], &t.Title) != nil || json.Unmarshal(parts[1], &t.Person) != nil {
		return t, errCut
	}
	if len(parts) > 2 {
		var w string
		if json.Unmarshal(parts[2], &w) != nil {
			return t, errCut
		}
		t.When = &w
	}
	return t, nil
}

// strict decodes one JSON value that may carry no field it does not name.
func strict(s string, out any) error {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("voice: read: %w", err)
	}
	if dec.More() {
		return errors.New("voice: read: more than one value")
	}
	return nil
}

// spoken is the sentence as it was said, for checking what the reader wrote
// against: its lowered text, its words and the numbers it says.
type spoken struct {
	lowered string
	words   map[string]bool
	numbers map[int]bool
}

var (
	ones = map[string]int{
		"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
		"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
		"seventeen": 17, "eighteen": 18, "nineteen": 19, "dozen": 12, "couple": 2, "pair": 2,
	}
	tens = map[string]int{
		"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
	}
)

func spokenOf(text string) spoken {
	h := spoken{lowered: strings.ToLower(text), words: map[string]bool{}, numbers: map[int]bool{}}
	words := notWord.Split(h.lowered, -1)
	for i, w := range words {
		h.words[w] = true
		if n, ok := ones[w]; ok && n != 1 {
			h.numbers[n] = true
		}
		if n, ok := tens[w]; ok {
			h.numbers[n] = true
			if i+1 < len(words) {
				if m, ok := ones[words[i+1]]; ok && m >= 1 && m <= 9 && words[i+1] != "dozen" {
					h.numbers[n+m] = true
				}
			}
		}
		if w == "half" && i+2 < len(words) && words[i+1] == "a" && words[i+2] == "dozen" {
			h.numbers[6] = true
		}
	}
	return h
}

// says tells whether the sentence said this quantity, in digits or words.
// One counts only as "one", "a" or "an", or the digit.
func (h spoken) says(q float64) bool {
	digits := strconv.FormatFloat(q, 'f', -1, 64)
	if regexp.MustCompile(`(^|[^0-9.])` + regexp.QuoteMeta(digits) + `($|[^0-9]|\.($|[^0-9]))`).MatchString(h.lowered) {
		return true
	}
	if q != math.Trunc(q) {
		return false
	}
	if q == 1 {
		return h.words["one"] || h.words["a"] || h.words["an"]
	}
	return h.numbers[int(q)]
}

// unit gives the unit the reader wrote, in the form the sentence said it,
// when one of its forms is a whole word of the sentence. There is no list
// of units: "jar", "loaf" or "bunch" is kept when said, and any unit not
// said is dropped. A unit of more than one word is dropped.
func (h spoken) unit(u string) (string, bool) {
	word := strings.ToLower(strings.TrimSpace(u))
	if word == "" || notWord.MatchString(word) {
		return "", false
	}
	for _, form := range forms(word) {
		if h.words[form] {
			return form, true
		}
	}
	return "", false
}

// forms gives a word and its likely singular and plural spellings:
// jar and jars, box and boxes, berry and berries, loaf and loaves.
func forms(w string) []string {
	out := []string{w, w + "s", w + "es"}
	if s, ok := strings.CutSuffix(w, "ies"); ok {
		out = append(out, s+"y")
	}
	if s, ok := strings.CutSuffix(w, "ves"); ok {
		out = append(out, s+"f", s+"fe")
	}
	if s, ok := strings.CutSuffix(w, "es"); ok {
		out = append(out, s)
	}
	if s, ok := strings.CutSuffix(w, "s"); ok {
		out = append(out, s)
	}
	if s, ok := strings.CutSuffix(w, "y"); ok {
		out = append(out, s+"ies")
	}
	if s, ok := strings.CutSuffix(w, "fe"); ok {
		out = append(out, s+"ves")
	} else if s, ok := strings.CutSuffix(w, "f"); ok {
		out = append(out, s+"ves")
	}
	return out
}

// grocery checks one grocery. A quantity or unit that was not said is
// dropped and the thing offered unticked; a name with a placeholder in it
// is said back as unclear.
func (h spoken) grocery(g readGrocery, family []person, stripped bool) (item, string, bool) {
	name := kit.PlainTextMax(g.Name, maxName)
	if name == "" {
		return item{}, "", false
	}
	if placeholder.MatchString(name) {
		return item{}, clipped(unswap(name, family)), false
	}
	fields := map[string]string{"name": name}
	summary := name
	if g.Quantity != nil || g.Unit != nil {
		qty, unit, ok := h.amount(g.Quantity, g.Unit)
		if !ok {
			stripped = true
		}
		if qty != "" {
			fields["quantity"] = qty
			summary = qty + " " + name
			if unit != "" {
				fields["unit"] = unit
				summary = qty + " " + unit + " " + name
			}
		}
	}
	return item{
		Kind: kindGrocery, Fields: fields, Summary: "Add " + summary + " to the groceries", IsGuess: stripped,
	}, "", true
}

// amount checks a quantity and its unit against the sentence. ok is false
// when anything the reader wrote was dropped.
func (h spoken) amount(quantity *float64, unit *string) (qty, unitOut string, kept bool) {
	if quantity == nil {
		return "", "", false
	}
	q := math.Round(*quantity*1000) / 1000
	if math.IsNaN(q) || math.IsInf(q, 0) || q < 0 || !h.says(q) {
		return "", "", false
	}
	qty = kit.PlainTextMax(strconv.FormatFloat(q, 'f', -1, 64), maxQuantity)
	if unit == nil {
		return qty, "", true
	}
	u, ok := h.unit(*unit)
	if !ok {
		return qty, "", false
	}
	return qty, kit.PlainTextMax(u, maxUnit), true
}

// readTodoItem checks one to-do: its person must be the speaker or a
// placeholder for someone in this family, and its title names nobody
// the reader was not given.
func readTodoItem(t readTodo, speaker int64, family []person, stripped bool) (item, string, bool) {
	title := kit.PlainTextMax(t.Title, maxTitle)
	if title == "" {
		return item{}, "", false
	}
	back := clipped(unswap(title, family))
	if placeholder.MatchString(title) {
		return item{}, back, false
	}
	var id int64
	switch {
	case t.Person == speakerWord:
		id = speaker
	case placeholder.MatchString(t.Person) && placeholder.FindString(t.Person) == t.Person:
		if n, err := strconv.Atoi(t.Person[1:]); err == nil && n >= 1 && n <= len(family) {
			id = family[n-1].ID
		}
	}
	if id == 0 {
		return item{}, back, false
	}
	title = upperFirst(title)
	whom := "for you"
	if id != speaker {
		whom = "for " + nameOf(id, family)
	}
	return item{
		Kind:    kindTodo,
		Fields:  map[string]string{"title": title, "personId": strconv.FormatInt(id, 10)},
		Summary: title + " " + whom,
		IsGuess: stripped,
	}, "", true
}
