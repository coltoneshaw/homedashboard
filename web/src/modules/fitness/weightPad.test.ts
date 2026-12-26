import { describe, expect, it } from 'vitest';
import { padPressed, tenthsOfDraft, type PadKey } from './weightPad';

describe('padPressed', () => {
  it.each<[string, PadKey, string]>([
    ['', '2', '2'],
    ['22', '5', '225'],
    ['0', '7', '7'],
    ['', '.', '0.'],
    ['22', '.', '22.'],
    ['22.', '.', '22.'],
    ['22.', '5', '22.5'],
    ['22.5', '5', '22.5'],
    ['1000', '1', '1000'],
  ])('%s then %s is %s', (draft, key, want) => {
    expect(padPressed(draft, key)).toBe(want);
  });
});

describe('tenthsOfDraft', () => {
  it.each<[string, number | undefined]>([
    ['225', 2250],
    ['22.5', 225],
    ['22.', 220],
    ['0', 0],
    ['', undefined],
    ['.', undefined],
  ])('%s is %s', (draft, want) => {
    expect(tenthsOfDraft(draft)).toBe(want);
  });
});
