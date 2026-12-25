import { createContext, use } from 'react';

/**
What a screen in reading mode lets a thing do. The shell provides it; a part here only asks.
*/
export interface Reading {
  /**
  Reading mode is on: things that can be read show their small speaker.
  */
  isOn: boolean;
  /**
  The sentence being read now, if any, so its own speaker shows it is the one.
  */
  current: string | undefined;
  /**
  Read this sentence, ending any other.
  */
  read: (sentence: string) => void;
  /**
  The server said wait: the speakers are drawn but do not ask for a while.
  */
  isPaused?: boolean;
  /**
  The last tap that failed: the sentence it was for and the server's own words, which that
  speaker shows until the next tap or until the page changes.
  */
  failed?: { says: string; words: string };
  /**
  How the readable words are marked while Read is on: a quiet line under them (`words`), or a small
  speaker after them (`glyph`). Only for looking at both; one of them stays.
  */
  mark?: 'words' | 'glyph';
}

/**
The most a sentence may be, in characters (not bytes or UTF-16 units: the server counts what a
person sees, so an emoji is one). A longer one has no speaker.
*/
export const MOST_SAID = 160;

/**
Off, and reading nothing: how every part is drawn outside a screen that can read.
*/
export const ReadingContext = createContext<Reading>({
  isOn: false,
  current: undefined,
  read: () => undefined,
});

/**
Reading mode, for a part that draws things.
*/
export function useReading(): Reading {
  return use(ReadingContext);
}

/**
Whether a sentence is more than the server takes. It counts characters (code points), as the server
does, so an emoji is one.
*/
export function isTooLong(says: string): boolean {
  let count = 0;
  for (const _ of says) {
    count += 1;
    if (count > MOST_SAID) return true;
  }
  return false;
}

/**
Whether a thing with this sentence can be read right now: Read is on and the sentence is one the
server takes.
*/
export function isReadable(reading: Reading, says: string | undefined): says is string {
  return says !== undefined && says !== '' && reading.isOn && !isTooLong(says);
}
