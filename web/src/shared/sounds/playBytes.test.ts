import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { lockAudio, playBytes } from './audio';

/**
A context that writes down what was done to it, in place of a sound card.
*/
function fakeContext(options: { decodes?: boolean } = {}) {
  const log: string[] = [];
  const listeners = new Map<string, () => void>();
  const source = {
    buffer: undefined as unknown,
    connect: () => {
      log.push('connect');
    },
    start: () => {
      log.push('start');
    },
    stop: () => {
      log.push('stop');
      listeners.get('ended')?.();
    },
    addEventListener: (type: string, listener: () => void) => {
      listeners.set(type, listener);
    },
  };
  class Context {
    destination = {};
    resume = () => Promise.resolve();
    decodeAudioData = () =>
      options.decodes === false
        ? Promise.reject(new Error('bad'))
        : Promise.resolve({ decoded: true });
    createBufferSource = () => source;
  }
  vi.stubGlobal('AudioContext', Context);
  return { log, source };
}

beforeEach(() => {
  lockAudio();
});
afterEach(() => {
  vi.unstubAllGlobals();
  lockAudio();
});

describe('playBytes', () => {
  it('unlocks on the first call and plays the decoded sound, with no blob URL', async () => {
    const { log, source } = fakeContext();
    const createUrl = vi.spyOn(URL, 'createObjectURL');
    const playing = await playBytes(new Blob(['RIFF']));
    expect(playing).toBeDefined();
    expect(source.buffer).toEqual({ decoded: true });
    expect(log).toEqual(['connect', 'start']);
    expect(createUrl).not.toHaveBeenCalled();
  });

  it('stops, and says it ended', async () => {
    const { log } = fakeContext();
    const playing = await playBytes(new Blob(['RIFF']));
    playing?.stop();
    await expect(playing?.ended).resolves.toBeUndefined();
    expect(log).toEqual(['connect', 'start', 'stop']);
  });

  it.each([
    { what: 'the bytes do not decode', setup: () => fakeContext({ decodes: false }) },
    { what: 'this browser has no sound', setup: () => vi.stubGlobal('AudioContext', undefined) },
  ])('gives nothing when $what', async ({ setup }) => {
    setup();
    await expect(playBytes(new Blob(['x']))).resolves.toBeUndefined();
  });
});
