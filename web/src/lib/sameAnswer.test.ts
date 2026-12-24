import { describe, expect, it } from 'vitest';
import { isSameForEveryone, noteAnswer, shareKeepingNote } from './sameAnswer';

describe('the note that an answer is the same for everyone', () => {
  it.each([
    { route: 'GET /sun', isSame: true },
    { route: 'GET /weather', isSame: true },
    { route: 'GET /people', isSame: false },
    { route: 'GET /modules', isSame: false },
    { route: 'GET /notices', isSame: false },
  ])('$route: $isSame', ({ route, isSame }) => {
    const answer = { a: 1 };
    noteAnswer(route, answer);
    expect(isSameForEveryone(answer)).toBe(isSame);
  });

  it.each([
    { name: 'nothing changed', fresh: { a: 1, b: { c: 2 } } },
    { name: 'part changed', fresh: { a: 9, b: { c: 2 } } },
    { name: 'all changed', fresh: { z: 1 } },
  ])('stays through a refetch when $name', ({ fresh }) => {
    const old = { a: 1, b: { c: 2 } };
    noteAnswer('GET /sun', old);
    noteAnswer('GET /sun', fresh);
    expect(isSameForEveryone(shareKeepingNote(old, fresh))).toBe(true);
  });

  it('is not given to an answer that never had it', () => {
    const old = { a: 1 };
    noteAnswer('GET /sun', old);
    expect(isSameForEveryone(shareKeepingNote(old, { a: 2 }))).toBe(false);
  });

  it('is never on a value a hook built from a noted answer', () => {
    const answer = { a: 1 };
    noteAnswer('GET /sun', answer);
    expect(isSameForEveryone({ ...answer })).toBe(false);
  });
});
