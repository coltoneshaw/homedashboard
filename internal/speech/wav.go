package speech

import "encoding/binary"

// wavHeader is the size of the header cleanWAV writes: RIFF, WAVE, a 16-byte
// fmt chunk and the data chunk's id and length.
const wavHeader = 44

// standardRates are the sample rates a browser's decoder is sure of.
var standardRates = []uint32{8000, 11025, 16000, 22050, 24000, 32000, 44100, 48000}

// cleanWAV returns the audio the route promises, or false when data is not
// speech it can answer. The page decodes the bytes with Web Audio
// (decodeAudioData), which wants a plain, complete RIFF file: 16-bit mono PCM
// at a standard rate, with lengths that are right. So the engine's file is
// read and written again as exactly that: a canonical 44-byte header, then
// the samples. A length that is zero or 0xFFFFFFFF (a streamed file), a size
// that claims more than there is, a chunk of notes after the data and an odd
// last byte are all put right, never passed on.
func cleanWAV(data []byte) ([]byte, bool) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, false
	}
	var rate uint32
	var pcm bool
	for at := 12; at+8 <= len(data); {
		id, size := string(data[at:at+4]), int(binary.LittleEndian.Uint32(data[at+4:at+8]))
		body := at + 8
		switch id {
		case "fmt ":
			if size < 16 || body+16 > len(data) {
				return nil, false
			}
			format := binary.LittleEndian.Uint16(data[body:])
			channels := binary.LittleEndian.Uint16(data[body+2:])
			rate = binary.LittleEndian.Uint32(data[body+4:])
			bits := binary.LittleEndian.Uint16(data[body+14:])
			pcm = format == 1 && channels == 1 && bits == 16
		case "data":
			// A streamed file says 0 or 0xFFFFFFFF, and a damaged one more than
			// it holds: the samples are whatever follows, in whole samples.
			samples := len(data) - body
			if size > 0 && size < samples && size != 0xFFFFFFFF {
				samples = size
			}
			samples -= samples % 2
			if !pcm || samples == 0 || !isStandard(rate) {
				return nil, false
			}
			return canonical(rate, data[body:body+samples]), true
		}
		if size < 0 || size > len(data) {
			return nil, false
		}
		at = body + size + size%2
	}
	return nil, false
}

func isStandard(rate uint32) bool {
	for _, r := range standardRates {
		if r == rate {
			return true
		}
	}
	return false
}

// canonical is a complete 16-bit mono PCM WAV file of the samples.
func canonical(rate uint32, samples []byte) []byte {
	out := make([]byte, wavHeader, wavHeader+len(samples))
	copy(out[0:], "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(len(samples)+wavHeader-8)) //nolint:gosec // G115: a clip is under 4 MB (outside's cap)
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1)    // PCM
	binary.LittleEndian.PutUint16(out[22:], 1)    // mono
	binary.LittleEndian.PutUint32(out[24:], rate) // samples a second
	binary.LittleEndian.PutUint32(out[28:], rate*2)
	binary.LittleEndian.PutUint16(out[32:], 2)  // bytes a sample
	binary.LittleEndian.PutUint16(out[34:], 16) // bits
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(len(samples))) //nolint:gosec // G115: a clip is under 4 MB (outside's cap)
	return append(out, samples...)
}
