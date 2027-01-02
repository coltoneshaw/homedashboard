import { describe, expect, it } from 'vitest';
import { type DateKind, dateKindOf } from './datePictures';

describe('dateKindOf', () => {
  it.each<[Parameters<typeof dateKindOf>[0], DateKind]>([
    ['special_date', 'special'],
    ['event', 'allDay'],
    ['travel', 'travel'],
    ['project', 'project'],
    ['goal', 'goal'],
  ])('%s is %s', (kind, picture) => {
    expect(dateKindOf(kind)).toBe(picture);
  });
});
