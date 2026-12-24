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
Says nothing: the speaker a screen has until the server's speech is wired in.
*/
export const silentSpeaker: Speaker = {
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
