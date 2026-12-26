// Command homedashboard-walk reads every GET route of a running seeded
// sample home and fails when one answers with a server error.
//
//	WALK_STATE=state.json WALK_PERSON=<name or id> WALK_PIN=<pin> homedashboard-walk [-base http://127.0.0.1:8409]
//
// WALK_STATE is a browser storage-state file (the one team preview
// --browser writes) holding an enrolled screen's sign-in. The walk makes
// one write, POST /session/pin for that parent, and after it only GETs: the
// client refuses any other method. It never signs out; the session lapses.
// Ids for paths come from the server's own list answers. It prints a status
// and a route per line and never a body, a cookie or the PIN; the last line
// counts walked, not walked and failed.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// prefix is where every JSON route lives.
const prefix = "/api/v1"

// pinPath is the one route the walk may write to.
const pinPath = prefix + "/session/pin"

func main() {
	base := flag.String("base", "http://127.0.0.1:8080", "the running server")
	flag.Parse()
	os.Exit(walk(*base))
}

// walk runs the walk and gives the exit code: 2 when it could not start,
// 1 when a route failed.
func walk(base string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	failed, err := run(ctx, os.Stdout, base, os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "homedashboard-walk:", err)
		return 2
	}
	if failed > 0 {
		return 1
	}
	return 0
}

// run signs in and walks every GET route, writing one line a route. It
// returns how many failed; an error means the walk could not start.
func run(ctx context.Context, out io.Writer, base string, env func(string) string) (int, error) {
	root, err := loopback(base)
	if err != nil {
		return 0, err
	}
	state, person, pin := env("WALK_STATE"), env("WALK_PERSON"), env("WALK_PIN")
	for _, v := range []struct{ name, value string }{{"WALK_STATE", state}, {"WALK_PERSON", person}, {"WALK_PIN", pin}} {
		if v.value == "" {
			return 0, fmt.Errorf("%s is not set", v.name)
		}
	}
	w, err := newWalker(root, state)
	if err != nil {
		return 0, err
	}
	if err := w.signIn(ctx, person, pin); err != nil {
		return 0, err
	}
	return w.walk(ctx, out)
}

// loopback parses base and refuses anything but http on this machine: the
// walk is for a sample home on the box, never a house on the network.
func loopback(base string) (*url.URL, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("base: %w", err)
	}
	if u.Scheme != "http" || u.Port() == "" || (u.Path != "" && u.Path != "/") {
		return nil, fmt.Errorf("base %q: want http://host:port", base)
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return nil, fmt.Errorf("base %q: not this machine", base)
	}
	u.Path = ""
	return u, nil
}

// guard lets through GETs and one POST to the PIN route, and nothing else.
type guard struct {
	next   http.RoundTripper
	posted bool
}

// RoundTrip refuses every request the walk has no business making.
func (g *guard) RoundTrip(req *http.Request) (*http.Response, error) {
	switch {
	case req.Method == http.MethodGet:
	case req.Method == http.MethodPost && req.URL.Path == pinPath && !g.posted:
		g.posted = true
	default:
		return nil, fmt.Errorf("walk: refused %s %s", req.Method, req.URL.Path)
	}
	return g.next.RoundTrip(req)
}

// walker is one signed-in reader of one server.
type walker struct {
	root   *url.URL
	client *http.Client
	lists  map[string]map[string]json.RawMessage
	today  time.Time
}

// stateFile is the part of a browser storage state the walk reads.
type stateFile struct {
	Cookies []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
		Path  string `json:"path"`
	} `json:"cookies"`
}

// newWalker loads the screen's cookies from the state file into a jar for
// root. Cookie values stay in the jar: no error names one.
func newWalker(root *url.URL, path string) (*walker, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the operator names the file
	if err != nil {
		return nil, fmt.Errorf("WALK_STATE: %w", err)
	}
	var st stateFile
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, errors.New("WALK_STATE: not a storage-state file")
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("cookies: %w", err)
	}
	cookies := make([]*http.Cookie, 0, len(st.Cookies))
	for _, c := range st.Cookies {
		p := c.Path
		if p == "" {
			p = "/"
		}
		//nolint:gosec // G124: a copy of the server's own cookie in this client's jar for a loopback walk; the attributes are the server's to set
		cookies = append(cookies, &http.Cookie{Name: c.Name, Value: c.Value, Path: p})
	}
	if len(cookies) == 0 {
		return nil, errors.New("WALK_STATE: no cookies")
	}
	jar.SetCookies(root, cookies)
	return &walker{
		root: root,
		client: &http.Client{
			Transport:     &guard{next: http.DefaultTransport},
			Jar:           jar,
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		lists: map[string]map[string]json.RawMessage{},
	}, nil
}

