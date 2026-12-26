package voice_test

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	readmock "github.com/coltoneshaw/homedashboard/internal/mock/read"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/voice"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// reading is a house with Talk on and the reader behind it.
type reading struct {
	env  *apitest.Env
	mock *readmock.Mock
	logs *apitest.LogBuffer
	svc  *voice.Service
}

type readOptions struct {
	noAddress  bool
	notInHouse bool
	readFor    time.Duration
	primeFor   time.Duration
	primeWait  time.Duration
}

func reader(t *testing.T, o readOptions) reading {
	t.Helper()
	mock := readmock.NewMock()
	service := httptest.NewServer(mock)
	t.Cleanup(service.Close)
	logs := &apitest.LogBuffer{}
	var svc *voice.Service
	env := moduletest.New(t, apitest.WithLog(slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))),
		apitest.WithModules(func(deps home.Deps) []modules.Module {
			s := voice.New(deps.For(voice.ID))
			svc = s
			if o.readFor > 0 {
				s.SetReadFor(o.readFor)
			}
			if o.primeFor > 0 {
				s.SetPrimeFor(o.primeFor)
			}
			if o.primeWait > 0 {
				s.SetPrimeWait(o.primeWait)
			}
			var talk any = s
			if o.notInHouse {
				talk = notInHouse{s}
			}
			return []modules.Module{
				{ID: "meals", Name: "Meals", About: "m", Services: []any{stand{"grocery", "meals.grocery.added"}}},
				{ID: "me", Name: "People", About: "p", Core: true, Services: []any{stand{"todo", "tasks.added"}}},
				{ID: voice.ID, Name: "Talk", About: "t", StartsOff: true, Services: []any{talk}},
			}
		}))
	admin := env.AsParentWithPIN(t)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/modules/voice", map[string]bool{"isEnabled": true}), http.StatusOK)
	if !o.noAddress {
		apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/integrations/"+voice.ReadKey,
			wire.IntegrationInput{Settings: map[string]string{"address": service.URL}}), http.StatusOK)
	}
	return reading{env: env, mock: mock, logs: logs, svc: svc}
}

const (
	instructionSum = "4905cb1321dc19be4daea9877ce4d9316d4c10bb1738db4f2aaf975498fce011"
	grammarSum     = "f6962af8782a686e9bca7beaa9895f2ce92997dedc0e12772e8852a0e0bfd6c8"
)

func readerFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, name := range []string{"instruction.txt", "grammar.gbnf", "model.txt"} {
		raw, err := os.ReadFile("reader/" + name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(raw)
	}
	return files
}

