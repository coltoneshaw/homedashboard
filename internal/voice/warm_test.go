package voice_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
)

// The reader is primed once, as soon as it answers, and not before.
func TestTheReaderIsPrimedOnceItFirstAnswers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		o     readOptions
		runs  []bool // whether the reader is down on each run of the job
		wants []int  // primes sent after each
	}{
		{"up at start", readOptions{}, []bool{false, false}, []int{1, 1}},
		{"slower to start than the server", readOptions{}, []bool{true, true, false, false}, []int{0, 0, 1, 1}},
		{"not set up", readOptions{noAddress: true}, []bool{false}, []int{0}},
		{"not in-house", readOptions{notInHouse: true}, []bool{false}, []int{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := reader(t, tc.o)
			job := r.svc.Jobs()[0]
			for i, down := range tc.runs {
				r.mock.SetDown(down)
				if err := job.Run(t.Context()); err != nil {
					t.Fatal(err)
				}
				if got := r.mock.Primes(); got != tc.wants[i] {
					t.Fatalf("run %d: %d primes, want %d", i, got, tc.wants[i])
				}
			}
		})
	}
}

// A sentence said while the first prime is still running waits for it, and
// the reader's own limit starts when the sentence's call does.
func TestASentenceWaitsForTheFirstPrime(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		o      readOptions
		prime  time.Duration // how long the first prime takes
		fails  bool          // whether the reader refuses it
		primes int           // primes sent once the job has run again
	}{
		// The first and the one after the answer: the first was not cut short.
		{"the prime ends", readOptions{}, 300 * time.Millisecond, false, 2},
		{"longer than the reader has for a sentence", readOptions{readFor: 200 * time.Millisecond}, 400 * time.Millisecond, false, 2},
		// A prime that did not work is sent again by the job.
		{"the prime fails", readOptions{}, 300 * time.Millisecond, true, 3},
		{"the prime outlasts the wait", readOptions{primeWait: 100 * time.Millisecond, primeFor: 50 * time.Millisecond}, time.Minute, false, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := reader(t, tc.o)
			r.mock.SetPrimeFor(tc.prime)
			r.mock.SetPrimeFails(tc.fails)
			wall := r.env.AsDevice(t)
			job := r.svc.Jobs()[0]
			ran := make(chan error, 1)
			go func() { ran <- job.Run(t.Context()) }()
			waitFor(t, func() bool { return r.mock.Primes() == 1 })
			apitest.WantStatus(t, hear(t, wall, "add milk to the grocery list"), http.StatusOK)
			if err := <-ran; err != nil {
				t.Fatal(err)
			}
			waitFor(t, func() bool { return !r.svc.Reading() })
			r.mock.SetPrimeFor(0)
			r.mock.SetPrimeFails(false)
			if err := job.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			if got := r.mock.Primes(); got != tc.primes {
				t.Errorf("%d primes, want %d", got, tc.primes)
			}
		})
	}
}

// Only one sentence waits for the first prime: a second is told the reader is
// busy, and the first is still read.
func TestASecondSentenceDuringTheFirstPrimeIsBusy(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{})
	r.mock.SetPrimeFor(500 * time.Millisecond)
	wall := r.env.AsDevice(t)
	job := r.svc.Jobs()[0]
	ran := make(chan error, 1)
	go func() { ran <- job.Run(t.Context()) }()
	waitFor(t, func() bool { return r.mock.Primes() == 1 })
	first := make(chan *http.Response, 1)
	go func() { first <- hear(t, wall, "add milk to the grocery list") }()
	waitFor(t, r.svc.Queued)
	second := hear(t, wall, "add milk to the grocery list")
	apitest.WantStatus(t, second, http.StatusTooManyRequests)
	if got, _ := problemType(t, second); got != "voice_busy" {
		t.Errorf("type %q", got)
	}
	apitest.WantStatus(t, <-first, http.StatusOK)
	if err := <-ran; err != nil {
		t.Fatal(err)
	}
}

// A sentence that is given up while it waits leaves the reader free.
func TestASentenceGivenUpWhileWaitingLeavesTheReaderFree(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{})
	r.mock.SetPrimeFor(500 * time.Millisecond)
	ran := make(chan error, 1)
	go func() { ran <- r.svc.Jobs()[0].Run(t.Context()) }()
	waitFor(t, func() bool { return r.mock.Primes() == 1 })
	ctx, giveUp := context.WithCancel(t.Context())
	gaveUp := make(chan error, 1)
	go func() { gaveUp <- r.svc.TakeReading(ctx) }()
	waitFor(t, r.svc.Queued)
	giveUp()
	if err := <-gaveUp; !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v", err)
	}
	if err := <-ran; err != nil {
		t.Fatal(err)
	}
	if r.svc.Reading() {
		t.Error("the reader is still held")
	}
}
