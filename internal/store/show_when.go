package store

import "encoding/json"

// What a showWhen asks of its number.
const (
	ShowOver      = "over"
	ShowUnder     = "under"
	ShowAttention = "attention"
	ShowAny       = "any"
)

// ShowWhen says a tile shows only when a number another module offers
// passes a test. The server checks who may read the number before it keeps
// one and before it sends one; the store keeps only its shape.
type ShowWhen struct {
	// Ask is the number: an output, what was picked, for whom, over which
	// window.
	Ask ShowAsk `json:"ask"`
	// Test is ShowOver, ShowUnder, ShowAttention or ShowAny.
	Test string `json:"test"`
	// ValueMilli is the line for over and under, in thousandths of the
	// output's unit; nil for the others.
	ValueMilli *int64 `json:"valueMilli,omitempty"`
	// WhileOff is WhileOffCloseUp or WhileOffReplace, as in a Schedule.
	WhileOff string `json:"whileOff"`
	// ReplaceWith is another tile on the board, set for WhileOffReplace
	// only.
	ReplaceWith string `json:"replaceWith,omitempty"`
}

// ShowAsk is the number a ShowWhen reads, as an output ask names it.
type ShowAsk struct {
	Key      string              `json:"key"`
	Picked   map[string][]string `json:"picked,omitempty"`
	PersonID int64               `json:"personId,omitempty"`
	Window   string              `json:"window,omitempty"`
}

// valid checks the test and its line: over and under need one, the others
// take none.
func (w ShowWhen) valid(id string) error {
	switch w.Test {
	case ShowOver, ShowUnder:
		if w.ValueMilli == nil {
			return badSchedule("the showWhen of %s is %s a value and does not say which", id, w.Test)
		}
	case ShowAttention, ShowAny:
		if w.ValueMilli != nil {
			return badSchedule("the showWhen of %s takes no value for %s", id, w.Test)
		}
	default:
		return badSchedule("the test of the showWhen of %s must be over, under, attention or any", id)
	}
	return nil
}

func encodeShowWhen(w *ShowWhen) ([]byte, error) {
	if w == nil {
		return nil, nil
	}
	return json.Marshal(w)
}

func decodeShowWhen(raw []byte) (*ShowWhen, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var w ShowWhen
	if err := json.Unmarshal(raw, &w); err != nil {
		return nil, err
	}
	return &w, nil
}
