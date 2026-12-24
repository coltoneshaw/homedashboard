import { describe, expect, it } from 'vitest';
import { sayCount, sayThings } from './sayNumber';

describe('sayCount', () => {
  it.each([
    { count: 0, says: 'no' },
    { count: 1, says: 'one' },
    { count: 2, says: 'two' },
    { count: 12, says: 'twelve' },
    { count: 13, says: '13' },
  ])('says $count as $says', ({ count, says }) => {
    expect(sayCount(count)).toBe(says);
  });
});

describe('sayThings', () => {
  it.each([
    { count: 0, says: 'no jobs' },
    { count: 1, says: 'one job' },
    { count: 3, says: 'three jobs' },
  ])('says $count jobs as $says', ({ count, says }) => {
    expect(sayThings(count, 'job')).toBe(says);
  });

  it('takes its own plural', () => {
    expect(sayThings(2, 'person', 'people')).toBe('two people');
  });
});
