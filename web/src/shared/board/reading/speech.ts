import { createContext, use } from 'react';
import { ApiError } from '@/lib/api';

/**
What says a sentence out loud. The only thing the reading mode knows about speech: the real one
asks the server for a sound and plays it, a test passes one that writes the sentences down.

The real speaker (written when `POST /speech/say` is in routes.ts) does this, and nothing else:
fetch the WAV with `apiBlob('POST /speech/say', { body: { text } })`, then `playBytes` from
`shared/sounds`. Never an audio element on a blob URL: the page's security policy has no media
source and blocks it. `playBytes` decodes into the one AudioContext the calendar tones share, and
it unlocks that context itself. Chromium lets sound start only after a real tap, and Read is
always a tap, so the first press both unlocks and speaks, with no "tap anywhere" step. One sound
at a time: `stop` ends the one playing before the next starts.
*/
export interface Speaker {
  /**
  Says it, and tells how it ended: `done` when it was said or stopped, `refused` when the server
  said no (quiet hours, off, down, too long), `busy` when it said wait (too many in a minute).
  Never throws, and nothing is shown to the family on a refusal: the icon just stops.
  */
  speak: (sentence: string, onEnd: (outcome: SpeechOutcome, waitSeconds?: number) => void) => void;
  stop: () => void;
}

export type SpeechOutcome = 'done' | 'refused' | 'busy';

/**
How long the speakers do not ask again after the server said busy, when it did not say how long
(no Retry-After, or one that is not a number of seconds).
*/
export const BUSY_WAIT_MS = 60_000;

/**
How a refusal from the speech route ends a press: `speech_busy` (429) is busy, and its Retry-After
says how long to wait; `speech_quiet` (409), `speech_down` (503) and anything else, such as a 404
(off or not set up) or a 422 (too long or empty), are refused. Nothing is shown for any of them.
*/
export function outcomeOfRefusal(error: unknown): { outcome: SpeechOutcome; waitSeconds?: number } {
  if (error instanceof ApiError && error.problemType === 'speech_busy') {
    return error.retryAfterSeconds === undefined
      ? { outcome: 'busy' }
      : { outcome: 'busy', waitSeconds: error.retryAfterSeconds };
  }
  return { outcome: 'refused' };
}

/**
Says nothing: the speaker a screen has until the server's speech is wired in.
*/
const silentSpeaker: Speaker = {
  speak: (_sentence, onEnd) => {
    onEnd('refused');
  },
  stop: () => undefined,
};

/**
What says a sentence on this screen. Whether Read is offered at all is `useSpeechAvailable`.
*/
export const SpeakerContext = createContext<Speaker>(silentSpeaker);

export function useSpeaker(): Speaker {
  return use(SpeakerContext);
}
