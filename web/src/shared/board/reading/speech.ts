import { createContext, use } from 'react';

/**
What says a sentence out loud. The only thing the reading mode knows about speech: the real one
asks the server for a sound and plays it, a test passes one that writes the sentences down.
*/
export interface Speaker {
  /**
  Says it, and tells how it ended: `done` when it was said or stopped, `refused` when the server
  said no (quiet hours, off, down, too long), `busy` when it said wait (too many in a minute).
  Never throws, and nothing is shown to the family on a refusal: the icon just stops.
  */
  speak: (sentence: string, onEnd: (outcome: SpeechOutcome) => void) => void;
  stop: () => void;
}

export type SpeechOutcome = 'done' | 'refused' | 'busy';

/**
How long the speakers do not ask again after the server said busy.
*/
export const BUSY_WAIT_MS = 60_000;

/**
What the screen has for speech: the speaker, and whether the session says speech works here.
Until the server says it does, nothing shows: the dock has no Read.
*/
export interface Speech {
  speaker: Speaker;
  isAvailable: boolean;
}

/**
Says nothing and is not available: how a screen is drawn until the server's speech is set up.
*/
export const noSpeech: Speech = {
  speaker: {
    speak: () => undefined,
    stop: () => undefined,
  },
  isAvailable: false,
};

export const SpeechContext = createContext<Speech>(noSpeech);

export function useSpeech(): Speech {
  return use(SpeechContext);
}
