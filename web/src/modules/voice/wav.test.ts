import { describe, expect, it } from 'vitest';
import { QUIET_MS, WAV_RATE, encodeWav, endOfSpeech, level } from './wav';

const ascii = (bytes: Uint8Array, from: number, to: number) =>
  String.fromCodePoint(...bytes.slice(from, to));

describe('encodeWav', () => {
  it('writes a 44-byte header for 16 kHz mono 16-bit', () => {
    const wav = encodeWav(new Float32Array([0, 1, -1, 2]));
    const view = new DataView(wav.buffer);
    expect(wav.length).toBe(44 + 8);
    expect(ascii(wav, 0, 4)).toBe('RIFF');
    expect(ascii(wav, 8, 16)).toBe('WAVEfmt ');
    expect(ascii(wav, 36, 40)).toBe('data');
    expect(view.getUint32(4, true)).toBe(36 + 8);
    expect(view.getUint16(22, true)).toBe(1);
    expect(view.getUint32(24, true)).toBe(WAV_RATE);
    expect(view.getUint32(28, true)).toBe(WAV_RATE * 2);
    expect(view.getUint16(34, true)).toBe(16);
    expect(view.getUint32(40, true)).toBe(8);
  });

  it.each([
    ['silence', 0, 0],
    ['full positive', 1, 32_767],
    ['full negative', -1, -32_768],
    ['clipped high', 3, 32_767],
    ['clipped low', -3, -32_768],
  ])('%s', (_name, sample, expected) => {
    const wav = encodeWav(new Float32Array([sample]));
    expect(new DataView(wav.buffer).getInt16(44, true)).toBe(expected);
  });
});

describe('endOfSpeech', () => {
  it('does not end before anything is said, however long it is quiet', () => {
    const hasEnded = endOfSpeech();
    expect([0, 1000, 5000, 20_000].map((at) => hasEnded(0, at))).toEqual([
      false,
      false,
      false,
      false,
    ]);
  });

  it('ends after a quiet spell that follows speech, and speech restarts the wait', () => {
    const hasEnded = endOfSpeech();
    expect(hasEnded(0.2, 0)).toBe(false);
    expect(hasEnded(0, 100)).toBe(false);
    expect(hasEnded(0.2, 600)).toBe(false);
    expect(hasEnded(0, 700)).toBe(false);
    expect(hasEnded(0, 700 + QUIET_MS - 1)).toBe(false);
    expect(hasEnded(0, 700 + QUIET_MS)).toBe(true);
  });
});

describe('level', () => {
  it('is 0 for a flat line and about 1 for full swing', () => {
    expect(level(new Uint8Array(8).fill(128))).toBe(0);
    expect(level(new Uint8Array([0, 255, 0, 255]))).toBeGreaterThan(0.99);
    expect(level(new Uint8Array())).toBe(0);
  });
});