// waitFor waits up to five seconds for ok.
func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("waited five seconds")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// hearWhenFree waits until no sentence or prime holds the reading slot,
// then hears once.
func (r reading) hearWhenFree(t *testing.T, as *apitest.Client, said string) *http.Response {
	t.Helper()
	waitFor(t, func() bool { return !r.svc.Reading() })
	return hear(t, as, said)
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// The instruction, the grammar and the model are the ones measured (t770,
// run 5, shape A): a change to any of them is a change to this test, and a
// new run. A family of four is sent the files as they are.
func TestTheReaderIsSentWhatWasMeasured(t *testing.T) {
	t.Parallel()
	files := readerFiles(t)
	if got := sum(files["instruction.txt"]); got != instructionSum {
		t.Errorf("instruction sha256 %s", got)
	}
	if got := sum(files["grammar.gbnf"]); got != grammarSum {
		t.Errorf("grammar sha256 %s", got)
	}
	if got := strings.TrimSpace(files["model.txt"]); got != "llama.cpp b13709 (4d2408ea)\nqwen2.5-7b-instruct-q4_k_m" {
		t.Errorf("model %q", got)
	}
	r := reader(t, readOptions{})
	apitest.WantStatus(t, hear(t, r.env.AsDevice(t), "add milk to the grocery list"), http.StatusOK)
	last := r.mock.Last()
	if last.System != strings.TrimSpace(files["instruction.txt"]) {
		t.Errorf("instruction sent: %q", last.System)
	}
	if last.Grammar != strings.TrimRight(files["grammar.gbnf"], "\n") {
		t.Errorf("grammar sent: %q", last.Grammar)
	}
	if !last.CachePrompt || last.Temperature != 0 || last.MaxTokens != 160 || last.Slot == nil || *last.Slot != 0 {
		t.Errorf("sent cache_prompt %v, temperature %v, max_tokens %d, id_slot %v", last.CachePrompt, last.Temperature, last.MaxTokens, last.Slot)
	}
	waitFor(t, func() bool { return r.mock.Primes() == 1 })
	prime := r.mock.LastPrime()
	if !prime.CachePrompt || prime.Grammar != "" || prime.Slot == nil || *prime.Slot != 0 || prime.System != last.System {
		t.Errorf("prime sent cache_prompt %v, grammar %q, id_slot %v", prime.CachePrompt, prime.Grammar, prime.Slot)
	}
}

// The score the reader ships with names the files it was taken with.
func TestTheScoreNamesWhatWasMeasured(t *testing.T) {
	t.Parallel()
	files := readerFiles(t)
	raw, err := os.ReadFile("reader/score.txt")
	if err != nil {
		t.Fatal(err)
	}
	score := string(raw)
	for _, want := range []string{sum(files["instruction.txt"]), sum(files["grammar.gbnf"]), "55 right", "1 wrong", "Set of 58", "16 of 16", "Sample people only"} {
		if !strings.Contains(score, want) {
			t.Errorf("score.txt does not say %q", want)
		}
	}
}

// The prime after an answer never holds back the answer: the proposal goes
// out first, the prime keeps the reader until its own deadline, and a prime
// that fails logs no words.
func TestASlowPrimeDoesNotHoldTheAnswer(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{primeFor: 300 * time.Millisecond})
	r.mock.SetPrimeFor(time.Minute)
	wall := r.env.AsDevice(t)
	said := "add milk to the grocery list"
	start := time.Now()
	apitest.WantStatus(t, hear(t, wall, said), http.StatusOK)
	if took := time.Since(start); took > 250*time.Millisecond {
		t.Errorf("the answer waited for the prime: %v", took)
	}
	waitFor(t, func() bool { return r.mock.Primes() == 1 })
	resp := hear(t, wall, said)
	apitest.WantStatus(t, resp, http.StatusTooManyRequests)
	if got, _ := problemType(t, resp); got != "voice_busy" {
		t.Errorf("type %q", got)
	}
	apitest.WantStatus(t, r.hearWhenFree(t, wall, said), http.StatusOK)
	if strings.Contains(r.logs.String(), said) {
		t.Errorf("the log carries the sentence")
	}
}

// Each answer is followed by one short call with the instruction alone, so
// the next sentence finds it ready; a call that was not answered is not.
func TestTheReaderIsPrimedAfterEachAnswer(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{})
	wall := r.env.AsDevice(t)
	for i := 1; i <= 2; i++ {
		apitest.WantStatus(t, r.hearWhenFree(t, wall, "add milk to the grocery list"), http.StatusOK)
		waitFor(t, func() bool { return r.mock.Primes() >= i })
		if got := r.mock.Primes(); got != i {
			t.Fatalf("after %d answers, %d primes", i, got)
		}
	}
	r.mock.SetDown(true)
	apitest.WantStatus(t, r.hearWhenFree(t, wall, "add milk to the grocery list"), http.StatusServiceUnavailable)
	time.Sleep(100 * time.Millisecond)
	if got := r.mock.Primes(); got != 2 {
		t.Errorf("a refused call was primed: %d", got)
	}
}

