package house

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// The Home Assistant REST API (https://developers.home-assistant.io/docs/api/rest/),
// all under {address}/api:
//
//	GET  /config                        proves the token; the house's own settings
//	GET  /states                        every Entity, with its attributes
//	POST /template                      the areas, by one template
//	POST /services/{domain}/{service}   a change
//
// The token goes in the Authorization header and nowhere else.

// hub is Home Assistant as the module needs it. It is the one place that
// knows the REST API, so a different way in (the websocket, another
// controller) is a different hub.
type hub struct {
	conn *outside.Conn
	root string
}

// newHub makes a hub from a connection, refusing an address that is not a
// plain http or https one.
func newHub(conn *outside.Conn) (hub, error) {
	raw := strings.TrimRight(strings.TrimSpace(conn.Setting("address")), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return hub{}, fmt.Errorf("house: the home assistant address is not an http or https address: %w", outside.ErrNotConfigured)
	}
	return hub{conn: conn, root: raw}, nil
}

// Entity is one thing Home Assistant knows, as the module reads it and as
// the stand-in (internal/mock/homeassistant) says it.
type Entity struct {
	ID    string `json:"entity_id"`
	State string `json:"state"`
	Attrs Attrs  `json:"attributes"`
}

// Attrs is what the module reads of an Entity's attributes. Home Assistant
// sends whatever its integrations put there, so each one is read on its own:
// a number that comes as a word, or a text that comes as a number, is left
// out rather than failing the whole Entity.
type Attrs struct {
	Name        string   `json:"friendly_name"`
	Target      *float64 `json:"temperature"`
	MinutesLeft *float64 `json:"minutes_left"`
	MinTemp     *float64 `json:"min_temp"`
	MaxTemp     *float64 `json:"max_temp"`
	Current     *float64 `json:"current_temperature"`
	Volume      *float64 `json:"volume_level"`
	Title       string   `json:"media_title"`
	Artist      string   `json:"media_artist"`
	DeviceClass string   `json:"device_class"`
	Battery     *float64 `json:"battery_level"`
	Unit        string   `json:"unit_of_measurement"`
	// Features is the entity's supported_features, a sum of flags.
	Features int64 `json:"supported_features"`
}

// UnmarshalJSON reads attributes one by one and keeps only those of the
// type the module reads. Attributes that are not an object are an error, so
// the Entity is skipped.
func (a *Attrs) UnmarshalJSON(raw []byte) error {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return fmt.Errorf("house: attributes: %w", err)
	}
	*a = Attrs{
		Name: text(all["friendly_name"]), Title: text(all["media_title"]), Artist: text(all["media_artist"]),
		DeviceClass: text(all["device_class"]), Unit: text(all["unit_of_measurement"]),
		Target: number(all["temperature"]), MinutesLeft: number(all["minutes_left"]),
		MinTemp: number(all["min_temp"]), MaxTemp: number(all["max_temp"]), Current: number(all["current_temperature"]),
		Volume: number(all["volume_level"]), Battery: number(all["battery_level"]),
	}
	if f := number(all["supported_features"]); f != nil && *f >= 0 && *f <= 1<<53 && *f == math.Trunc(*f) {
		a.Features = int64(*f)
	}
	return nil
}

