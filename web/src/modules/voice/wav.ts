/**
The rate the server hears: 16 kHz, one channel, 16 bits.
*/
export const WAV_RATE = 16_000;

/**
The longest a sentence may be, in seconds. The server refuses more.
*/
export const MAX_SECONDS = 15;

/**
Wraps samples (-1 to 1, mono, at `WAV_RATE`) in a 44-byte WAV header. Everything stays in memory:
the bytes are handed to the one request and nothing here stores them.
*/
export function encodeWav(samples: Float32Array): Uint8Array<ArrayBuffer> {
  const bytes = samples.length * 2;
  const out = new Uint8Array(44 + bytes);
  const view = new DataView(out.buffer);
  const text = (at: number, word: string) => {
    for (let index = 0; index < word.length; index += 1)
      view.setUint8(at + index, word.codePointAt(index) ?? 0);
  };
  text(0, 'RIFF');
  view.setUint32(4, 36 + bytes, true);
  text(8, 'WAVE');
  text(12, 'fmt ');
  view.setUint32(16, 16, true);
  view.setUint16(20, 1, true); // PCM
  view.setUint16(22, 1, true); // mono
  view.setUint32(24, WAV_RATE, true);
  view.setUint32(28, WAV_RATE * 2, true);
  view.setUint16(32, 2, true);
  view.setUint16(34, 16, true);
  text(36, 'data');
  view.setUint32(40, bytes, true);
  let at = 44;
  for (const sample of samples) {
    const clipped = Math.max(-1, Math.min(1, sample));
    view.setInt16(at, Math.round(clipped * (clipped < 0 ? 32_768 : 32_767)), true);
    at += 2;
  }
  return out;
}

/**
Turns what the recorder made (any format the browser can decode) into a WAV at 16 kHz mono, by decoding
it and rendering it through an OfflineAudioContext, which mixes down and resamples. No library, no
storage: the blob and the result live only as long as the caller holds them.
*/
export async function toWav(recording: Blob): Promise<Uint8Array<ArrayBuffer>> {
  const context = new AudioContext();
  try {
    const decoded = await context.decodeAudioData(await recording.arrayBuffer());
    const length = Math.min(Math.ceil(decoded.duration * WAV_RATE), MAX_SECONDS * WAV_RATE);
    const offline = new OfflineAudioContext(1, Math.max(length, 1), WAV_RATE);
    const source = offline.createBufferSource();
    source.buffer = decoded;
    source.connect(offline.destination);
    source.start();
    const rendered = await offline.startRendering();
    return encodeWav(rendered.getChannelData(0));
  } finally {
    await context.close();
  }
}

/**
How long a quiet spell ends the sentence, once something has been said.
*/
export const QUIET_MS = 1200;

/**
The level (RMS, 0 to 1) under which the microphone counts as quiet.
*/
export const QUIET_LEVEL = 0.015;

/**
Decides, level by level, when the speaker has stopped: after a level above `QUIET_LEVEL` has been
seen, `QUIET_MS` of levels below it ends the sentence. Feed it each reading of an AnalyserNode with
the time it was taken; it keeps two numbers and no audio.
*/
export function endOfSpeech() {
  let isSpoke = false;
  let quietSince: number | undefined;
  return (level: number, atMs: number): boolean => {
    if (level >= QUIET_LEVEL) {
      isSpoke = true;
      quietSince = undefined;
      return false;
    }
    quietSince ??= atMs;
    return isSpoke && atMs - quietSince >= QUIET_MS;
  };
}

/**
The RMS of one reading of the time-domain data (bytes centered on 128).
*/
export function level(data: Uint8Array): number {
  if (data.length === 0) return 0;
  let sum = 0;
  for (const byte of data) {
    const value = (byte - 128) / 128;
    sum += value * value;
  }
  return Math.sqrt(sum / data.length);
}
