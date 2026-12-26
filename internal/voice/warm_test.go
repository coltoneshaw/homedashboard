package voice_test

import (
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

// A sentence said while the first prime is still running takes the reader
// from it rather than being told it is busy.
func TestASentenceDoesNotWaitForTheFirstPrime(t *testing.T) {
	t.Parallel()
	r := reader(t, readOptions{primeFor: 100 * time.Millisecond})
	r.mock.SetPrimeFor(time.Minute)
	job := r.svc.Jobs()[0]
	ran := make(chan error, 1)
	go func() { ran <- job.Run(t.Context()) }()
	waitFor(t, func() bool { return r.mock.Primes() == 1 })
	apitest.WantStatus(t, hear(t, r.env.AsDevice(t), "add milk to the grocery list"), http.StatusOK)
	select {
	case err := <-ran:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the first prime was not stopped")
	}
}
