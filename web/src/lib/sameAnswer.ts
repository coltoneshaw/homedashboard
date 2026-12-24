import { replaceEqualDeep } from '@tanstack/react-query';
import { routesSameForEveryone } from './routes';

/**
The answers the server marked as the same for every reader of a screen
(`kit.SameForEveryone`, `routesSameForEveryone`), as `api()` returned them.
A screen keeps these when the person signed in changes and drops every other
answer at once (`dropWhatTheyWereSent`). Anything a hook builds from an
answer is a new value and is not in here, so it is dropped: the safe way.
*/
const same = new WeakSet<object>();

/**
Notes an answer `api()` got from a route, when that route is marked.
*/
export function noteAnswer(route: string, answer: unknown) {
  if (
    typeof answer === 'object' &&
    answer !== null &&
    (routesSameForEveryone as ReadonlySet<string>).has(route)
  ) {
    same.add(answer);
  }
}

/**
Whether an answer is the same for every reader: it came, unchanged, from a
route the server marked.
*/
export function isSameForEveryone(answer: unknown): boolean {
  return typeof answer === 'object' && answer !== null && same.has(answer);
}

/**
The query client's structural sharing, which keeps the note: an answer fetched
again comes back as a mix of the old and the new, and is as much the same for
everyone as the one it came from.
*/
export function shareKeepingNote(old: unknown, fresh: unknown): unknown {
  const shared = replaceEqualDeep(old, fresh);
  if (typeof shared === 'object' && shared !== null && isSameForEveryone(fresh)) same.add(shared);
  return shared;
}