// text is a JSON string, or "" for anything else.
func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// number is a JSON number, or a string that holds one, as some integrations
// send; nil for anything else or for a number that is not finite.
func number(raw json.RawMessage) *float64 {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var f float64
	if json.Unmarshal(raw, &f) != nil {
		s := text(raw)
		if s == "" {
			return nil
		}
		var err error
		if f, err = strconv.ParseFloat(strings.TrimSpace(s), 64); err != nil {
			return nil
		}
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return &f
}

// call is a request to Home Assistant with the token. Redirects stay on the
// host the parent typed, since the token is sent in a header that a redirect
// carries.
func (h hub) call(method, path string, body any) outside.Call {
	token := h.conn.Secret("TOKEN")
	return outside.Call{
		Method:   method,
		URL:      h.root + "/api" + path,
		Bearer:   token,
		Body:     body,
		Redact:   []outside.Secret{token},
		SameHost: true,
	}
}

// ping asks whether the token is good.
func (h hub) ping(ctx context.Context) error {
	var answer struct {
		Version string `json:"version"`
	}
	if err := h.conn.JSON(ctx, h.call(http.MethodGet, "/config", nil), &answer); err != nil {
		return fmt.Errorf("house: ask home assistant: %w", refused(err))
	}
	return nil
}

// states is every Entity Home Assistant has, and how many it sent that
// could not be read. The answer may be many megabytes in a large house, so
// it is asked for as a large one. Each Entity is read on its own: one that
// cannot be read is skipped, never named.
func (h hub) states(ctx context.Context) ([]Entity, int, error) {
	var raw []json.RawMessage
	call := h.call(http.MethodGet, "/states", nil)
	call.Large = true
	if err := h.conn.JSON(ctx, call, &raw); err != nil {
		return nil, 0, fmt.Errorf("house: read states: %w", refused(err))
	}
	all, skipped := readStates(raw)
	return all, skipped, nil
}

// readStates reads each Entity of a states answer on its own, and counts
// the ones it could not read.
func readStates(raw []json.RawMessage) (all []Entity, skipped int) {
	all = make([]Entity, 0, len(raw))
	for _, one := range raw {
		var e Entity
		if err := json.Unmarshal(one, &e); err != nil || e.ID == "" {
			skipped++
			continue
		}
		all = append(all, e)
	}
	return all, skipped
}

// namesTemplate is the one template that names the area of each light,
// speaker, switch and sensor, the battery of each vacuum that keeps it on a sensor of its
// device (a sensor whose device_class is battery), as newer vacuums do, and
// every area of the house by its id, lights or none.
const namesTemplate = `{% set ns = namespace(a={}, b={}, r={}) %}` +
	`{% for s in states.light | list + states.media_player | list + states.switch | list + states.input_boolean | list + states.sensor | list + states.binary_sensor | list %}{% set ns.a = dict(ns.a, **{s.entity_id: area_name(s.entity_id)}) %}{% endfor %}` +
	`{% for v in states.vacuum %}{% set d = device_id(v.entity_id) %}{% if d %}{% for e in device_entities(d) %}` +
	`{% if e.startswith('sensor.') and is_state_attr(e, 'device_class', 'battery') and v.entity_id not in ns.b %}` +
	`{% set ns.b = dict(ns.b, **{v.entity_id: states(e)}) %}{% endif %}{% endfor %}{% endif %}{% endfor %}` +
	`{% for r in areas() %}{% set ns.r = dict(ns.r, **{r: area_name(r)}) %}{% endfor %}` +
	`{{ {'areas': ns.a, 'batteries': ns.b, 'rooms': ns.r} | tojson }}`

// names is what the one template says: the area of each light, speaker,
// switch and sensor that has one, and the battery sensor's state of each vacuum that has one,
// both by Entity id, and the name of every area by its id.
type names struct {
	areas     map[string]string
	batteries map[string]string
	rooms     map[string]string
}

// names asks Home Assistant's template for the areas and the batteries.
func (h hub) names(ctx context.Context) (names, error) {
	var said struct {
		Areas     map[string]*string `json:"areas"`
		Batteries map[string]*string `json:"batteries"`
		Rooms     map[string]*string `json:"rooms"`
	}
	call := h.call(http.MethodPost, "/template", map[string]string{"template": namesTemplate})
	if err := h.conn.JSON(ctx, call, &said); err != nil {
		return names{}, fmt.Errorf("house: read areas: %w", refused(err))
	}
	return names{areas: filled(said.Areas), batteries: filled(said.Batteries), rooms: filled(said.Rooms)}, nil
}

// filled drops what is empty or null.
func filled(in map[string]*string) map[string]string {
	out := make(map[string]string, len(in))
	for id, v := range in {
		if v != nil && strings.TrimSpace(*v) != "" {
			out[id] = *v
		}
	}
	return out
}

// do runs one service: light.turn_on, lock.unlock, climate.set_temperature.
func (h hub) do(ctx context.Context, domain, service string, data map[string]any) error {
	// What it says it changed is not read: one odd Entity in it must not
	// turn a change that took into a failure.
	var changed json.RawMessage
	if err := h.conn.JSON(ctx, h.call(http.MethodPost, "/services/"+domain+"/"+service, data), &changed); err != nil {
		return fmt.Errorf("house: %s.%s: %w", domain, service, refused(err))
	}
	return nil
}

// refused says a token Home Assistant turned away, in the words Admin has
// for a connection that has to be made again.
func refused(err error) error {
	if errors.Is(err, outside.ErrRefused) {
		return fmt.Errorf("%w: %w", err, outside.ErrRevoked)
	}
	return err
}
