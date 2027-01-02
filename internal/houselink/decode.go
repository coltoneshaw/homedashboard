package houselink

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Decode reads one frame that came the given way. It refuses, with a
// *RefusalError, anything that is not the protocol: bad JSON, more than one
// value, a key twice, nesting deeper than MaxNesting, an unknown type, a
// message going the wrong way, an unknown field or one of the wrong type,
// and any message its rules refuse. Most refusals close with 4006; too many
// things or areas, or too big a picture, close with 4004.
//
// Decode does not apply the read limits: the reader does that before the
// frame is whole.
func Decode(frame []byte, from Direction) (Message, error) {
	if r := scan(frame); r != nil {
		return nil, r
	}
	var head struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(frame, &head); err != nil || head.Type == nil {
		return nil, notProtocol("A message needs a type.")
	}
	newMessage, ok := blank[*head.Type]
	if !ok {
		return nil, notProtocol("The message type is unknown.")
	}
	m := newMessage()
	if m.Direction() != from {
		return nil, notProtocol("That message does not go this way.")
	}
	dec := json.NewDecoder(bytes.NewReader(frame))
	dec.DisallowUnknownFields()
	if err := dec.Decode(m); err != nil {
		return nil, notProtocol("A field is unknown or of the wrong type.")
	}
	if r := m.check(); r != nil {
		return nil, r
	}
	return m, nil
}

// Encode checks a message and writes it, with its type word.
func Encode(m Message) ([]byte, error) {
	m.stamp(m.MessageType())
	if r := m.check(); r != nil {
		return nil, r
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("houselink: encode %s: %w", m.MessageType(), err)
	}
	return b, nil
}

// level is one object or array being scanned.
type level struct {
	object  bool
	wantKey bool
	keys    map[string]bool
}

// scan walks the frame's tokens: one JSON object, nothing after it, no key
// twice in an object, and no deeper than MaxNesting.
func scan(frame []byte) *RefusalError {
	dec := json.NewDecoder(bytes.NewReader(frame))
	dec.UseNumber()
	var stack []*level
	started := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return notProtocol("The message is not JSON.")
		}
		if started && len(stack) == 0 {
			return notProtocol("A frame holds one message.")
		}
		if !started {
			if d, ok := tok.(json.Delim); !ok || d != '{' {
				return notProtocol("A message is a JSON object.")
			}
			started = true
		}
		if d, ok := tok.(json.Delim); ok && (d == '}' || d == ']') {
			stack = stack[:len(stack)-1]
			valueDone(stack)
			continue
		}
		if n := len(stack); n > 0 && stack[n-1].object && stack[n-1].wantKey {
			key, _ := tok.(string)
			if stack[n-1].keys[key] {
				return notProtocol("A key is sent twice.")
			}
			stack[n-1].keys[key] = true
			stack[n-1].wantKey = false
			continue
		}
		if d, ok := tok.(json.Delim); ok {
			if len(stack) >= MaxNesting {
				return notProtocol("The message nests too deep.")
			}
			stack = append(stack, &level{object: d == '{', wantKey: d == '{', keys: map[string]bool{}})
			continue
		}
		valueDone(stack)
	}
	if !started || len(stack) != 0 {
		return notProtocol("The message is not JSON.")
	}
	return nil
}

// valueDone marks a value ended: in an object, a key comes next.
func valueDone(stack []*level) {
	if n := len(stack); n > 0 && stack[n-1].object {
		stack[n-1].wantKey = true
	}
}
