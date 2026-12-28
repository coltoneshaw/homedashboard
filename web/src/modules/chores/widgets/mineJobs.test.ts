import { describe, expect, it } from 'vitest';
import { choreItem, chorePerson } from '@/test/wireFixtures';
import { periodWords, splitJobs } from './mineJobs';

describe('a job on My jobs', () => {
  it.each([
    {
      name: 'a stretch',
      job: { stretchLabel: 'This week', stretchName: 'This week' },
      words: 'This week',
    },
    {
      name: 'a stretch with no day',
      job: { stretchLabel: 'This month, any day', stretchName: 'This month' },
      words: 'This month, any day',
    },
    {
      name: 'a done stretch with no day',
      job: {
        stretchLabel: 'These 2 weeks, any day',
        stretchName: 'These 2 weeks',
        isDone: true,
        doneOn: '2026-12-15',
      },
      words: 'These 2 weeks, done Tuesday',
    },
  ])('says $name in the server words', ({ job, words }) => {
    expect(periodWords(choreItem({ isEveryDay: false, ...job }))).toBe(words);
  });

  it.each([
    { name: 'an every-day job', job: { isEveryDay: true, due: 'later' as const }, isToday: true },
    { name: 'a job due today', job: { isEveryDay: false, due: 'today' as const }, isToday: true },
    { name: 'a job for later', job: { isEveryDay: false, due: 'later' as const }, isToday: false },
  ])('puts $name under today when the server says so', ({ job, isToday }) => {
    const { today } = splitJobs(chorePerson({ jobs: [choreItem(job)] }));
    expect(today.length === 1).toBe(isToday);
  });
});
