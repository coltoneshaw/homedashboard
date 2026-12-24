package speech

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	mockspeech "github.com/coltoneshaw/homedashboard/internal/mock/speech"
)

// header is a WAV file's fields as a strict reader (a browser's decoder) takes
// them: it fails when a length is not the file's.
type header struct {
	rate, bytes int
}

func parseHeader(t *testing.T, b []byte) header {
	t.Helper()
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " || string(b[36:40]) != "data" {
		t.Fatalf("not a plain 44-byte-header WAV: % x", b[:min(len(b), 44)])
	}
	le32, le16 := binary.LittleEndian.Uint32, binary.LittleEndian.Uint16
	rate, size := int(le32(b[24:])), int(le32(b[40:]))
	if int(le32(b[4:])) != len(b)-8 || size != len(b)-44 || size == 0 || size%2 != 0 {
		t.Errorf("lengths: RIFF %d and data %d in a file of %d", le32(b[4:]), size, len(b))
	}
	if le32(b[16:]) != 16 || le16(b[20:]) != 1 || le16(b[22:]) != 1 || le16(b[34:]) != 16 ||
		int(le32(b[28:])) != rate*2 || le16(b[32:]) != 2 {
		t.Errorf("format: % x", b[16:36])
	}
	return header{rate: rate, bytes: size}
}

func TestWhatIsAWAVTheRouteMayAnswer(t *testing.T) {
	t.Parallel()
	good := mockspeech.WAV()
	with := func(edit func([]byte) []byte) []byte { return edit(append([]byte(nil), good...)) }
	put32 := func(at int, v uint32) func([]byte) []byte {
		return func(b []byte) []byte { binary.LittleEndian.PutUint32(b[at:], v); return b }
	}
	put16 := func(at int, v uint16) func([]byte) []byte {
		return func(b []byte) []byte { binary.LittleEndian.PutUint16(b[at:], v); return b }
	}
	samples := len(good) - 44
	for _, tc := range []struct {
		name  string
		data  []byte
		bytes int // the samples answered; 0 refuses
	}{
		{"the stand-in's", good, samples},
		{"a streamed length of 0xFFFFFFFF", with(put32(40, 0xFFFFFFFF)), samples},
		{"a streamed length of zero", with(put32(40, 0)), samples},
		{"a streamed RIFF length too", with(func(b []byte) []byte { put32(4, 0xFFFFFFFF)(b); return put32(40, 0xFFFFFFFF)(b) }), samples},
		{"a data length past the end", with(put32(40, uint32(samples+1000))), samples},
		{"a data length short of the end", with(put32(40, uint32(samples-100))), samples - 100},
		{"a chunk of notes after the data", with(func(b []byte) []byte {
			put32(40, uint32(samples))(b)
			return append(b, []byte("LIST\x04\x00\x00\x00abcd")...)
		}), samples},
		{"a chunk of notes before the data", with(func(b []byte) []byte {
			out := append([]byte(nil), b[:36]...)
			out = append(out, []byte("LIST\x04\x00\x00\x00abcd")...)
			return append(out, b[36:]...)
		}), samples},
		{"an odd last byte", with(func(b []byte) []byte { return append(put32(40, 0)(b), 7) }), samples},
		{"a longer fmt chunk", with(func(b []byte) []byte {
			out := append([]byte(nil), b[:36]...)
			binary.LittleEndian.PutUint32(out[16:], 18)
			out = append(out[:36], 0, 0)
			return append(out, b[36:]...)
		}), samples},
		{"another standard rate", with(put32(24, 16000)), samples},
		{"empty", nil, 0},
		{"not a WAV", []byte(strings.Repeat("x", 100)), 0},
		{"stereo", with(put16(22, 2)), 0},
		{"8 bit", with(put16(34, 8)), 0},
		{"float, not PCM", with(put16(20, 3)), 0},
		{"a rate no decoder is sure of", with(put32(24, 12345)), 0},
		{"no samples", good[:44], 0},
		{"cut before the data", good[:40], 0},
		{"cut inside the fmt chunk", good[:30], 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := cleanWAV(tc.data)
			if ok != (tc.bytes > 0) {
				t.Fatalf("cleanWAV ok = %v, want %v", ok, tc.bytes > 0)
			}
			if !ok {
				return
			}
			if h := parseHeader(t, got); h.bytes != tc.bytes {
				t.Errorf("answered %d bytes of samples, want %d", h.bytes, tc.bytes)
			}
		})
	}
	if h := parseHeader(t, good); h.rate != 22050 || h.bytes != samples {
		t.Errorf("the stand-in's own file: %+v", h)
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

// TestALineBreakIsASpaceNotAJoin holds that cleaning never joins two words.
func TestALineBreakIsASpaceNotAJoin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, in, want string }{
		{"a newline", "One line.\nAnother.", "One line. Another."},
		{"a windows break", "One.\r\nTwo.", "One. Two."},
		{"a tab and a run of spaces", "One.\t  Two.", "One. Two."},
		{"a line separator", "One.\u2028Two.", "One. Two."},
		{"nothing to change", "Plain.", "Plain."},
		{"only space", " \n\t ", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := kit.PlainTextMax(spaced(tc.in), maxText); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
