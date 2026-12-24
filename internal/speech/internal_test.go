package speech

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"

	mockspeech "github.com/coltoneshaw/homedashboard/internal/mock/speech"
)

func TestWhatIsAWAVTheRouteMayAnswer(t *testing.T) {
	t.Parallel()
	good := mockspeech.WAV()
	with := func(edit func([]byte)) []byte {
		b := append([]byte(nil), good...)
		edit(b)
		return b
	}
	for _, tc := range []struct {
		name string
		data []byte
		want bool
	}{
		{"the stand-in's", good, true},
		{"empty", nil, false},
		{"not a WAV", []byte(strings.Repeat("x", 100)), false},
		{"stereo", with(func(b []byte) { binary.LittleEndian.PutUint16(b[22:], 2) }), false},
		{"8 bit", with(func(b []byte) { binary.LittleEndian.PutUint16(b[34:], 8) }), false},
		{"float, not PCM", with(func(b []byte) { binary.LittleEndian.PutUint16(b[20:], 3) }), false},
		{"no samples", good[:44], false},
		{"cut before the data", good[:40], false},
		{"a streamed size", with(func(b []byte) { binary.LittleEndian.PutUint32(b[40:], 0xFFFFFFFF) }), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := isSpeechWAV(tc.data); got != tc.want {
				t.Errorf("isSpeechWAV = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTheCacheKeepsSixtyFourSentencesEightMegabytesAndADay(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	c := newCache(func() time.Time { return now })
	k := func(text string) key { return keyOf("piper", "voice", text) }

	if keyOf("piper", "ab", "c") == keyOf("piper", "a", "bc") {
		t.Error("two splits of the same letters are one key")
	}
	for i := range 70 {
		c.put(k(string(rune('A'+i))), []byte{1})
	}
	if _, ok := c.get(k("A")); ok {
		t.Error("the oldest of 70 is still kept")
	}
	if _, ok := c.get(k(string(rune('A' + 69)))); !ok {
		t.Error("the newest is not kept")
	}
	if c.order.Len() != cacheEntries {
		t.Errorf("%d entries kept", c.order.Len())
	}

	c.clear()
	for i := range 3 {
		c.put(k(string(rune('a'+i))), make([]byte, 3<<20))
	}
	if _, ok := c.get(k("a")); ok || c.bytes > cacheBytes {
		t.Errorf("past 8 MB: the first is kept %v, %d bytes", ok, c.bytes)
	}
	c.put(k("huge"), make([]byte, cacheBytes+1))
	if _, ok := c.get(k("huge")); ok {
		t.Error("audio larger than the cache was kept")
	}

	c.put(k("day"), []byte{1})
	now = now.Add(cacheFor - time.Second)
	if _, ok := c.get(k("day")); !ok {
		t.Error("forgotten before a day")
	}
	now = now.Add(2 * time.Second)
	if _, ok := c.get(k("day")); ok {
		t.Error("kept past a day")
	}
	c.clear()
	if c.order.Len() != 0 || c.bytes != 0 || len(c.byKey) != 0 {
		t.Error("clear left something")
	}
}

func TestOneScreenMayAskSixAMinuteAndTwoSynthesesRunAtOnce(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	l := newLimits(func() time.Time { return now })

	for i := range perMinute {
		if _, ok := l.take(1); !ok {
			t.Fatalf("ask %d refused", i)
		}
		l.release()
		now = now.Add(time.Second)
	}
	wait, ok := l.take(1)
	if ok || wait <= 0 || wait > time.Minute {
		t.Fatalf("the seventh: ok %v, wait %v", ok, wait)
	}
	if _, ok := l.take(2); !ok {
		t.Fatal("another screen is refused for this one's asks")
	}
	l.release()
	now = now.Add(time.Minute)
	if _, ok := l.take(1); !ok {
		t.Fatal("refused a minute later")
	}
	l.release()

	// Two at once: the third waits, and none of the three is a screen's own six.
	for range atOnce {
		if _, ok := l.take(3); !ok {
			t.Fatal("refused under the limit")
		}
	}
	if _, ok := l.take(4); ok {
		t.Fatal("a third synthesis ran at once")
	}
	l.release()
	if _, ok := l.take(4); !ok {
		t.Fatal("refused with a place free")
	}
	// Screens that went quiet are forgotten.
	now = now.Add(time.Hour)
	l.take(5)
	if len(l.asked) != 1 {
		t.Errorf("%d screens remembered", len(l.asked))
	}
}
