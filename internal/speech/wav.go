package speech

import "encoding/binary"

// isSpeechWAV says whether data is the audio the route promises: a RIFF WAVE
// file of 16-bit mono PCM with some samples. The page plays it in an <audio>
// element on an old tablet, so it is checked, not trusted.
func isSpeechWAV(data []byte) bool {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return false
	}
	var pcm, sampled bool
	for at := 12; at+8 <= len(data); {
		id, size := string(data[at:at+4]), int(binary.LittleEndian.Uint32(data[at+4:at+8]))
		body := at + 8
		switch id {
		case "fmt ":
			if size < 16 || body+16 > len(data) {
				return false
			}
			format := binary.LittleEndian.Uint16(data[body:])
			channels := binary.LittleEndian.Uint16(data[body+2:])
			bits := binary.LittleEndian.Uint16(data[body+14:])
			pcm = format == 1 && channels == 1 && bits == 16
		case "data":
			// A streamed file may claim more than it holds; what counts is
			// that there are samples.
			sampled = body < len(data)
			return pcm && sampled
		}
		if size < 0 || size > len(data) {
			return false
		}
		at = body + size + size%2
	}
	return false
}
