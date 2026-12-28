import { describe, expect, it } from 'vitest';
import { parsePersonSettings } from './personSettings';

describe('parsePersonSettings', () => {
  it.each([
    { name: 'a kept person', raw: { personId: 3 }, want: 3 },
    { name: 'nothing', raw: undefined, want: -1 },
    { name: 'null', raw: null, want: -1 },
    { name: 'no person', raw: {}, want: -1 },
    { name: 'a person id that is not a number', raw: { personId: '3' }, want: -1 },
    { name: 'a string', raw: 'personId', want: -1 },
  ])('reads $name as $want', ({ raw, want }) => {
    expect(parsePersonSettings(raw)).toEqual({ personId: want });
  });
});
