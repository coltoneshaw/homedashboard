import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { lockAudio } from '@/shared/sounds';
import { refuse, stubApi } from '@/test/stubApi';
import type { SpeechEnd, SpeechOutcome } from './speech';
import { webSpeaker } from './webSpeaker';

const WAV = () =>
  new Response(new Uint8Array([82, 73, 70, 70]), {
    headers: { 'Content-Type': 'audio/wav' },
  });

/**
A sound card that writes down what it was given, and ends a sound when the test says.
*/
function fakeSound() {
  const log: string[] = [];
  const ends: (() => void)[] = [];
  vi.stubGlobal('AudioContext', function AudioContext() {
    return {
      state: 'running',
      destination: {},
      resume: () => Promise.resolve(),
      addEventListener: () => undefined,
      decodeAudioData: () => Promise.resolve({ decoded: true }),
      createBufferSource: () => {
        let ended: (() => void) | undefined;
        return {
          buffer: undefined,
          connect: () => undefined,
          start: () => {
            log.push('start');
            ends.push(() => ended?.());
          },
          stop: () => {
            log.push('stop');
            ended?.();
          },
          addEventListener: (_type: string, listener: () => void) => {
            ended = listener;
          },
        };
      },
    };
  });
  return {
    log,
    endAll: () => {
      for (const end of ends.splice(0)) end();
    },
  };
}

function ask(sentence: string, speaker = webSpeaker()) {
  const told: ({ outcome: SpeechOutcome } & SpeechEnd)[] = [];
  speaker.speak(sentence, (outcome, detail) => {
    told.push({ outcome, ...detail });
  });
  return { told, speaker };
}

beforeEach(() => {
  lockAudio();
});
afterEach(() => {
  vi.unstubAllGlobals();
  lockAudio();
});

describe('the wall speaker', () => {
  it('asks for the sentence, plays what comes back, and says done once when it ends', async () => {
    const sound = fakeSound();
    const bodies: unknown[] = [];
    stubApi({
      'POST /speech/say': ({ body }) => {
        bodies.push(body);
        return WAV();
      },
    });
    const { told } = ask('Two jobs left today.');
    await vi.waitFor(() => {
      expect(sound.log).toEqual(['start']);
    });
    expect(bodies).toEqual([{ text: 'Two jobs left today.' }]);
    expect(told).toEqual([]);
    sound.endAll();
    await vi.waitFor(() => {
      expect(told).toEqual([{ outcome: 'done' }]);
    });
  });

  it('plays only the newest when a second press comes while the first is being fetched', async () => {
    const sound = fakeSound();
    stubApi({ 'POST /speech/say': () => WAV() });
    const speaker = webSpeaker();
    const first = ask('One.', speaker);
    const second = ask('Two.', speaker);
    await vi.waitFor(() => {
      expect(sound.log).toContain('start');
    });
    sound.endAll();
    await vi.waitFor(() => {
      expect(second.told).toEqual([{ outcome: 'done' }]);
    });
    expect(sound.log.filter((entry) => entry === 'start')).toHaveLength(1);
    expect(first.told).toEqual([]);
  });

  it('plays nothing when stopped before the sound arrives, and stops one that is playing', async () => {
    const sound = fakeSound();
    stubApi({ 'POST /speech/say': () => WAV() });
    const early = ask('Early.');
    early.speaker.stop();
    await new Promise((done) => setTimeout(done, 30));
    expect(sound.log).toEqual([]);
    const late = ask('Late.');
    await vi.waitFor(() => {
      expect(sound.log).toEqual(['start']);
    });
    late.speaker.stop();
    expect(sound.log).toEqual(['start', 'stop']);
    expect(late.told).toEqual([]);
  });

  it.each([
    {
      what: 'quiet hours (409 speech_quiet)',
      reply: () => refuse(409, 'Quiet.', { type: 'speech_quiet' }),
      says: { outcome: 'refused', words: 'Quiet.' },
    },
    {
      what: 'the voice being down (503 speech_down)',
      reply: () => refuse(503, 'Down.', { type: 'speech_down' }),
      says: { outcome: 'refused', words: 'Down.' },
    },
    {
      what: 'off or not set up (404)',
      reply: () => refuse(404, 'No.'),
      says: { outcome: 'refused', words: 'No.' },
    },
    {
      what: 'busy with a Retry-After (429 speech_busy)',
      reply: () =>
        Response.json(
          { type: 'speech_busy', detail: 'Slow down.' },
          {
            status: 429,
            headers: { 'Content-Type': 'application/problem+json', 'Retry-After': '30' },
          },
        ),
      says: { outcome: 'busy', waitSeconds: 30, words: 'Slow down.' },
    },
    {
      what: 'busy with no Retry-After',
      reply: () => refuse(429, 'Slow down.', { type: 'speech_busy' }),
      says: { outcome: 'busy', words: 'Slow down.' },
    },
    {
      what: 'an answer that is not a sound',
      reply: () => new Response('<html></html>', { headers: { 'Content-Type': 'text/html' } }),
      says: { outcome: 'refused', words: 'The server did not send a sound.' },
    },
  ])('tells $what as an outcome and shows nothing', async ({ reply, says }) => {
    const sound = fakeSound();
    stubApi({ 'POST /speech/say': reply });
    const { told } = ask('Hello.');
    await vi.waitFor(() => {
      expect(told).toEqual([says]);
    });
    expect(sound.log).toEqual([]);
  });

  it('is refused when this browser has no sound', async () => {
    vi.stubGlobal('AudioContext', undefined);
    stubApi({ 'POST /speech/say': () => WAV() });
    const { told } = ask('Hello.');
    await vi.waitFor(() => {
      expect(told).toEqual([{ outcome: 'refused', words: 'This screen cannot play sound.' }]);
    });
  });
});