// What the reader placed comes back as items to confirm, its people named
// again, and the proposal says who placed it.
func TestTheReaderPlacesASentence(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, said, answer string
		want               string
		sure               bool
	}{
		{name: "a grocery", said: "add milk to the grocery list", want: "Add milk to the groceries", sure: true},
		{name: "a person", said: "remind Fi to feed the cat", want: "Feed the cat for Fi", sure: true},
		{
			name: "a quantity said", said: "add 2 gallons of milk",
			answer: `{"i":[["g","milk",2,"gallons"]]}`,
			want:   "Add 2 gallons milk to the groceries", sure: true,
		},
		{
			name: "a said unit on no list", said: "add a bunch of bananas",
			answer: `{"i":[["g","bananas",1,"bunch"]]}`,
			want:   "Add 1 bunch bananas to the groceries", sure: true,
		},
		{
			name: "a jar of honey", said: "add a jar of honey",
			answer: `{"i":[["g","honey",1,"jar"]]}`,
			want:   "Add 1 jar honey to the groceries", sure: true,
		},
		{
			name: "a plural said, a singular written", said: "add 2 cartons of eggs",
			answer: `{"i":[["g","eggs",2,"carton"]]}`,
			want:   "Add 2 cartons eggs to the groceries", sure: true,
		},
		{
			name: "a singular said, a plural written", said: "add one loaf of bread",
			answer: `{"i":[["g","bread",1,"loaves"]]}`,
			want:   "Add 1 loaf bread to the groceries", sure: true,
		},
		{
			name: "a unit not said", said: "add 2 eggs",
			answer: `{"i":[["g","eggs",2,"carton"]]}`,
			want:   "Add 2 eggs to the groceries", sure: false,
		},
		{
			name: "a unit of two words", said: "add 2 fluid ounces of vanilla",
			answer: `{"i":[["g","vanilla",2,"fluid ounces"]]}`,
			want:   "Add 2 vanilla to the groceries", sure: false,
		},
		{
			name: "a quantity not said", said: "add milk",
			answer: `{"i":[["g","milk",5,"gallons"]]}`,
			want:   "Add milk to the groceries", sure: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := reader(t, readOptions{})
			r.mock.SetAnswer(tc.answer)
			resp := hear(t, r.env.AsDevice(t), tc.said)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.VoiceProposal](t, resp)
			if got.PlacedBy != "reader" || len(got.Items) != 1 || got.Items[0].Summary != tc.want || got.Items[0].IsSure != tc.sure {
				t.Errorf("proposal %+v", got)
			}
			if strings.Contains(r.mock.Last().User, "Fi") {
				t.Errorf("the reader was sent a name: %q", r.mock.Last().User)
			}
		})
	}
}

// Each way the reader fails has its own type; none passes on the sentence
// to the log.
func TestTheReaderAnswersEachRefusalWithItsType(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, said string
		o          readOptions
		down       bool
		status     int
		want       string
		calls      int
	}{
		{name: "down", said: "add milk", down: true, status: http.StatusServiceUnavailable, want: "voice_reader_down", calls: 1},
		{name: "not in house", said: "add milk", o: readOptions{notInHouse: true}, status: http.StatusServiceUnavailable, want: "voice_reader_down"},
		{name: "cut", said: "cut milk", status: http.StatusServiceUnavailable, want: "voice_reader_cut", calls: 1},
		{name: "not understood", said: "gibberish words", status: http.StatusUnprocessableEntity, want: "voice_not_understood", calls: 1},
		{name: "slow", said: "slow milk", o: readOptions{readFor: time.Second}, status: http.StatusServiceUnavailable, want: "voice_reader_slow", calls: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := reader(t, tc.o)
			r.mock.SetDown(tc.down)
			resp := hear(t, r.env.AsDevice(t), tc.said)
			apitest.WantStatus(t, resp, tc.status)
			if got, body := problemType(t, resp); got != tc.want {
				t.Errorf("type %q: %s", got, body)
			}
			if got := r.mock.Calls(); got != tc.calls {
				t.Errorf("%d calls", got)
			}
			if strings.Contains(r.logs.String(), tc.said) {
				t.Errorf("the log carries the sentence")
			}
		})
	}
}

// The reader takes one sentence at a time; a second while it reads is told
// to try again in a moment.
func TestTheReaderReadsOneAtATime(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{readFor: 2 * time.Second})
	first := make(chan *http.Response, 1)
	go func() { first <- hear(t, r.env.AsDevice(t), "slow milk") }()
	deadline := time.Now().Add(5 * time.Second)
	for r.mock.Calls() < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	resp := hear(t, r.env.AsDevice(t), "add milk")
	apitest.WantStatus(t, resp, http.StatusTooManyRequests)
	if got, _ := problemType(t, resp); got != "voice_busy" || resp.Header.Get("Retry-After") == "" {
		t.Errorf("busy: type %q, Retry-After %q", got, resp.Header.Get("Retry-After"))
	}
	apitest.WantStatus(t, <-first, http.StatusServiceUnavailable)
	if got := r.mock.Primes(); got != 0 {
		t.Errorf("a slow call was primed: %d", got)
	}
	apitest.WantStatus(t, hear(t, r.env.AsDevice(t), "add milk"), http.StatusOK)
}

// With no reader set, the rules place the sentence as before.
func TestWithoutAReaderTheRulesPlace(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{noAddress: true})
	resp := hear(t, r.env.AsDevice(t), "add milk to the grocery list")
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.VoiceProposal](t, resp); got.PlacedBy != "rules" || len(got.Items) != 1 {
		t.Errorf("proposal %+v", got)
	}
	if got := r.mock.Calls(); got != 0 {
		t.Errorf("%d calls", got)
	}
}
