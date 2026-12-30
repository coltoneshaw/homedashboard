import { describe, expect, it } from 'vitest';
import { parseList } from './listSettings';

describe('parseList', () => {
  it.each([
    { raw: { listId: 4 }, listId: 4 },
    { raw: { listId: 0 }, listId: 0 },
    { raw: { listId: -2 }, listId: 0 },
    { raw: { listId: 1.5 }, listId: 0 },
    { raw: { listId: '4' }, listId: 0 },
    { raw: null, listId: 0 },
    { raw: 'junk', listId: 0 },
  ])('reads $raw as list $listId', ({ raw, listId }) => {
    expect(parseList(raw)).toEqual({ listId });
  });
});