// signIn turns the screen into a parent's session with the one POST the
// walk makes. person is an id or a name from /people.
func (w *walker) signIn(ctx context.Context, person, pin string) error {
	id, err := strconv.ParseInt(person, 10, 64)
	if err != nil {
		id, err = w.personNamed(ctx, person)
		if err != nil {
			return err
		}
	}
	body, err := json.Marshal(map[string]any{"pin": pin, "personId": id, "parentOnly": true})
	if err != nil {
		return fmt.Errorf("sign in: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.root.String()+pinPath, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("sign in: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("sign in: %w", err)
	}
	drain(res)
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("sign in: answered %d", res.StatusCode)
	}
	return nil
}

// personNamed finds the id of the person with this name.
func (w *walker) personNamed(ctx context.Context, name string) (int64, error) {
	var people struct {
		People []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"people"`
	}
	if err := w.getJSON(ctx, prefix+"/people", &people); err != nil {
		return 0, err
	}
	for _, p := range people.People {
		if strings.EqualFold(p.Name, name) {
			return p.ID, nil
		}
	}
	return 0, errors.New("WALK_PERSON: no one by that name")
}

// operation is the part of an OpenAPI GET the walk reads.
type operation struct {
	Parameters []struct {
		Name     string `json:"name"`
		In       string `json:"in"`
		Required bool   `json:"required"`
	} `json:"parameters"`
}

// walk reads the server's OpenAPI document and GETs every route in it.
func (w *walker) walk(ctx context.Context, out io.Writer) (int, error) {
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := w.getJSON(ctx, prefix+"/openapi.json", &doc); err != nil {
		return 0, err
	}
	routes := make([]string, 0, len(doc.Paths))
	for route, ops := range doc.Paths {
		if _, ok := ops["get"]; ok {
			routes = append(routes, route)
		}
	}
	slices.Sort(routes)
	if len(routes) == 0 {
		return 0, errors.New("openapi: no GET routes")
	}
	walked, skipped, failed := 0, 0, 0
	for _, route := range routes {
		var op operation
		if err := json.Unmarshal(doc.Paths[route]["get"], &op); err != nil {
			return 0, fmt.Errorf("openapi %s: %w", route, err)
		}
		target, ok := w.fill(ctx, route, op)
		if !ok {
			skipped++
			_, _ = fmt.Fprintf(out, "not walked %s\n", route)
			continue
		}
		walked++
		status, err := w.status(ctx, target)
		switch {
		case err != nil:
			failed++
			_, _ = fmt.Fprintf(out, "ERR %s\n", route)
		case status >= 500:
			failed++
			_, _ = fmt.Fprintf(out, "%d %s FAILED\n", status, route)
		default:
			_, _ = fmt.Fprintf(out, "%d %s\n", status, route)
		}
	}
	_, _ = fmt.Fprintf(out, "walked %d, not walked %d, failed %d\n", walked, skipped, failed)
	return failed, nil
}

// param is one {name} in a route's path.
var param = regexp.MustCompile(`\{([^}]+)\}`)

// fill builds the URL for route: every path and required query parameter
// from sources, and an optional query parameter that has a source. false
// means a parameter has no source or no value.
func (w *walker) fill(ctx context.Context, route string, op operation) (string, bool) {
	ok := true
	path := param.ReplaceAllStringFunc(route, func(m string) string {
		v, found := w.value(ctx, route, m[1:len(m)-1])
		ok = ok && found
		return url.PathEscape(v)
	})
	q := url.Values{}
	for _, p := range op.Parameters {
		_, named := sources[route+" "+p.Name]
		if p.In != "query" || !p.Required && !named {
			continue
		}
		v, found := w.value(ctx, route, p.Name)
		ok = ok && found
		q.Set(p.Name, v)
	}
	if !ok {
		return "", false
	}
	target := w.root.String() + prefix + path
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	return target, true
}

// value finds one parameter's value from its source.
func (w *walker) value(ctx context.Context, route, name string) (string, bool) {
	s, ok := sources[route+" "+name]
	if !ok {
		return "", false
	}
	switch {
	case s.fixed != "":
		return s.fixed, true
	case s.days != nil:
		return w.date(ctx).AddDate(0, 0, *s.days).Format(time.DateOnly), true
	}
	return w.pick(ctx, s)
}

// pick reads s.list (once) and takes s.field of the first row in s.array
// that matches s.where.
func (w *walker) pick(ctx context.Context, s source) (string, bool) {
	answer, ok := w.lists[s.list]
	if !ok {
		answer = map[string]json.RawMessage{}
		if err := w.getJSON(ctx, prefix+s.list, &answer); err != nil {
			answer = nil
		}
		w.lists[s.list] = answer
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(answer[s.array], &rows); err != nil {
		return "", false
	}
	for _, r := range rows {
		if s.where != "" && plain(r[s.where]) != s.is {
			continue
		}
		if v := plain(r[s.field]); v != "" {
			return v, true
		}
	}
	return "", false
}

// plain is a JSON string without its quotes, or a number as written.
func plain(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	if len(raw) > 0 && raw[0] != '"' && raw[0] != '[' && raw[0] != '{' && string(raw) != "null" {
		return string(raw)
	}
	return ""
}

// date is the server's day, from the Date header of a read, so a range
// starts where the seed's rows are.
func (w *walker) date(ctx context.Context) time.Time {
	if !w.today.IsZero() {
		return w.today
	}
	w.today = time.Now().UTC()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.root.String()+prefix+"/health", http.NoBody)
	if err != nil {
		return w.today
	}
	if res, err := w.client.Do(req); err == nil {
		drain(res)
		if t, err := http.ParseTime(res.Header.Get("Date")); err == nil {
			w.today = t
		}
	}
	return w.today
}

// status GETs target and returns the status, without reading the body: a
// stream (GET /events) answers its headers and is closed.
func (w *walker) status(ctx context.Context, target string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return 0, fmt.Errorf("walk: %w", err)
	}
	res, err := w.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("walk: %w", err)
	}
	_ = res.Body.Close()
	return res.StatusCode, nil
}

// getJSON GETs path and decodes a 200 answer into v.
func (w *walker) getJSON(ctx context.Context, path string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.root.String()+path, http.NoBody)
	if err != nil {
		return fmt.Errorf("get %s: %w", path, err)
	}
	res, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: %w", path, err)
	}
	defer drain(res)
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("get %s: answered %d", path, res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(v); err != nil {
		return fmt.Errorf("get %s: %w", path, err)
	}
	return nil
}

// drain reads what is left of a short answer and closes it.
func drain(res *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	_ = res.Body.Close()
}

// source is where one parameter's value comes from: a fixed value, a day
// counted from the server's today, or a field of the first matching row
// of a list the server answers.
type source struct {
	list, array, field string
	where, is          string
	fixed              string
	days               *int
}

// day is a source counted in days from the server's today.
func day(n int) source { return source{days: &n} }

// fixed is a source that is always value.
func fixed(value string) source { return source{fixed: value} }

// from is a source that reads field of the first row of list's array.
func from(list, array, field string) source { return source{list: list, array: array, field: field} }

// kid is the first child's id.
var kid = source{list: "/people", array: "people", field: "id", where: "role", is: "kid"}

// lifter is a person with a workout.
var lifter = from("/fitness/workouts", "workouts", "personId")

// sources names, by "route parameter", where each value comes from. The
// keys and fields that are fixed are the integrations' own keys; a route
// with a parameter missing here is printed as not walked.
var sources = map[string]source{
	"/boards/{key} key":                                from("/made-boards", "boards", "key"),
	"/calendar/events/{id} id":                         from("/calendar/events", "events", "entryId"),
	"/fitness/coming personId":                         lifter,
	"/fitness/history personId":                        lifter,
	"/fitness/history exercise":                        from("/fitness/strength", "lifts", "lift"),
	"/fitness/next personId":                           lifter,
	"/fitness/next kind":                               fixed("lift"),
	"/fitness/plates tenths":                           fixed("1350"),
	"/fitness/workouts/{id} id":                        from("/fitness/workouts", "workouts", "id"),
	"/goal-containers/{id} id":                         from("/goal-containers", "containers", "id"),
	"/goal-containers/{id}/entries id":                 from("/goal-containers", "containers", "id"),
	"/goal-series ids":                                 from("/goals", "goals", "seriesId"),
	"/goal-series/{id} id":                             from("/goals", "goals", "seriesId"),
	"/goal-skips goalId":                               from("/goals", "goals", "id"),
	"/goal-types/{key}/fields/{field}/choices key":     fixed("money.balance"),
	"/goal-types/{key}/fields/{field}/choices field":   fixed("account"),
	"/goals/{id} id":                                   from("/goals", "goals", "id"),
	"/goals/{id}/entries id":                           from("/goals", "goals", "id"),
	"/house/cameras/{id}/snapshot id":                  from("/house/things", "cameras", "id"),
	"/idle/photos/{id}/image id":                       from("/idle/photos", "photos", "id"),
	"/integrations/immich/albums/{id}/preview id":      from("/integrations/immich/albums", "albums", "id"),
	"/integrations/{key}/authorize/callback key":       fixed("google_calendar"),
	"/integrations/{key}/fields/{field}/choices key":   fixed("seerr"),
	"/integrations/{key}/fields/{field}/choices field": fixed("request_user_id"),
	"/integrations/{key}/holds/{id} key":               fixed("ynab"),
	"/integrations/{key}/holds/{id} id":                fixed("months"),
	"/log personId":                                    kid,
	"/money/kid personId":                              kid,
	"/today/day personId":                              kid,
	"/meals/plan from":                                 day(0),
	"/meals/plan to":                                   day(13),
	"/meals/recipes/{id} id":                           from("/meals/recipes", "recipes", "id"),
	"/meals/recipes/{id}/image id":                     from("/meals/recipes", "recipes", "id"),
	"/modules/{id}/settings id":                        fixed("money"),
	"/movies/films/{id} id":                            from("/movies/films", "films", "id"),
	"/movies/films/{id}/poster id":                     from("/movies/films", "films", "id"),
}
